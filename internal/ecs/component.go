package ecs

type ComponentType int

const (
	ComponentTypePosition ComponentType = iota
	ComponentTypeHealth
	ComponentTypeAttack
	ComponentTypeMovement
	ComponentTypeAttribute
	ComponentTypeStatus
	ComponentTypeOwner
)

type Component interface {
	Type() ComponentType
}

type ComponentMap map[ComponentType]Component

func (m ComponentMap) Get(ctype ComponentType) (Component, bool) {
	c, ok := m[ctype]
	return c, ok
}

func (m ComponentMap) Set(c Component) {
	m[c.Type()] = c
}

func (m ComponentMap) Remove(ctype ComponentType) {
	delete(m, ctype)
}

func (m ComponentMap) Has(ctype ComponentType) bool {
	_, ok := m[ctype]
	return ok
}
