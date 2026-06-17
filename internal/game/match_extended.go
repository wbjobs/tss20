package game

import (
	"time"

	"tss20/internal/ai"
	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/replay"
)

type MatchExtended struct {
	*Match
	recorder       *replay.FrameRecorder
	aiControllers  map[string]*ai.BattleAI
	aiEnabled      bool
	aiThinking     bool
	lastAIThink    time.Time
	replaySaved    bool
}

func NewMatchExtended(config MatchConfig, enableReplay bool, aiPlayers map[string]ai.AIDifficulty) *MatchExtended {
	match := NewMatch(config)

	ext := &MatchExtended{
		Match:         match,
		aiControllers: make(map[string]*ai.BattleAI),
		aiEnabled:     len(aiPlayers) > 0,
	}

	if enableReplay {
		playerNames := make(map[string]string)
		for _, p := range config.Players {
			playerNames[p.ID] = p.Name
		}
		playerIDs := make([]string, len(config.Players))
		for i, p := range config.Players {
			playerIDs[i] = p.ID
		}
		ext.recorder = replay.NewFrameRecorder(
			config.ID,
			config.GridWidth,
			config.GridHeight,
			playerIDs,
			playerNames,
		)
	}

	for playerID, diff := range aiPlayers {
		var enemyID string
		for _, p := range config.Players {
			if p.ID != playerID {
				enemyID = p.ID
				break
			}
		}
		ext.aiControllers[playerID] = ai.NewBattleAI(playerID, enemyID, diff)
	}

	return ext
}

func (m *MatchExtended) StartExtended() {
	m.Start()
	go m.runExtended()
}

func (m *MatchExtended) runExtended() {
	eventTicker := time.NewTicker(100 * time.Millisecond)
	defer eventTicker.Stop()

	eventHandler := func(event ecs.Event) {
		m.recordEvent(event)
	}

	for _, eventType := range []ecs.EventType{
		ecs.EventTypeUnitMoved,
		ecs.EventTypeUnitAttacked,
		ecs.EventTypeUnitDamaged,
		ecs.EventTypeUnitDied,
		ecs.EventTypeTurnStarted,
		ecs.EventTypeTurnEnded,
		ecs.EventTypeGameEnded,
	} {
		m.World.Subscribe(eventType, eventHandler)
	}

	for {
		select {
		case <-m.ctx.Done():
			m.saveReplayOnEnd()
			return
		case <-eventTicker.C:
			m.checkAI()
			m.tryRecordKeyFrame()
			if m.GetStatus() == MatchStatusFinished && !m.replaySaved {
				m.saveReplayOnEnd()
				m.replaySaved = true
			}
		}
	}
}

func (m *MatchExtended) recordEvent(event ecs.Event) {
	if m.recorder == nil {
		return
	}
	m.recorder.RecordEvent(int(event.Type), event.Payload)
}

func (m *MatchExtended) tryRecordKeyFrame() {
	if m.recorder == nil {
		return
	}
	if !m.recorder.ShouldRecordKeyFrame() {
		return
	}

	m.statusMu.RLock()
	currentPlayer := m.TurnSystem.GetCurrentPlayer()
	turnNumber := m.TurnSystem.GetTurnNumber()
	units := m.collectUnitSnapshots()
	m.statusMu.RUnlock()

	m.recorder.RecordKeyFrame(turnNumber, currentPlayer, units)
}

func (m *MatchExtended) collectUnitSnapshots() []replay.UnitSnapshot {
	var snapshots []replay.UnitSnapshot

	for _, e := range m.World.Entities {
		ownerComp, ok := e.GetComponent(ecs.ComponentTypeOwner)
		if !ok {
			continue
		}
		owner := ownerComp.(*components.OwnerComponent)

		posComp, ok := e.GetComponent(ecs.ComponentTypePosition)
		if !ok {
			continue
		}
		pos := posComp.(*components.PositionComponent)

		healthComp, ok := e.GetComponent(ecs.ComponentTypeHealth)
		if !ok {
			continue
		}
		health := healthComp.(*components.HealthComponent)
		if health.IsDead() {
			continue
		}

		attackComp, ok := e.GetComponent(ecs.ComponentTypeAttack)
		if !ok {
			continue
		}
		attack := attackComp.(*components.AttackComponent)

		moveComp, ok := e.GetComponent(ecs.ComponentTypeMovement)
		if !ok {
			continue
		}
		move := moveComp.(*components.MovementComponent)

		attrComp, ok := e.GetComponent(ecs.ComponentTypeAttribute)
		if !ok {
			continue
		}
		attr := attrComp.(*components.AttributeComponent)

		snapshots = append(snapshots, replay.UnitSnapshot{
			EntityID:      e.ID,
			PlayerID:      owner.PlayerID,
			UnitType:      owner.UnitType,
			Position:      pos.Coord,
			MaxHP:         health.MaxHP,
			CurrentHP:     health.CurrentHP,
			AttackPower:   attack.AttackPower,
			CurrentMove:   move.CurrentMovePoint,
			HasMoved:      move.HasMoved,
			HasAttacked:   attack.HasAttacked,
			Attribute:     int(attr.Attribute),
		})
	}

	return snapshots
}

func (m *MatchExtended) checkAI() {
	if !m.aiEnabled {
		return
	}
	if m.GetStatus() != MatchStatusPlaying {
		return
	}

	currentPlayer := m.TurnSystem.GetCurrentPlayer()
	aiCtrl, ok := m.aiControllers[currentPlayer]
	if !ok {
		return
	}

	now := time.Now()
	if m.aiThinking {
		if now.Sub(m.lastAIThink) >= aiCtrl.GetThinkDelay() {
			m.executeAIActions(aiCtrl)
			m.aiThinking = false
		}
		return
	}

	if !m.aiThinking {
		m.aiThinking = true
		m.lastAIThink = now
	}
}

func (m *MatchExtended) executeAIActions(aiCtrl *ai.BattleAI) {
	m.statusMu.Lock()
	defer m.statusMu.Unlock()

	if m.status != MatchStatusPlaying {
		return
	}

	actions := aiCtrl.Think(m.World, m.Grid, m.MoveSystem, m.AttackSystem)

	for _, a := range actions {
		gameAction := Action{
			Type:      ActionType(a.Type),
			PlayerID:  aiCtrl.PlayerID,
			EntityID:  a.EntityID,
			Timestamp: time.Now(),
		}
		if a.Type == ai.AIActionMove {
			gameAction.TargetCoord = a.TargetCoord
		}
		if a.Type == ai.AIActionAttack {
			gameAction.TargetID = a.TargetID
		}

		m.processAction(gameAction)
		m.lastActivity = time.Now()

		if m.status != MatchStatusPlaying {
			break
		}
	}
}

func (m *MatchExtended) BuildReplay() *replay.BattleReplay {
	if m.recorder == nil {
		return nil
	}

	m.statusMu.RLock()
	winner := m.TurnSystem.GetWinner()
	totalTurns := m.TurnSystem.GetTurnNumber()
	m.statusMu.RUnlock()

	winReason := "正常结束"
	if winner == "" {
		winReason = "无结果"
	}

	m.tryRecordKeyFrame()

	return m.recorder.BuildReplay(winner, winReason, totalTurns)
}

func (m *MatchExtended) saveReplayOnEnd() {
	if m.recorder == nil {
		return
	}
	_ = m.BuildReplay()
}

func (m *MatchExtended) GetRecorder() *replay.FrameRecorder {
	return m.recorder
}
