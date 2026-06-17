package ai

import (
	"math/rand"
	"time"

	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/game"
	"tss20/internal/hexgrid"
)

type AIDifficulty int

const (
	AIDifficultyEasy AIDifficulty = iota
	AIDifficultyNormal
	AIDifficultyHard
)

type BattleAI struct {
	PlayerID   string
	EnemyID    string
	Difficulty AIDifficulty
	root       BTNode
	ctx        *AIContext
	ThinkDelay time.Duration
}

func NewBattleAI(playerID, enemyID string, difficulty AIDifficulty) *BattleAI {
	ai := &BattleAI{
		PlayerID:   playerID,
		EnemyID:    enemyID,
		Difficulty: difficulty,
	}

	switch difficulty {
	case AIDifficultyEasy:
		ai.ThinkDelay = 800 * time.Millisecond
	case AIDifficultyNormal:
		ai.ThinkDelay = 500 * time.Millisecond
	case AIDifficultyHard:
		ai.ThinkDelay = 300 * time.Millisecond
	}

	ai.root = ai.buildBehaviorTree()
	return ai
}

func (ai *BattleAI) buildBehaviorTree() BTNode {
	return NewSelector("root",
		NewSequence("try_attack_then_move",
			NewCondition("has_active_units", func(ctx *AIContext) bool {
				return ctx.HasUnitsThatCanAct()
			}),
			NewAction("pick_next_unit", ai.pickNextUnit),
			NewSelector("attack_or_move",
				NewSequence("try_attack",
					NewCondition("can_attack", ai.unitCanAttack),
					NewAction("find_best_target", ai.findBestAttackTarget),
					NewCondition("has_valid_target", ai.hasValidTarget),
					NewAction("execute_attack", ai.executeAttack),
				),
				NewSequence("try_move",
					NewCondition("can_move", ai.unitCanMove),
					NewAction("find_best_position", ai.findBestMovePosition),
					NewAction("execute_move", ai.executeMove),
				),
				NewAction("skip_unit", ai.skipUnit),
			),
		),
		NewAction("end_turn", ai.endTurn),
	)
}

func (ai *BattleAI) pickNextUnit(ctx *AIContext) NodeStatus {
	for _, unit := range ctx.MyUnits {
		if ctx.CurrentUnit != nil && ctx.CurrentUnit.ID == unit.ID {
			continue
		}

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
			ctx.CurrentUnit = unit
			ctx.TargetUnit = nil
			return NodeStatusSuccess
		}
	}
	return NodeStatusFailure
}

func (ai *BattleAI) unitCanAttack(ctx *AIContext) bool {
	if ctx.CurrentUnit == nil {
		return false
	}
	attackComp, ok := ctx.CurrentUnit.GetComponent(ecs.ComponentTypeAttack)
	if !ok {
		return false
	}
	attack := attackComp.(*components.AttackComponent)
	return !attack.HasAttacked
}

func (ai *BattleAI) findBestAttackTarget(ctx *AIContext) NodeStatus {
	if ctx.CurrentUnit == nil {
		return NodeStatusFailure
	}

	target, score := ctx.FindBestAttackTarget(ctx.CurrentUnit)
	if target == nil || score <= 0 {
		return NodeStatusFailure
	}

	if ai.Difficulty == AIDifficultyEasy {
		if rand.Float64() < 0.3 {
			return NodeStatusFailure
		}
	}

	ctx.TargetUnit = target
	return NodeStatusSuccess
}

func (ai *BattleAI) hasValidTarget(ctx *AIContext) bool {
	return ctx.TargetUnit != nil
}

func (ai *BattleAI) executeAttack(ctx *AIContext) NodeStatus {
	if ctx.CurrentUnit == nil || ctx.TargetUnit == nil {
		return NodeStatusFailure
	}

	action := game.Action{
		Type:      game.ActionTypeAttack,
		PlayerID:  ai.PlayerID,
		EntityID:  ctx.CurrentUnit.ID,
		TargetID:  ctx.TargetUnit.ID,
		Timestamp: time.Now(),
	}

	ctx.Actions = append(ctx.Actions, AIAction{
		Type:     AIActionAttack,
		EntityID: ctx.CurrentUnit.ID,
		TargetID: ctx.TargetUnit.ID,
	})

	ctx.ActionTaken = true
	return NodeStatusSuccess
}

func (ai *BattleAI) unitCanMove(ctx *AIContext) bool {
	if ctx.CurrentUnit == nil {
		return false
	}
	moveComp, ok := ctx.CurrentUnit.GetComponent(ecs.ComponentTypeMovement)
	if !ok {
		return false
	}
	move := moveComp.(*components.MovementComponent)
	return !move.HasMoved && move.CurrentMovePoint > 0
}

func (ai *BattleAI) findBestMovePosition(ctx *AIContext) NodeStatus {
	if ctx.CurrentUnit == nil {
		return NodeStatusFailure
	}

	pos, score := ctx.FindBestMovePosition(ctx.CurrentUnit)
	if score <= -500 {
		return NodeStatusFailure
	}

	if ai.Difficulty == AIDifficultyEasy {
		reachable, ok := ctx.MoveSystem.GetReachableCells(ctx.World, ctx.CurrentUnit.ID, ai.PlayerID)
		if ok && len(reachable) > 0 {
			cells := make([]hexgrid.HexCoord, 0, len(reachable))
			for c := range reachable {
				cells = append(cells, c)
			}
			if len(cells) > 0 {
				pos = cells[rand.Intn(len(cells))]
			}
		}
	}

	ctx.TargetPosition = pos
	return NodeStatusSuccess
}

func (ai *BattleAI) executeMove(ctx *AIContext) NodeStatus {
	if ctx.CurrentUnit == nil {
		return NodeStatusFailure
	}

	action := game.Action{
		Type:        game.ActionTypeMove,
		PlayerID:    ai.PlayerID,
		EntityID:    ctx.CurrentUnit.ID,
		TargetCoord: ctx.TargetPosition,
		Timestamp:   time.Now(),
	}

	ctx.Actions = append(ctx.Actions, AIAction{
		Type:        AIActionMove,
		EntityID:    ctx.CurrentUnit.ID,
		TargetCoord: ctx.TargetPosition,
	})

	ctx.ActionTaken = true
	return NodeStatusSuccess
}

func (ai *BattleAI) skipUnit(ctx *AIContext) NodeStatus {
	ctx.CurrentUnit = nil
	ctx.TargetUnit = nil
	return NodeStatusSuccess
}

func (ai *BattleAI) endTurn(ctx *AIContext) NodeStatus {
	ctx.Actions = append(ctx.Actions, AIAction{
		Type: AIActionEndTurn,
	})
	ctx.ActionTaken = true
	return NodeStatusSuccess
}

func (ai *BattleAI) Think(world *ecs.World, grid *hexgrid.HexGrid,
	moveSys MoveSystemInterface, attackSys AttackSystemInterface) []AIAction {

	ai.ctx = &AIContext{
		World:        world,
		Grid:         grid,
		PlayerID:     ai.PlayerID,
		EnemyPlayerID: ai.EnemyID,
		Actions:      make([]AIAction, 0),
		MoveSystem:   moveSys,
		AttackSystem: attackSys,
	}

	ai.ctx.Refresh()

	maxIterations := len(ai.ctx.MyUnits) + 2
	for i := 0; i < maxIterations; i++ {
		if len(ai.ctx.EnemyUnits) == 0 {
			break
		}

		ai.ctx.ActionTaken = false
		ai.ctx.CurrentUnit = nil
		ai.ctx.TargetUnit = nil

		status := ai.root.Execute(ai.ctx)

		if len(ai.ctx.Actions) > 0 && ai.ctx.Actions[len(ai.ctx.Actions)-1].Type == AIActionEndTurn {
			break
		}

		if !ai.ctx.HasUnitsThatCanAct() {
			if len(ai.ctx.Actions) == 0 || ai.ctx.Actions[len(ai.ctx.Actions)-1].Type != AIActionEndTurn {
				ai.ctx.Actions = append(ai.ctx.Actions, AIAction{Type: AIActionEndTurn})
			}
			break
		}

		if status == NodeStatusFailure && !ai.ctx.ActionTaken {
			if len(ai.ctx.Actions) == 0 || ai.ctx.Actions[len(ai.ctx.Actions)-1].Type != AIActionEndTurn {
				ai.ctx.Actions = append(ai.ctx.Actions, AIAction{Type: AIActionEndTurn})
			}
			break
		}
	}

	if len(ai.ctx.Actions) == 0 {
		ai.ctx.Actions = append(ai.ctx.Actions, AIAction{Type: AIActionEndTurn})
	}

	return ai.ctx.Actions
}

func (ai *BattleAI) GetThinkDelay() time.Duration {
	return ai.ThinkDelay
}
