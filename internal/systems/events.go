package systems

import (
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type MoveEventPayload struct {
	EntityID  ecs.EntityID
	PlayerID  string
	From      hexgrid.HexCoord
	To        hexgrid.HexCoord
	Path      []hexgrid.HexCoord
	MoveCost  int
	Success   bool
	Reason    string
}

type AttackEventPayload struct {
	AttackerID ecs.EntityID
	AttackerPlayerID string
	TargetID   ecs.EntityID
	TargetPlayerID string
	Damage     int
	IsCritical bool
	IsHit      bool
	IsKilled   bool
	AttackType int
	Success    bool
	Reason     string
}

type DamageEventPayload struct {
	EntityID ecs.EntityID
	Damage   int
	Source   string
}

type DeathEventPayload struct {
	EntityID  ecs.EntityID
	PlayerID  string
	KillerID  ecs.EntityID
	Position  hexgrid.HexCoord
}

type TurnStartEventPayload struct {
	TurnNumber int
	PlayerID   string
}

type TurnEndEventPayload struct {
	TurnNumber int
	PlayerID   string
}

type GameEndEventPayload struct {
	WinnerPlayerID string
	Reason         string
}
