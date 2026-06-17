package systems

import (
	"tss20/internal/components"
	"tss20/internal/ecs"
)

type TurnSystem struct {
	*ecs.BaseSystem
	CurrentTurn    int
	CurrentPlayer  string
	Players        []string
	GameEnded      bool
	Winner         string
}

func NewTurnSystem(players []string) *TurnSystem {
	return &TurnSystem{
		BaseSystem: ecs.NewBaseSystem(
			ecs.ComponentTypeMovement,
			ecs.ComponentTypeAttack,
			ecs.ComponentTypeStatus,
			ecs.ComponentTypeHealth,
			ecs.ComponentTypeOwner,
		),
		CurrentTurn:   1,
		CurrentPlayer: players[0],
		Players:       players,
		GameEnded:     false,
	}
}

func (s *TurnSystem) Name() string {
	return "TurnSystem"
}

func (s *TurnSystem) Update(world *ecs.World, dt float64) {
}

func (s *TurnSystem) StartTurn(world *ecs.World) *TurnStartEventPayload {
	entities := s.GetEntities(world)
	for _, e := range entities {
		ownerComp, ok := e.GetComponent(ecs.ComponentTypeOwner)
		if !ok {
			continue
		}
		owner := ownerComp.(*components.OwnerComponent)
		if owner.PlayerID != s.CurrentPlayer {
			continue
		}

		if moveComp, ok := e.GetComponent(ecs.ComponentTypeMovement); ok {
			move := moveComp.(*components.MovementComponent)
			move.ResetTurn()
		}

		if attackComp, ok := e.GetComponent(ecs.ComponentTypeAttack); ok {
			attack := attackComp.(*components.AttackComponent)
			attack.ResetTurn()
		}

		if statusComp, ok := e.GetComponent(ecs.ComponentTypeStatus); ok {
			status := statusComp.(*components.StatusComponent)
			damage, _ := status.ProcessTurn()
			if damage > 0 {
				if healthComp, ok := e.GetComponent(ecs.ComponentTypeHealth); ok {
					health := healthComp.(*components.HealthComponent)
					health.TakeDamage(damage)
					world.PublishEvent(ecs.Event{
						Type: ecs.EventTypeUnitDamaged,
						Payload: DamageEventPayload{
							EntityID: e.ID,
							Damage:   damage,
							Source:   "status",
						},
					})
				}
			}
		}

		if healthComp, ok := e.GetComponent(ecs.ComponentTypeHealth); ok {
			health := healthComp.(*components.HealthComponent)
			if health.IsDead() {
				e.Destroy()
			}
		}
	}

	s.CheckGameEnd(world)

	return &TurnStartEventPayload{
		TurnNumber: s.CurrentTurn,
		PlayerID:   s.CurrentPlayer,
	}
}

func (s *TurnSystem) EndTurn(world *ecs.World) *TurnEndEventPayload {
	world.PublishEvent(ecs.Event{
		Type: ecs.EventTypeTurnEnded,
		Payload: TurnEndEventPayload{
			TurnNumber: s.CurrentTurn,
			PlayerID:   s.CurrentPlayer,
		},
	})

	currentIndex := 0
	for i, p := range s.Players {
		if p == s.CurrentPlayer {
			currentIndex = i
			break
		}
	}

	nextIndex := (currentIndex + 1) % len(s.Players)
	if nextIndex == 0 {
		s.CurrentTurn++
	}
	s.CurrentPlayer = s.Players[nextIndex]

	return &TurnEndEventPayload{
		TurnNumber: s.CurrentTurn,
		PlayerID:   s.CurrentPlayer,
	}
}

func (s *TurnSystem) CheckGameEnd(world *ecs.World) bool {
	if s.GameEnded {
		return true
	}

	playerUnits := make(map[string]int)
	for _, p := range s.Players {
		playerUnits[p] = 0
	}

	entities := s.GetEntities(world)
	for _, e := range entities {
		ownerComp, ok := e.GetComponent(ecs.ComponentTypeOwner)
		if !ok {
			continue
		}
		owner := ownerComp.(*components.OwnerComponent)

		healthComp, ok := e.GetComponent(ecs.ComponentTypeHealth)
		if !ok {
			continue
		}
		health := healthComp.(*components.HealthComponent)

		if !health.IsDead() {
			playerUnits[owner.PlayerID]++
		}
	}

	alivePlayers := 0
	lastAlivePlayer := ""
	for player, count := range playerUnits {
		if count > 0 {
			alivePlayers++
			lastAlivePlayer = player
		}
	}

	if alivePlayers <= 1 {
		s.GameEnded = true
		s.Winner = lastAlivePlayer

		world.PublishEvent(ecs.Event{
			Type: ecs.EventTypeGameEnded,
			Payload: GameEndEventPayload{
				WinnerPlayerID: lastAlivePlayer,
				Reason:         "消灭所有敌方单位",
			},
		})
		return true
	}

	return false
}

func (s *TurnSystem) CanAct(world *ecs.World, entityID ecs.EntityID, playerID string) bool {
	if s.GameEnded {
		return false
	}
	if playerID != s.CurrentPlayer {
		return false
	}

	entity, ok := world.GetEntity(entityID)
	if !ok {
		return false
	}

	ownerComp, ok := entity.GetComponent(ecs.ComponentTypeOwner)
	if !ok {
		return false
	}
	owner := ownerComp.(*components.OwnerComponent)
	if owner.PlayerID != playerID {
		return false
	}

	statusComp, ok := entity.GetComponent(ecs.ComponentTypeStatus)
	if ok {
		status := statusComp.(*components.StatusComponent)
		if status.IsStunned() {
			return false
		}
	}

	return true
}

func (s *TurnSystem) GetCurrentPlayer() string {
	return s.CurrentPlayer
}

func (s *TurnSystem) GetTurnNumber() int {
	return s.CurrentTurn
}

func (s *TurnSystem) IsGameEnded() bool {
	return s.GameEnded
}

func (s *TurnSystem) GetWinner() string {
	return s.Winner
}
