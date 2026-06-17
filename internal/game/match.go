package game

import (
	"context"
	"sync"
	"time"

	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
	"tss20/internal/systems"
)

type MatchStatus int

const (
	MatchStatusWaiting MatchStatus = iota
	MatchStatusPlaying
	MatchStatusPaused
	MatchStatusFinished
)

type PlayerInfo struct {
	ID       string
	Name     string
	Connected bool
}

type MatchConfig struct {
	ID         string
	Players    []PlayerInfo
	GridWidth  int
	GridHeight int
	TurnTimeout time.Duration
}

type ActionType int

const (
	ActionTypeMove ActionType = iota
	ActionTypeAttack
	ActionTypeEndTurn
	ActionTypeSurrender
)

type Action struct {
	Type       ActionType
	PlayerID   string
	EntityID   ecs.EntityID
	TargetCoord hexgrid.HexCoord
	TargetID   ecs.EntityID
	Timestamp  time.Time
}

type Match struct {
	ID         string
	Config     MatchConfig
	Status     MatchStatus
	World      *ecs.World
	Grid       *hexgrid.HexGrid
	TurnSystem *systems.TurnSystem
	MoveSystem *systems.MovementSystem
	AttackSystem *systems.AttackSystem

	Players map[string]*PlayerInfo

	actionChan   chan Action
	eventChan    chan ecs.Event

	ctx          context.Context
	cancelFunc   context.CancelFunc
	mu           sync.RWMutex
	lastActivity time.Time
}

func NewMatch(config MatchConfig) *Match {
	ctx, cancel := context.WithCancel(context.Background())

	world := ecs.NewWorld()
	grid := hexgrid.NewHexGrid(config.GridWidth, config.GridHeight)

	players := make([]string, len(config.Players))
	playerMap := make(map[string]*PlayerInfo)
	for i, p := range config.Players {
		players[i] = p.ID
		playerMap[p.ID] = &PlayerInfo{
			ID:        p.ID,
			Name:      p.Name,
			Connected: p.Connected,
		}
	}

	turnSystem := systems.NewTurnSystem(players)
	moveSystem := systems.NewMovementSystem(grid)
	attackSystem := systems.NewAttackSystem(grid)

	world.AddSystem(turnSystem)
	world.AddSystem(moveSystem)
	world.AddSystem(attackSystem)

	return &Match{
		ID:           config.ID,
		Config:       config,
		Status:       MatchStatusWaiting,
		World:        world,
		Grid:         grid,
		TurnSystem:   turnSystem,
		MoveSystem:   moveSystem,
		AttackSystem: attackSystem,
		Players:      playerMap,
		actionChan:   make(chan Action, 100),
		eventChan:    make(chan ecs.Event, 100),
		ctx:          ctx,
		cancelFunc:   cancel,
		lastActivity: time.Now(),
	}
}

func (m *Match) Start() {
	m.mu.Lock()
	m.Status = MatchStatusPlaying
	m.mu.Unlock()

	go m.run()
}

func (m *Match) run() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	eventHandler := func(event ecs.Event) {
		select {
		case m.eventChan <- event:
		default:
		}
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

	m.TurnSystem.StartTurn(m.World)

	for {
		select {
		case <-m.ctx.Done():
			return
		case action := <-m.actionChan:
			m.processAction(action)
		case <-ticker.C:
			m.World.Update(0.1)
			m.checkTimeout()
		}
	}
}

func (m *Match) processAction(action Action) {
	m.mu.Lock()
	defer m.mu.Unlock()
	defer func() { m.lastActivity = time.Now() }()

	if m.Status != MatchStatusPlaying {
		return
	}

	switch action.Type {
	case ActionTypeMove:
		m.processMoveAction(action)
	case ActionTypeAttack:
		m.processAttackAction(action)
	case ActionTypeEndTurn:
		m.processEndTurnAction(action)
	case ActionTypeSurrender:
		m.processSurrenderAction(action)
	}
}

func (m *Match) processMoveAction(action Action) {
	if !m.TurnSystem.CanAct(m.World, action.EntityID, action.PlayerID) {
		return
	}

	result, ok := m.MoveSystem.ValidateMove(m.World, action.EntityID, action.TargetCoord, action.PlayerID)
	if !ok || !result.Success {
		return
	}

	m.MoveSystem.ExecuteMove(m.World, result)
}

func (m *Match) processAttackAction(action Action) {
	if !m.TurnSystem.CanAct(m.World, action.EntityID, action.PlayerID) {
		return
	}

	result, ok := m.AttackSystem.ValidateAttack(m.World, action.EntityID, action.TargetID, action.PlayerID)
	if !ok || !result.Success {
		return
	}

	m.AttackSystem.ExecuteAttack(m.World, result)
}

func (m *Match) processEndTurnAction(action Action) {
	if action.PlayerID != m.TurnSystem.GetCurrentPlayer() {
		return
	}

	m.TurnSystem.EndTurn(m.World)
	m.TurnSystem.StartTurn(m.World)
}

func (m *Match) processSurrenderAction(action Action) {
	m.Status = MatchStatusFinished
	winner := ""
	for _, p := range m.Config.Players {
		if p.ID != action.PlayerID {
			winner = p.ID
			break
		}
	}

	m.World.PublishEvent(ecs.Event{
		Type: ecs.EventTypeGameEnded,
		Payload: systems.GameEndEventPayload{
			WinnerPlayerID: winner,
			Reason:         "玩家投降",
		},
	})
}

func (m *Match) SubmitAction(action Action) bool {
	if m.Status != MatchStatusPlaying {
		return false
	}
	select {
	case m.actionChan <- action:
		return true
	default:
		return false
	}
}

func (m *Match) GetEventChannel() <-chan ecs.Event {
	return m.eventChan
}

func (m *Match) checkTimeout() {
	if m.Config.TurnTimeout > 0 {
		if time.Since(m.lastActivity) > m.Config.TurnTimeout {
			m.processEndTurnAction(Action{
				PlayerID: m.TurnSystem.GetCurrentPlayer(),
				Type:     ActionTypeEndTurn,
			})
		}
	}
}

func (m *Match) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Status = MatchStatusFinished
	m.cancelFunc()
}

func (m *Match) GetStatus() MatchStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Status
}

func (m *Match) GetCurrentPlayer() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.TurnSystem.GetCurrentPlayer()
}

func (m *Match) GetTurnNumber() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.TurnSystem.GetTurnNumber()
}

func (m *Match) AddUnit(playerID string, unitType string, coord hexgrid.HexCoord, unit *components.UnitTemplate) *ecs.Entity {
	entity := m.World.NewEntity()

	entity.AddComponent(components.NewPositionComponent(coord))
	entity.AddComponent(components.NewHealthComponent(unit.MaxHP))
	entity.AddComponent(components.NewAttackComponent(unit.AttackPower, unit.MinAttackRange, unit.MaxAttackRange, components.AttackType(unit.AttackType)))
	entity.AddComponent(components.NewMovementComponent(unit.Movement))
	entity.AddComponent(components.NewAttributeComponent(
		components.UnitAttribute(unit.Attribute),
		unit.Defense,
		unit.MagicDefense,
		unit.Speed,
		unit.Luck,
	))
	entity.AddComponent(components.NewStatusComponent())
	entity.AddComponent(components.NewOwnerComponent(playerID, unit.Name, unitType))

	m.Grid.SetOccupied(coord, uint64(entity.ID))

	return entity
}

func (m *Match) GetReachableCells(entityID ecs.EntityID, playerID string) (map[hexgrid.HexCoord]int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.MoveSystem.GetReachableCells(m.World, entityID, playerID)
}

func (m *Match) GetAttackableTargets(entityID ecs.EntityID, playerID string) ([]ecs.EntityID, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.AttackSystem.GetAttackableTargets(m.World, entityID, playerID)
}

func (m *Match) GetAllUnits() []*ecs.Entity {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.MoveSystem.GetEntities(m.World)
}
