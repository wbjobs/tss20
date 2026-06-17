package network

import (
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type MessageType int

const (
	MsgTypeHandshake MessageType = iota
	MsgTypeHandshakeAck
	MsgTypeCreateMatch
	MsgTypeJoinMatch
	MsgTypeMatchState
	MsgTypeAction
	MsgTypeActionResult
	MsgTypeEvent
	MsgTypeQueryReachable
	MsgTypeQueryAttackable
	MsgTypeQueryResult
	MsgTypeError
	MsgTypeChat
)

type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

type HandshakeRequest struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
}

type HandshakeAck struct {
	Success  bool   `json:"success"`
	PlayerID string `json:"player_id"`
	Message  string `json:"message,omitempty"`
}

type CreateMatchRequest struct {
	PlayerID   string `json:"player_id"`
	OpponentID string `json:"opponent_id"`
	GridWidth  int    `json:"grid_width,omitempty"`
	GridHeight int    `json:"grid_height,omitempty"`
}

type CreateMatchResponse struct {
	Success bool   `json:"success"`
	MatchID string `json:"match_id,omitempty"`
	Message string `json:"message,omitempty"`
}

type JoinMatchRequest struct {
	PlayerID string `json:"player_id"`
	MatchID  string `json:"match_id"`
}

type JoinMatchResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type ActionRequest struct {
	PlayerID    string              `json:"player_id"`
	MatchID     string              `json:"match_id"`
	ActionType  int                 `json:"action_type"`
	EntityID    ecs.EntityID        `json:"entity_id,omitempty"`
	TargetCoord *hexgrid.HexCoord   `json:"target_coord,omitempty"`
	TargetID    ecs.EntityID        `json:"target_id,omitempty"`
}

type ActionResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Result  interface{} `json:"result,omitempty"`
}

type QueryReachableRequest struct {
	PlayerID string       `json:"player_id"`
	MatchID  string       `json:"match_id"`
	EntityID ecs.EntityID `json:"entity_id"`
}

type QueryReachableResponse struct {
	Success bool                         `json:"success"`
	Cells   map[hexgrid.HexCoord]int     `json:"cells,omitempty"`
	Message string                       `json:"message,omitempty"`
}

type QueryAttackableRequest struct {
	PlayerID string       `json:"player_id"`
	MatchID  string       `json:"match_id"`
	EntityID ecs.EntityID `json:"entity_id"`
}

type QueryAttackableResponse struct {
	Success  bool           `json:"success"`
	TargetIDs []ecs.EntityID `json:"target_ids,omitempty"`
	Message  string         `json:"message,omitempty"`
}

type MatchStateUpdate struct {
	MatchID      string       `json:"match_id"`
	TurnNumber   int          `json:"turn_number"`
	CurrentPlayer string      `json:"current_player"`
	Status       int          `json:"status"`
	Units        []UnitState  `json:"units"`
	Grid         []CellState  `json:"grid"`
}

type UnitState struct {
	EntityID      ecs.EntityID `json:"entity_id"`
	PlayerID      string       `json:"player_id"`
	UnitType      string       `json:"unit_type"`
	UnitName      string       `json:"unit_name"`
	Position      hexgrid.HexCoord `json:"position"`
	MaxHP         int          `json:"max_hp"`
	CurrentHP     int          `json:"current_hp"`
	AttackPower   int          `json:"attack_power"`
	Movement      int          `json:"movement"`
	CurrentMove   int          `json:"current_move"`
	HasMoved      bool         `json:"has_moved"`
	HasAttacked   bool         `json:"has_attacked"`
	Attribute     int          `json:"attribute"`
}

type CellState struct {
	Coord    hexgrid.HexCoord `json:"coord"`
	Terrain  int              `json:"terrain"`
	Occupied bool             `json:"occupied"`
	UnitID   ecs.EntityID     `json:"unit_id,omitempty"`
}

type EventBroadcast struct {
	MatchID string      `json:"match_id"`
	Event   int         `json:"event"`
	Payload interface{} `json:"payload"`
}

type ErrorMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ChatMessage struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
	MatchID    string `json:"match_id"`
	Content    string `json:"content"`
	Timestamp  int64  `json:"timestamp"`
}
