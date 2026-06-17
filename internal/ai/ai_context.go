package ai

import (
	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type AIContext struct {
	World          *ecs.World
	Grid           *hexgrid.HexGrid
	PlayerID       string
	EnemyPlayerID  string
	MyUnits        []*ecs.Entity
	EnemyUnits     []*ecs.Entity
	CurrentUnit    *ecs.Entity
	TargetUnit     *ecs.Entity
	TargetPosition hexgrid.HexCoord
	ActionTaken    bool
	Actions        []AIAction
	MoveSystem     MoveSystemInterface
	AttackSystem   AttackSystemInterface
}

type AIAction struct {
	Type        int
	EntityID    ecs.EntityID
	TargetCoord hexgrid.HexCoord
	TargetID    ecs.EntityID
	Score       float64
}

const (
	AIActionMove = iota
	AIActionAttack
	AIActionEndTurn
)

type MoveSystemInterface interface {
	GetReachableCells(world *ecs.World, entityID ecs.EntityID, playerID string) (map[hexgrid.HexCoord]int, bool)
}

type AttackSystemInterface interface {
	GetAttackableTargets(world *ecs.World, entityID ecs.EntityID, playerID string) ([]ecs.EntityID, bool)
}

func (ctx *AIContext) Refresh() {
	ctx.MyUnits = nil
	ctx.EnemyUnits = nil
	ctx.ActionTaken = false

	for _, e := range ctx.World.Entities {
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
		if health.IsDead() {
			continue
		}

		if owner.PlayerID == ctx.PlayerID {
			ctx.MyUnits = append(ctx.MyUnits, e)
		} else {
			ctx.EnemyUnits = append(ctx.EnemyUnits, e)
		}
	}
}

func (ctx *AIContext) HasUnitsThatCanAct() bool {
	for _, unit := range ctx.MyUnits {
		moveComp, ok := unit.GetComponent(ecs.ComponentTypeMovement)
		if !ok {
			continue
		}
		move := moveComp.(*components.MovementComponent)

		attackComp, ok := unit.GetComponent(ecs.ComponentTypeAttack)
		if !ok {
			continue
		}
		attack := attackComp.(*components.AttackComponent)

		statusComp, ok := unit.GetComponent(ecs.ComponentTypeStatus)
		if ok {
			status := statusComp.(*components.StatusComponent)
			if status.IsStunned() {
				continue
			}
		}

		if !move.HasMoved || !attack.HasAttacked {
			return true
		}
	}
	return false
}

func (ctx *AIContext) EvaluateAttack(attacker, target *ecs.Entity) float64 {
	var score float64

	attackerAttackComp, _ := attacker.GetComponent(ecs.ComponentTypeAttack)
	attackerAttack := attackerAttackComp.(*components.AttackComponent)

	attackerAttrComp, _ := attacker.GetComponent(ecs.ComponentTypeAttribute)
	attackerAttr := attackerAttrComp.(*components.AttributeComponent)

	targetHealthComp, _ := target.GetComponent(ecs.ComponentTypeHealth)
	targetHealth := targetHealthComp.(*components.HealthComponent)

	targetAttrComp, _ := target.GetComponent(ecs.ComponentTypeAttribute)
	targetAttr := targetAttrComp.(*components.AttributeComponent)

	baseDamage := float64(attackerAttack.AttackPower)
	attrMultiplier := components.GetAttributeMultiplier(attackerAttr.Attribute, targetAttr.Attribute)
	damage := baseDamage * attrMultiplier
	defense := float64(targetAttr.Defense)
	if attackerAttack.AttackType == components.AttackTypeMagic {
		defense = float64(targetAttr.MagicDefense)
	}
	actualDamage := damage - defense*0.5
	if actualDamage < 1 {
		actualDamage = 1
	}

	score += (actualDamage / float64(targetHealth.MaxHP)) * 100

	if actualDamage >= float64(targetHealth.CurrentHP) {
		score += 200
	}

	if targetHealth.GetHPPercent() < 0.3 {
		score += 50
	}

	if targetHealth.CurrentHP > attackerAttack.AttackPower*2 {
		score -= 20
	}

	return score
}

func (ctx *AIContext) EvaluatePosition(unit *ecs.Entity, pos hexgrid.HexCoord) float64 {
	var score float64

	posComp, _ := unit.GetComponent(ecs.ComponentTypePosition)
	unitPos := posComp.(*components.PositionComponent)

	terrain, ok := ctx.Grid.GetTerrain(pos)
	if ok {
		score += float64(terrain.DefenseBonus) * 5
		score += terrain.EvasionBonus * 30
	}

	minDistToEnemy := 999
	for _, enemy := range ctx.EnemyUnits {
		enemyPosComp, _ := enemy.GetComponent(ecs.ComponentTypePosition)
		enemyPos := enemyPosComp.(*components.PositionComponent)
		dist := ctx.Grid.GetDistance(pos, enemyPos.Coord)
		if dist < minDistToEnemy {
			minDistToEnemy = dist
		}
	}

	attackComp, _ := unit.GetComponent(ecs.ComponentTypeAttack)
	attack := attackComp.(*components.AttackComponent)

	if minDistToEnemy >= attack.MinAttackRange && minDistToEnemy <= attack.MaxAttackRange {
		score += 80
	} else if minDistToEnemy < attack.MinAttackRange {
		score -= 30
	} else {
		score -= float64(minDistToEnemy-attack.MaxAttackRange) * 5
	}

	_ = unitPos
	return score
}

func (ctx *AIContext) FindBestAttackTarget(unit *ecs.Entity) (*ecs.Entity, float64) {
	var bestTarget *ecs.Entity
	var bestScore float64 = -999

	attackableIDs, ok := ctx.AttackSystem.GetAttackableTargets(ctx.World, unit.ID, ctx.PlayerID)
	if !ok || len(attackableIDs) == 0 {
		return nil, 0
	}

	for _, targetID := range attackableIDs {
		target, ok := ctx.World.GetEntity(targetID)
		if !ok {
			continue
		}

		score := ctx.EvaluateAttack(unit, target)
		if score > bestScore {
			bestScore = score
			bestTarget = target
		}
	}

	return bestTarget, bestScore
}

func (ctx *AIContext) FindBestMovePosition(unit *ecs.Entity) (hexgrid.HexCoord, float64) {
	var bestPos hexgrid.HexCoord
	var bestScore float64 = -999

	reachable, ok := ctx.MoveSystem.GetReachableCells(ctx.World, unit.ID, ctx.PlayerID)
	if !ok || len(reachable) == 0 {
		posComp, _ := unit.GetComponent(ecs.ComponentTypePosition)
		return posComp.(*components.PositionComponent).Coord, 0
	}

	for pos := range reachable {
		score := ctx.EvaluatePosition(unit, pos)
		if score > bestScore {
			bestScore = score
			bestPos = pos
		}
	}

	return bestPos, bestScore
}

func (ctx *AIContext) GetWeakestAlly() *ecs.Entity {
	var weakest *ecs.Entity
	minHP := 99999
	for _, unit := range ctx.MyUnits {
		healthComp, _ := unit.GetComponent(ecs.ComponentTypeHealth)
		health := healthComp.(*components.HealthComponent)
		if health.CurrentHP < minHP {
			minHP = health.CurrentHP
			weakest = unit
		}
	}
	return weakest
}

func (ctx *AIContext) GetStrongestEnemy() *ecs.Entity {
	var strongest *ecs.Entity
	maxAttack := -1
	for _, enemy := range ctx.EnemyUnits {
		attackComp, ok := enemy.GetComponent(ecs.ComponentTypeAttack)
		if !ok {
			continue
		}
		attack := attackComp.(*components.AttackComponent)
		if attack.AttackPower > maxAttack {
			maxAttack = attack.AttackPower
			strongest = enemy
		}
	}
	return strongest
}
