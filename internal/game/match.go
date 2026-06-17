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
	ID        string
	Name      string
	Connected bool
}

type MatchConfig struct {
	ID          string
	Players     []PlayerInfo
	GridWidth   int
	GridHeight  int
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
	Type        ActionType
	PlayerID    string
	EntityID    ecs.EntityID
	TargetCoord hexgrid.HexCoord
	TargetID    ecs.EntityID
	Timestamp   time.Time
}

type msgType int

const (
	msgAction msgType = iota
	msgQueryReachable
	msgQueryAttackable
	msgQueryState
	msgQueryAllUnits
	msgAddUnit
	msgStop
)

type matchMessage struct {
	msgType     msgType
	action      *Action
	queryEntity ecs.EntityID
	queryPlayer string
	addUnitInfo *addUnitInfo
	response    chan interface{}
}

type addUnitInfo struct {
	playerID string
	unitType string
	coord    hexgrid.HexCoord
	template *components.UnitTemplate
}

type reachableResult struct {
	cells map[hexgrid.HexCoord]int
	ok    bool
}

type attackableResult struct {
	targets []ecs.EntityID
	ok      bool
}

type Match struct {
	ID           string
	Config       MatchConfig
	Players      map[string]*PlayerInfo
	eventChan    chan ecs.Event
	msgChan      chan matchMessage
	ctx          context.Context
	cancelFunc   context.CancelFunc
	status       MatchStatus
	statusMu     sync.RWMutex
	world        *ecs.World
	grid         *hexgrid.HexGrid
	turnSystem   *systems.TurnSystem
	moveSystem   *systems.MovementSystem
	attackSystem *systems.AttackSystem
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
		status:       MatchStatusWaiting,
		Players:      playerMap,
		world:        world,
		grid:         grid,
		turnSystem:   turnSystem,
		moveSystem:   moveSystem,
		attackSystem: attackSystem,
		eventChan:    make(chan ecs.Event, 100),
		msgChan:      make(chan matchMessage, 200),
		ctx:          ctx,
		cancelFunc:   cancel,
		lastActivity: time.Now(),
	}
}

func (m *Match) Start() {
	m.statusMu.Lock()
	m.status = MatchStatusPlaying
	m.statusMu.Unlock()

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
		m.world.Subscribe(eventType, eventHandler)
	}

	m.turnSystem.StartTurn(m.world)

	for {
		select {
		case <-m.ctx.Done():
			return
		case msg := <-m.msgChan:
			m.handleMessage(msg)
		case <-ticker.C:
			m.world.Update(0.1)
			m.checkTimeout()
		}
	}
}

func (m *Match) handleMessage(msg matchMessage) {
	switch msg.msgType {
	case msgAction:
		m.processAction(*msg.action)
	case msgQueryReachable:
		cells, ok := m.moveSystem.GetReachableCells(m.world, msg.queryEntity, msg.queryPlayer)
		if msg.response != nil {
			msg.response <- reachableResult{cells, ok}
			close(msg.response)
		}
	case msgQueryAttackable:
		targets, ok := m.attackSystem.GetAttackableTargets(m.world, msg.queryEntity, msg.queryPlayer)
		if msg.response != nil {
			msg.response <- attackableResult{targets, ok}
			close(msg.response)
		}
	case msgQueryState:
		if msg.response != nil {
			switch msg.queryPlayer {
			case "currentPlayer":
				msg.response <- m.turnSystem.GetCurrentPlayer()
			case "turnNumber":
				msg.response <- m.turnSystem.GetTurnNumber()
			default:
				msg.response <- ""
			}
			close(msg.response)
		}
	case msgQueryAllUnits:
		units := m.moveSystem.GetEntities(m.world)
		if msg.response != nil {
			msg.response <- units
			close(msg.response)
		}
	case msgAddUnit:
		info := msg.addUnitInfo
		entity := m.world.NewEntity()
		entity.AddComponent(components.NewPositionComponent(info.coord))
		entity.AddComponent(components.NewHealthComponent(info.template.MaxHP))
		entity.AddComponent(components.NewAttackComponent(
			info.template.AttackPower,
			info.template.MinAttackRange,
			info.template.MaxAttackRange,
			components.AttackType(info.template.AttackType),
		))
		entity.AddComponent(components.NewMovementComponent(info.template.Movement))
		entity.AddComponent(components.NewAttributeComponent(
			components.UnitAttribute(info.template.Attribute),
			info.template.Defense,
			info.template.MagicDefense,
			info.template.Speed,
			info.template.Luck,
		))
		entity.AddComponent(components.NewStatusComponent())
		entity.AddComponent(components.NewOwnerComponent(info.playerID, info.template.Name, info.unitType))
		m.grid.SetOccupied(info.coord, uint64(entity.ID))

		if msg.response != nil {
			msg.response <- entity
			close(msg.response)
		}
	case msgStop:
		m.statusMu.Lock()
		m.status = MatchStatusFinished
		m.statusMu.Unlock()
		m.cancelFunc()
	}
}

func (m *Match) processAction(action Action) {
	defer func() { m.lastActivity = time.Now() }()

	m.statusMu.RLock()
	status := m.status
	m.statusMu.RUnlock()

	if status != MatchStatusPlaying {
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
	if !m.turnSystem.CanAct(m.world, action.EntityID, action.PlayerID) {
		return
	}

	result, ok := m.moveSystem.ValidateMove(m.world, action.EntityID, action.TargetCoord, action.PlayerID)
	if !ok || !result.Success {
		return
	}

	m.moveSystem.ExecuteMove(m.world, result)
}

func (m *Match) processAttackAction(action Action) {
	if !m.turnSystem.CanAct(m.world, action.EntityID, action.PlayerID) {
		return
	}

	result, ok := m.attackSystem.ValidateAttack(m.world, action.EntityID, action.TargetID, action.PlayerID)
	if !ok || !result.Success {
		return
	}

	m.attackSystem.ExecuteAttack(m.world, result)
}

func (m *Match) processEndTurnAction(action Action) {
	if action.PlayerID != m.turnSystem.GetCurrentPlayer() {
		return
	}

	m.turnSystem.EndTurn(m.world)
	m.turnSystem.StartTurn(m.world)
}

func (m *Match) processSurrenderAction(action Action) {
	m.statusMu.Lock()
	m.status = MatchStatusFinished
	m.statusMu.Unlock()

	winner := ""
	for _, p := range m.Config.Players {
		if p.ID != action.PlayerID {
			winner = p.ID
			break
		}
	}

	m.world.PublishEvent(ecs.Event{
		Type: ecs.EventTypeGameEnded,
		Payload: systems.GameEndEventPayload{
			WinnerPlayerID: winner,
			Reason:         "玩家投降",
		},
	})
}

func (m *Match) SubmitAction(action Action) bool {
	m.statusMu.RLock()
	status := m.status
	m.statusMu.RUnlock()

	if status != MatchStatusPlaying {
		return false
	}

	msg := matchMessage{
		msgType: msgAction,
		action:  &action,
	}

	select {
	case m.msgChan <- msg:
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
				PlayerID: m.turnSystem.GetCurrentPlayer(),
				Type:     ActionTypeEndTurn,
			})
		}
	}
}

func (m *Match) Stop() {
	msg := matchMessage{
		msgType: msgStop,
	}
	select {
	case m.msgChan <- msg:
	default:
		m.cancelFunc()
	}
}

func (m *Match) GetStatus() MatchStatus {
	m.statusMu.RLock()
	defer m.statusMu.RUnlock()
	return m.status
}

func (m *Match) GetCurrentPlayer() string {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType:     msgQueryState,
		queryPlayer: "currentPlayer",
		response:    resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			return result.(string)
		case <-time.After(5 * time.Second):
			return ""
		}
	case <-time.After(5 * time.Second):
		return ""
	}
}

func (m *Match) GetTurnNumber() int {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType:     msgQueryState,
		queryPlayer: "turnNumber",
		response:    resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			return result.(int)
		case <-time.After(5 * time.Second):
			return 0
		}
	case <-time.After(5 * time.Second):
		return 0
	}
}

func (m *Match) AddUnit(playerID string, unitType string, coord hexgrid.HexCoord, unit *components.UnitTemplate) *ecs.Entity {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType: msgAddUnit,
		addUnitInfo: &addUnitInfo{
			playerID: playerID,
			unitType: unitType,
			coord:    coord,
			template: unit,
		},
		response: resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			return result.(*ecs.Entity)
		case <-time.After(5 * time.Second):
			return nil
		}
	case <-time.After(5 * time.Second):
		return nil
	}
}

func (m *Match) GetReachableCells(entityID ecs.EntityID, playerID string) (map[hexgrid.HexCoord]int, bool) {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType:     msgQueryReachable,
		queryEntity: entityID,
		queryPlayer: playerID,
		response:    resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			r := result.(reachableResult)
			return r.cells, r.ok
		case <-time.After(5 * time.Second):
			return nil, false
		}
	case <-time.After(5 * time.Second):
		return nil, false
	}
}

func (m *Match) GetAttackableTargets(entityID ecs.EntityID, playerID string) ([]ecs.EntityID, bool) {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType:     msgQueryAttackable,
		queryEntity: entityID,
		queryPlayer: playerID,
		response:    resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			r := result.(attackableResult)
			return r.targets, r.ok
		case <-time.After(5 * time.Second):
			return nil, false
		}
	case <-time.After(5 * time.Second):
		return nil, false
	}
}

func (m *Match) GetAllUnits() []*ecs.Entity {
	resp := make(chan interface{}, 1)
	msg := matchMessage{
		msgType:  msgQueryAllUnits,
		response: resp,
	}

	select {
	case m.msgChan <- msg:
		select {
		case result := <-resp:
			return result.([]*ecs.Entity)
		case <-time.After(5 * time.Second):
			return nil
		}
	case <-time.After(5 * time.Second):
		return nil
	}
}
