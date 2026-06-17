package components

import "tss20/internal/ecs"

type HealthComponent struct {
	MaxHP     int
	CurrentHP int
	HpRegen   int
}

func (c *HealthComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeHealth
}

func NewHealthComponent(maxHP int) *HealthComponent {
	return &HealthComponent{
		MaxHP:     maxHP,
		CurrentHP: maxHP,
		HpRegen:   0,
	}
}

func (c *HealthComponent) TakeDamage(damage int) int {
	if damage < 0 {
		damage = 0
	}
	c.CurrentHP -= damage
	if c.CurrentHP < 0 {
		c.CurrentHP = 0
	}
	return damage
}

func (c *HealthComponent) Heal(amount int) int {
	if amount < 0 {
		amount = 0
	}
	oldHP := c.CurrentHP
	c.CurrentHP += amount
	if c.CurrentHP > c.MaxHP {
		c.CurrentHP = c.MaxHP
	}
	return c.CurrentHP - oldHP
}

func (c *HealthComponent) IsDead() bool {
	return c.CurrentHP <= 0
}

func (c *HealthComponent) GetHPPercent() float64 {
	if c.MaxHP <= 0 {
		return 0
	}
	return float64(c.CurrentHP) / float64(c.MaxHP)
}
