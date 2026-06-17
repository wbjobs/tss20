package components

import "tss20/internal/ecs"

type StatusEffect int

const (
	StatusNone StatusEffect = iota
	StatusStun
	StatusPoison
	StatusBurn
	StatusFreeze
	StatusDefenseUp
	StatusAttackUp
	StatusSpeedDown
)

type StatusInstance struct {
	Type     StatusEffect
	Duration int
	Value    int
}

type StatusComponent struct {
	Statuses []StatusInstance
}

func (c *StatusComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeStatus
}

func NewStatusComponent() *StatusComponent {
	return &StatusComponent{
		Statuses: make([]StatusInstance, 0),
	}
}

func (c *StatusComponent) AddStatus(status StatusEffect, duration int, value int) {
	for i, s := range c.Statuses {
		if s.Type == status {
			if duration > c.Statuses[i].Duration {
				c.Statuses[i].Duration = duration
			}
			if value > c.Statuses[i].Value {
				c.Statuses[i].Value = value
			}
			return
		}
	}
	c.Statuses = append(c.Statuses, StatusInstance{
		Type:     status,
		Duration: duration,
		Value:    value,
	})
}

func (c *StatusComponent) RemoveStatus(status StatusEffect) {
	for i, s := range c.Statuses {
		if s.Type == status {
			c.Statuses = append(c.Statuses[:i], c.Statuses[i+1:]...)
			return
		}
	}
}

func (c *StatusComponent) HasStatus(status StatusEffect) bool {
	for _, s := range c.Statuses {
		if s.Type == status {
			return true
		}
	}
	return false
}

func (c *StatusComponent) ProcessTurn() (damage int, effects []StatusEffect) {
	var remaining []StatusInstance
	for _, s := range c.Statuses {
		s.Duration--
		if s.Duration > 0 {
			remaining = append(remaining, s)
		}
		switch s.Type {
		case StatusPoison:
			damage += s.Value
		case StatusBurn:
			damage += s.Value
		}
		if s.Duration <= 0 {
			effects = append(effects, s.Type)
		}
	}
	c.Statuses = remaining
	return damage, effects
}

func (c *StatusComponent) IsStunned() bool {
	return c.HasStatus(StatusStun) || c.HasStatus(StatusFreeze)
}

func (c *StatusComponent) GetDefenseModifier() int {
	mod := 0
	for _, s := range c.Statuses {
		switch s.Type {
		case StatusDefenseUp:
			mod += s.Value
		}
	}
	return mod
}

func (c *StatusComponent) GetAttackModifier() int {
	mod := 0
	for _, s := range c.Statuses {
		switch s.Type {
		case StatusAttackUp:
			mod += s.Value
		}
	}
	return mod
}

func (c *StatusComponent) GetSpeedModifier() int {
	mod := 0
	for _, s := range c.Statuses {
		switch s.Type {
		case StatusSpeedDown:
			mod -= s.Value
		}
	}
	return mod
}
