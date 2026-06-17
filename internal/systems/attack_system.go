package systems

import (
	"math/rand"
	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type AttackSystem struct {
	*ecs.BaseSystem
	Grid *hexgrid.HexGrid
}

func NewAttackSystem(grid *hexgrid.HexGrid) *AttackSystem {
	return &AttackSystem{
		BaseSystem: ecs.NewBaseSystem(
			ecs.ComponentTypePosition,
			ecs.ComponentTypeAttack,
			ecs.ComponentTypeAttribute,
			ecs.ComponentTypeHealth,
			ecs.ComponentTypeOwner,
			ecs.ComponentTypeStatus,
		),
		Grid: grid,
	}
}

func (s *AttackSystem) Name() string {
	return "AttackSystem"
}

func (s *AttackSystem) Update(world *ecs.World, dt float64) {
}

func (s *AttackSystem) ValidateAttack(world *ecs.World, attackerID, targetID ecs.EntityID, playerID string) (*AttackEventPayload, bool) {
	attacker, ok := world.GetEntity(attackerID)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "攻击方不存在",
		}, false
	}

	attackerOwnerComp, ok := attacker.GetComponent(ecs.ComponentTypeOwner)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "攻击方没有所有者信息",
		}, false
	}
	attackerOwner := attackerOwnerComp.(*components.OwnerComponent)
	if attackerOwner.PlayerID != playerID {
		return &AttackEventPayload{
			Success: false,
			Reason:  "不能操作敌方单位",
		}, false
	}

	target, ok := world.GetEntity(targetID)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "目标不存在",
		}, false
	}

	targetOwnerComp, ok := target.GetComponent(ecs.ComponentTypeOwner)
	if ok {
		targetOwner := targetOwnerComp.(*components.OwnerComponent)
		if targetOwner.PlayerID == playerID {
			return &AttackEventPayload{
				Success: false,
				Reason:  "不能攻击己方单位",
			}, false
		}
	}

	attackerStatusComp, ok := attacker.GetComponent(ecs.ComponentTypeStatus)
	if ok {
		attackerStatus := attackerStatusComp.(*components.StatusComponent)
		if attackerStatus.IsStunned() {
			return &AttackEventPayload{
				Success: false,
				Reason:  "攻击方被眩晕，无法攻击",
			}, false
		}
	}

	attackerAttackComp, ok := attacker.GetComponent(ecs.ComponentTypeAttack)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "攻击方没有攻击组件",
		}, false
	}
	attackerAttack := attackerAttackComp.(*components.AttackComponent)

	if attackerAttack.HasAttacked {
		return &AttackEventPayload{
			Success: false,
			Reason:  "本回合已攻击",
		}, false
	}

	attackerPosComp, ok := attacker.GetComponent(ecs.ComponentTypePosition)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "攻击方没有位置组件",
		}, false
	}
	attackerPos := attackerPosComp.(*components.PositionComponent)

	targetPosComp, ok := target.GetComponent(ecs.ComponentTypePosition)
	if !ok {
		return &AttackEventPayload{
			Success: false,
			Reason:  "目标没有位置组件",
		}, false
	}
	targetPos := targetPosComp.(*components.PositionComponent)

	distance := s.Grid.GetDistance(attackerPos.Coord, targetPos.Coord)
	if !attackerAttack.CanAttackAt(distance) {
		return &AttackEventPayload{
			Success: false,
			Reason:  "目标不在攻击范围内",
		}, false
	}

	payload := &AttackEventPayload{
		AttackerID:       attackerID,
		AttackerPlayerID: attackerOwner.PlayerID,
		TargetID:         targetID,
		AttackType:       int(attackerAttack.AttackType),
		Success:          true,
	}

	s.CalculateDamage(world, payload)

	return payload, true
}

func (s *AttackSystem) CalculateDamage(world *ecs.World, payload *AttackEventPayload) {
	attacker, _ := world.GetEntity(payload.AttackerID)
	target, _ := world.GetEntity(payload.TargetID)

	attackerAttackComp, _ := attacker.GetComponent(ecs.ComponentTypeAttack)
	attackerAttack := attackerAttackComp.(*components.AttackComponent)

	attackerAttrComp, _ := attacker.GetComponent(ecs.ComponentTypeAttribute)
	attackerAttr := attackerAttrComp.(*components.AttributeComponent)

	targetAttrComp, _ := target.GetComponent(ecs.ComponentTypeAttribute)
	targetAttr := targetAttrComp.(*components.AttributeComponent)

	targetHealthComp, _ := target.GetComponent(ecs.ComponentTypeHealth)
	targetHealth := targetHealthComp.(*components.HealthComponent)

	targetStatusComp, _ := target.GetComponent(ecs.ComponentTypeStatus)

	targetPosComp, _ := target.GetComponent(ecs.ComponentTypePosition)
	targetPos := targetPosComp.(*components.PositionComponent)

	baseDamage := attackerAttack.AttackPower
	baseDamage += attackerAttr.Luck / 10

	attackerStatusComp, _ := attacker.GetComponent(ecs.ComponentTypeStatus)
	if attackerStatusComp != nil {
		attackerStatus := attackerStatusComp.(*components.StatusComponent)
		baseDamage += attackerStatus.GetAttackModifier()
	}

	terrain, _ := s.Grid.GetTerrain(targetPos.Coord)
	baseDamage += terrain.AttackBonus

	attrMultiplier := components.GetAttributeMultiplier(attackerAttr.Attribute, targetAttr.Attribute)
	damage := float64(baseDamage) * attrMultiplier

	defense := targetAttr.Defense
	if attackerAttack.AttackType == components.AttackTypeMagic {
		defense = targetAttr.MagicDefense
	}

	if targetStatusComp != nil {
		targetStatus := targetStatusComp.(*components.StatusComponent)
		defense += targetStatus.GetDefenseModifier()
	}

	defense += terrain.DefenseBonus

	damage -= float64(defense) * 0.5

	damage *= (1.0 - terrain.DamageReduction)

	hitChance := 0.95 - terrain.EvasionBonus
	if targetStatusComp != nil {
		targetStatus := targetStatusComp.(*components.StatusComponent)
		for _, st := range targetStatus.Statuses {
			if st.Type == components.StatusSpeedDown {
				hitChance += 0.1
			}
		}
	}

	payload.IsHit = rand.Float64() < hitChance
	if !payload.IsHit {
		payload.Damage = 0
		payload.IsCritical = false
		payload.IsKilled = false
		return
	}

	payload.IsCritical = rand.Float64() < attackerAttack.CriticalRate
	if payload.IsCritical {
		damage *= attackerAttack.CriticalDamage
	}

	finalDamage := int(damage)
	if finalDamage < 1 {
		finalDamage = 1
	}
	payload.Damage = finalDamage

	targetHealth.TakeDamage(finalDamage)
	payload.IsKilled = targetHealth.IsDead()

	world.PublishEvent(ecs.Event{
		Type:    ecs.EventTypeUnitDamaged,
		Payload: DamageEventPayload{EntityID: payload.TargetID, Damage: finalDamage, Source: "attack"},
	})

	if payload.IsKilled {
		posComp, _ := target.GetComponent(ecs.ComponentTypePosition)
		pos := posComp.(*components.PositionComponent)
		s.Grid.ClearOccupied(pos.Coord)

		ownerComp, _ := target.GetComponent(ecs.ComponentTypeOwner)
		owner := ownerComp.(*components.OwnerComponent)

		world.PublishEvent(ecs.Event{
			Type: ecs.EventTypeUnitDied,
			Payload: DeathEventPayload{
				EntityID: payload.TargetID,
				PlayerID: owner.PlayerID,
				KillerID: payload.AttackerID,
				Position: pos.Coord,
			},
		})

		target.Destroy()
	}
}

func (s *AttackSystem) ExecuteAttack(world *ecs.World, payload *AttackEventPayload) {
	attacker, _ := world.GetEntity(payload.AttackerID)
	attackComp, _ := attacker.GetComponent(ecs.ComponentTypeAttack)
	attack := attackComp.(*components.AttackComponent)
	attack.HasAttacked = true

	world.PublishEvent(ecs.Event{
		Type:    ecs.EventTypeUnitAttacked,
		Payload: payload,
	})
}

func (s *AttackSystem) GetAttackableTargets(world *ecs.World, attackerID ecs.EntityID, playerID string) ([]ecs.EntityID, bool) {
	attacker, ok := world.GetEntity(attackerID)
	if !ok {
		return nil, false
	}

	ownerComp, ok := attacker.GetComponent(ecs.ComponentTypeOwner)
	if !ok {
		return nil, false
	}
	owner := ownerComp.(*components.OwnerComponent)
	if owner.PlayerID != playerID {
		return nil, false
	}

	posComp, ok := attacker.GetComponent(ecs.ComponentTypePosition)
	if !ok {
		return nil, false
	}
	pos := posComp.(*components.PositionComponent)

	attackComp, ok := attacker.GetComponent(ecs.ComponentTypeAttack)
	if !ok {
		return nil, false
	}
	attack := attackComp.(*components.AttackComponent)

	if attack.HasAttacked {
		return []ecs.EntityID{}, true
	}

	attackableCells := s.Grid.GetCellsInRange(pos.Coord, attack.MaxAttackRange, attack.MinAttackRange)

	var targets []ecs.EntityID
	for _, cellCoord := range attackableCells {
		cell, ok := s.Grid.GetCell(cellCoord)
		if ok && cell.Occupied && cell.UnitID > 0 {
			targetEntity, ok := world.GetEntity(ecs.EntityID(cell.UnitID))
			if ok {
				targetOwnerComp, ok := targetEntity.GetComponent(ecs.ComponentTypeOwner)
				if ok {
					targetOwner := targetOwnerComp.(*components.OwnerComponent)
					if targetOwner.PlayerID != playerID {
						targets = append(targets, ecs.EntityID(cell.UnitID))
					}
				}
			}
		}
	}

	return targets, true
}
