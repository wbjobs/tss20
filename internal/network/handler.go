package network

import (
	"encoding/json"
	"time"

	"tss20/internal/ai"
	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/game"
	"tss20/internal/replay"
)

type MessageHandler struct {
	server       *GameServer
	matchManager *game.MatchManager
}

func NewMessageHandler(server *GameServer, matchManager *game.MatchManager) *MessageHandler {
	return &MessageHandler{
		server:       server,
		matchManager: matchManager,
	}
}

func (h *MessageHandler) HandleMessage(session *ClientSession, msg *Message) {
	switch msg.Type {
	case MsgTypeHandshake:
		h.handleHandshake(session, msg)
	case MsgTypeCreateMatch:
		h.handleCreateMatch(session, msg)
	case MsgTypeJoinMatch:
		h.handleJoinMatch(session, msg)
	case MsgTypeAction:
		h.handleAction(session, msg)
	case MsgTypeQueryReachable:
		h.handleQueryReachable(session, msg)
	case MsgTypeQueryAttackable:
		h.handleQueryAttackable(session, msg)
	case MsgTypeChat:
		h.handleChat(session, msg)
	case MsgTypeCreateAIMatch:
		h.handleCreateAIMatch(session, msg)
	case MsgTypeQueryReplay:
		h.handleQueryReplay(session, msg)
	case MsgTypeQueryReplayFrame:
		h.handleQueryReplayFrame(session, msg)
	case MsgTypeQueryReplayInfo:
		h.handleQueryReplayInfo(session, msg)
	case MsgTypeSaveReplay:
		h.handleSaveReplay(session, msg)
	}
}

func (h *MessageHandler) handleHandshake(session *ClientSession, msg *Message) {
	var req HandshakeRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	if req.PlayerID == "" {
		req.PlayerID = "player_" + session.ID
	}

	session.PlayerID = req.PlayerID
	session.PlayerName = req.PlayerName

	h.server.sessionManager.AddSession(session)

	resp := Message{
		Type: MsgTypeHandshakeAck,
		Payload: HandshakeAck{
			Success:  true,
			PlayerID: session.PlayerID,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleCreateMatch(session *ClientSession, msg *Message) {
	var req CreateMatchRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	if req.OpponentID == "" {
		h.sendError(session, 400, "对手ID不能为空")
		return
	}

	gridWidth := 8
	gridHeight := 8
	if req.GridWidth > 0 {
		gridWidth = req.GridWidth
	}
	if req.GridHeight > 0 {
		gridHeight = req.GridHeight
	}

	match, err := h.matchManager.CreateMatch(req.PlayerID, req.OpponentID, gridWidth, gridHeight, 120*time.Second)
	if err != nil {
		h.sendError(session, 500, err.Error())
		return
	}

	h.matchManager.SetupDefaultMatch(match)

	session.JoinMatch(match.ID)

	if opponent, ok := h.server.sessionManager.GetSession(req.OpponentID); ok {
		opponent.JoinMatch(match.ID)
	}

	go h.broadcastMatchEvents(match)

	match.Start()

	h.sendMatchState(match)

	resp := Message{
		Type: MsgTypeCreateMatch,
		Payload: CreateMatchResponse{
			Success: true,
			MatchID: match.ID,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleJoinMatch(session *ClientSession, msg *Message) {
	var req JoinMatchRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	match, ok := h.matchManager.GetMatch(req.MatchID)
	if !ok {
		h.sendError(session, 404, "对局不存在")
		return
	}

	session.JoinMatch(match.ID)

	h.sendMatchState(match)

	resp := Message{
		Type: MsgTypeJoinMatch,
		Payload: JoinMatchResponse{
			Success: true,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleAction(session *ClientSession, msg *Message) {
	var req ActionRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	match, ok := h.matchManager.GetMatch(req.MatchID)
	if !ok {
		h.sendError(session, 404, "对局不存在")
		return
	}

	if match.GetStatus() != game.MatchStatusPlaying {
		h.sendError(session, 400, "对局未进行中")
		return
	}

	action := game.Action{
		Type:       game.ActionType(req.ActionType),
		PlayerID:   req.PlayerID,
		EntityID:   req.EntityID,
		TargetID:   req.TargetID,
		Timestamp:  time.Now(),
	}

	if req.TargetCoord != nil {
		action.TargetCoord = *req.TargetCoord
	}

	if !match.SubmitAction(action) {
		h.sendError(session, 400, "操作提交失败")
		return
	}

	resp := Message{
		Type: MsgTypeActionResult,
		Payload: ActionResponse{
			Success: true,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleQueryReachable(session *ClientSession, msg *Message) {
	var req QueryReachableRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	match, ok := h.matchManager.GetMatch(req.MatchID)
	if !ok {
		h.sendError(session, 404, "对局不存在")
		return
	}

	cells, ok := match.GetReachableCells(req.EntityID, req.PlayerID)
	if !ok {
		h.sendError(session, 400, "查询失败")
		return
	}

	resp := Message{
		Type: MsgTypeQueryResult,
		Payload: QueryReachableResponse{
			Success: true,
			Cells:   cells,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleQueryAttackable(session *ClientSession, msg *Message) {
	var req QueryAttackableRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	match, ok := h.matchManager.GetMatch(req.MatchID)
	if !ok {
		h.sendError(session, 404, "对局不存在")
		return
	}

	targets, ok := match.GetAttackableTargets(req.EntityID, req.PlayerID)
	if !ok {
		h.sendError(session, 400, "查询失败")
		return
	}

	resp := Message{
		Type: MsgTypeQueryResult,
		Payload: QueryAttackableResponse{
			Success:   true,
			TargetIDs: targets,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleChat(session *ClientSession, msg *Message) {
	var chat ChatMessage
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &chat)

	chat.PlayerID = session.PlayerID
	chat.PlayerName = session.PlayerName
	chat.Timestamp = time.Now().Unix()

	broadcastMsg := Message{
		Type:    MsgTypeChat,
		Payload: chat,
	}

	h.server.BroadcastToMatch(chat.MatchID, &broadcastMsg)
}

func (h *MessageHandler) sendError(session *ClientSession, code int, message string) {
	msg := Message{
		Type: MsgTypeError,
		Payload: ErrorMessage{
			Code:    code,
			Message: message,
		},
	}
	session.SendMessage(&msg)
}

func (h *MessageHandler) sendMatchState(match *game.Match) {
	state := h.buildMatchState(match)
	msg := Message{
		Type:    MsgTypeMatchState,
		Payload: state,
	}
	h.server.BroadcastToMatch(match.ID, &msg)
}

func (h *MessageHandler) buildMatchState(match *game.Match) *MatchStateUpdate {
	units := make([]UnitState, 0)
	for _, e := range match.GetAllUnits() {
		posComp, _ := e.GetComponent(ecs.ComponentTypePosition)
		healthComp, _ := e.GetComponent(ecs.ComponentTypeHealth)
		attackComp, _ := e.GetComponent(ecs.ComponentTypeAttack)
		moveComp, _ := e.GetComponent(ecs.ComponentTypeMovement)
		attrComp, _ := e.GetComponent(ecs.ComponentTypeAttribute)
		ownerComp, _ := e.GetComponent(ecs.ComponentTypeOwner)

		pos := posComp.(*components.PositionComponent)
		health := healthComp.(*components.HealthComponent)
		attack := attackComp.(*components.AttackComponent)
		move := moveComp.(*components.MovementComponent)
		attr := attrComp.(*components.AttributeComponent)
		owner := ownerComp.(*components.OwnerComponent)

		units = append(units, UnitState{
			EntityID:    e.ID,
			PlayerID:    owner.PlayerID,
			UnitType:    owner.UnitType,
			UnitName:    owner.UnitName,
			Position:    pos.Coord,
			MaxHP:       health.MaxHP,
			CurrentHP:   health.CurrentHP,
			AttackPower: attack.AttackPower,
			Movement:    move.MaxMovePoint,
			CurrentMove: move.CurrentMovePoint,
			HasMoved:    move.HasMoved,
			HasAttacked: attack.HasAttacked,
			Attribute:   int(attr.Attribute),
		})
	}

	cells := make([]CellState, 0)
	for _, cell := range match.Grid.AllCells() {
		cells = append(cells, CellState{
			Coord:    cell.Coord,
			Terrain:  int(cell.Terrain),
			Occupied: cell.Occupied,
			UnitID:   ecs.EntityID(cell.UnitID),
		})
	}

	return &MatchStateUpdate{
		MatchID:       match.ID,
		TurnNumber:    match.GetTurnNumber(),
		CurrentPlayer: match.GetCurrentPlayer(),
		Status:        int(match.GetStatus()),
		Units:         units,
		Grid:          cells,
	}
}

func (h *MessageHandler) broadcastMatchEvents(match *game.Match) {
	for event := range match.GetEventChannel() {
		broadcast := EventBroadcast{
			MatchID: match.ID,
			Event:   int(event.Type),
			Payload: event.Payload,
		}

		msg := Message{
			Type:    MsgTypeEvent,
			Payload: broadcast,
		}
		h.server.BroadcastToMatch(match.ID, &msg)

		if event.Type == ecs.EventTypeGameEnded {
			h.sendMatchState(match)
			break
		}

		if event.Type == ecs.EventTypeUnitMoved ||
			event.Type == ecs.EventTypeUnitAttacked ||
			event.Type == ecs.EventTypeTurnStarted ||
			event.Type == ecs.EventTypeTurnEnded {
			h.sendMatchState(match)
		}
	}
}

func (h *MessageHandler) handleCreateAIMatch(session *ClientSession, msg *Message) {
	var req CreateAIMatchRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	playerID := session.PlayerID
	if req.PlayerID != "" {
		playerID = req.PlayerID
	}

	playerName := session.PlayerName
	if req.PlayerName != "" {
		playerName = req.PlayerName
	}

	difficulty := ai.AIDifficultyNormal
	switch req.AIDifficulty {
	case 0:
		difficulty = ai.AIDifficultyEasy
	case 1:
		difficulty = ai.AIDifficultyNormal
	case 2:
		difficulty = ai.AIDifficultyHard
	}

	gridWidth := 8
	gridHeight := 8
	if req.GridWidth > 0 {
		gridWidth = req.GridWidth
	}
	if req.GridHeight > 0 {
		gridHeight = req.GridHeight
	}

	aiReq := game.CreateAIMatchRequest{
		HumanPlayerID:   playerID,
		HumanPlayerName: playerName,
		AIDifficulty:    difficulty,
		GridWidth:        gridWidth,
		GridHeight:       gridHeight,
		TurnTimeout:      60 * time.Second,
		EnableReplay:     req.EnableReplay,
	}

	ext, err := h.matchManager.CreateAIMatch(aiReq)
	if err != nil {
		h.sendError(session, 500, "创建AI对局失败: "+err.Error())
		return
	}

	session.MatchID = ext.ID
	session.PlayerID = playerID

	h.matchManager.SetupDefaultMatch(ext.Match)
	ext.StartExtended()
	ext.Start()

	aiPlayerID := ""
	if len(ext.Config.Players) > 1 {
		aiPlayerID = ext.Config.Players[1].ID
	}

	resp := Message{
		Type: MsgTypeReplayResult,
		Payload: CreateAIMatchResponse{
			Success:    true,
			MatchID:    ext.ID,
			AIPlayerID: aiPlayerID,
		},
	}
	session.SendMessage(&resp)

	h.sendMatchState(ext.Match)
	go h.broadcastMatchEvents(ext.Match)
}

func (h *MessageHandler) handleQueryReplay(session *ClientSession, msg *Message) {
	var req QueryReplayRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	replayData, err := h.matchManager.GetReplay(req.MatchID)
	if err != nil {
		h.sendError(session, 404, "获取录像失败: "+err.Error())
		return
	}

	resp := Message{
		Type: MsgTypeReplayResult,
		Payload: QueryReplayResponse{
			Success: true,
			Replay:  replayData,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleQueryReplayFrame(session *ClientSession, msg *Message) {
	var req QueryReplayFrameRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	replayData, err := h.matchManager.GetReplay(req.MatchID)
	if err != nil {
		h.sendError(session, 404, "获取录像失败: "+err.Error())
		return
	}

	player := replay.NewReplayPlayer(replayData)

	var frame *replay.FrameSnapshot
	var events []replay.ReplayEvent

	if req.FrameNumber > 0 {
		frame = player.GetFrameByNumber(req.FrameNumber)
		events = player.GetEventsUpToFrame(req.FrameNumber)
	} else if req.Timestamp > 0 {
		frame = player.GetFrameByTimestamp(req.Timestamp)
		events = player.GetEventsUpToTimestamp(req.Timestamp)
	} else {
		frame = player.GetFrameByNumber(0)
	}

	resp := Message{
		Type: MsgTypeReplayResult,
		Payload: QueryReplayFrameResponse{
			Success: true,
			Frame:   frame,
			Events:  events,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleQueryReplayInfo(session *ClientSession, msg *Message) {
	var req QueryReplayInfoRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	replayData, err := h.matchManager.GetReplay(req.MatchID)
	if err != nil {
		h.sendError(session, 404, "获取录像失败: "+err.Error())
		return
	}

	info := map[string]interface{}{
		"match_id":    replayData.MatchID,
		"start_time": replayData.StartTime,
		"duration_ms": replayData.DurationMs,
		"total_turns": replayData.TotalTurns,
		"total_frames": replayData.TotalFrames,
		"players":    replayData.PlayerNames,
		"winner":     replayData.Winner,
		"win_reason": replayData.WinReason,
		"grid_width": replayData.GridWidth,
		"grid_height": replayData.GridHeight,
	}

	resp := Message{
		Type: MsgTypeReplayResult,
		Payload: QueryReplayInfoResponse{
			Success: true,
			Info:    info,
		},
	}
	session.SendMessage(&resp)
}

func (h *MessageHandler) handleSaveReplay(session *ClientSession, msg *Message) {
	var req SaveReplayRequest
	payloadBytes, _ := json.Marshal(msg.Payload)
	json.Unmarshal(payloadBytes, &req)

	replayData, err := h.matchManager.SaveReplay(req.MatchID)
	if err != nil {
		h.sendError(session, 500, "保存录像失败: "+err.Error())
		return
	}

	resp := Message{
		Type: MsgTypeReplayResult,
		Payload: SaveReplayResponse{
			Success:  true,
			ReplayID: replayData.MatchID,
		},
	}
	session.SendMessage(&resp)
}
