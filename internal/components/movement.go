package components

import "tss20/internal/ecs"

type MovementComponent struct {
	MaxMovePoint   int
	CurrentMovePoint int
	HasMoved       bool
}

func (c *MovementComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeMovement
}

func NewMovementComponent(maxMovePoint int) *MovementComponent {
	return &MovementComponent{
		MaxMovePoint:     maxMovePoint,
		CurrentMovePoint: maxMovePoint,
		HasMoved:         false,
	}
}

func (c *MovementComponent) CanMove(cost int) bool {
	return !c.HasMoved && c.CurrentMovePoint >= cost
}

func (c *MovementComponent) ConsumeMovePoint(cost int) bool {
	if !c.CanMove(cost) {
		return false
	}
	c.CurrentMovePoint -= cost
	if c.CurrentMovePoint <= 0 {
		c.HasMoved = true
	}
	return true
}

func (c *MovementComponent) ResetTurn() {
	c.CurrentMovePoint = c.MaxMovePoint
	c.HasMoved = false
}
