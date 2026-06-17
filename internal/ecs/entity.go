package ecs

type EntityID uint64

type Entity struct {
	ID         EntityID
	Components ComponentMap
	World      *World
}

func NewEntity(id EntityID, world *World) *Entity {
	return &Entity{
		ID:         id,
		Components: make(ComponentMap),
		World:      world,
	}
}

func (e *Entity) AddComponent(c Component) {
	e.Components.Set(c)
	e.World.onComponentAdded(e, c)
}

func (e *Entity) RemoveComponent(ctype ComponentType) {
	e.Components.Remove(ctype)
	e.World.onComponentRemoved(e, ctype)
}

func (e *Entity) GetComponent(ctype ComponentType) (Component, bool) {
	return e.Components.Get(ctype)
}

func (e *Entity) HasComponent(ctype ComponentType) bool {
	return e.Components.Has(ctype)
}

func (e *Entity) HasComponents(ctypes ...ComponentType) bool {
	for _, ct := range ctypes {
		if !e.Components.Has(ct) {
			return false
		}
	}
	return true
}

func (e *Entity) Destroy() {
	e.World.RemoveEntity(e.ID)
}
