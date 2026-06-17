package ecs

type System interface {
	Name() string
	Update(world *World, dt float64)
	RequiredComponents() []ComponentType
}

type BaseSystem struct {
	required []ComponentType
}

func NewBaseSystem(required ...ComponentType) *BaseSystem {
	return &BaseSystem{required: required}
}

func (s *BaseSystem) RequiredComponents() []ComponentType {
	return s.required
}

func (s *BaseSystem) GetEntities(world *World) []*Entity {
	var entities []*Entity
	for _, e := range world.Entities {
		if e.HasComponents(s.required...) {
			entities = append(entities, e)
		}
	}
	return entities
}
