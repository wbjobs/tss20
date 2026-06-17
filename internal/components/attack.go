package components

import "tss20/internal/ecs"

type AttackComponent struct {
	AttackPower     int
	MinAttackRange  int
	MaxAttackRange  int
	AttackType      AttackType
	CriticalRate    float64
	CriticalDamage  float64
	HasAttacked     bool
}

type AttackType int

const (
	AttackTypeMelee AttackType = iota
	AttackTypeRanged
	AttackTypeMagic
)

func (c *AttackComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeAttack
}

func NewAttackComponent(attackPower, minRange, maxRange int, attackType AttackType) *AttackComponent {
	return &AttackComponent{
		AttackPower:    attackPower,
		MinAttackRange: minRange,
		MaxAttackRange: maxRange,
		AttackType:     attackType,
		CriticalRate:   0.1,
		CriticalDamage: 1.5,
		HasAttacked:    false,
	}
}

func (c *AttackComponent) CanAttackAt(distance int) bool {
	return distance >= c.MinAttackRange && distance <= c.MaxAttackRange
}

func (c *AttackComponent) ResetTurn() {
	c.HasAttacked = false
}
