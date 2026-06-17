package ecs

import (
	"testing"
)

type TestComponent struct {
	Value int
}

func (c *TestComponent) Type() ComponentType {
	return 100
}

type TestSystem struct {
	*BaseSystem
	Updated int
}

func (s *TestSystem) Name() string {
	return "TestSystem"
}

func (s *TestSystem) Update(world *World, dt float64) {
	entities := s.GetEntities(world)
	s.Updated += len(entities)
}

func TestWorldCreateEntity(t *testing.T) {
	world := NewWorld()
	entity := world.NewEntity()

	if entity.ID == 0 {
		t.Error("Expected entity ID to be non-zero")
	}

	if world.EntityCount() != 1 {
		t.Errorf("Expected entity count to be 1, got %d", world.EntityCount())
	}
}

func TestEntityAddComponent(t *testing.T) {
	world := NewWorld()
	entity := world.NewEntity()

	comp := &TestComponent{Value: 42}
	entity.AddComponent(comp)

	if !entity.HasComponent(100) {
		t.Error("Expected entity to have TestComponent")
	}

	retrieved, ok := entity.GetComponent(100)
	if !ok {
		t.Fatal("Expected to retrieve TestComponent")
	}

	if retrieved.(*TestComponent).Value != 42 {
		t.Errorf("Expected value 42, got %d", retrieved.(*TestComponent).Value)
	}
}

func TestEntityRemoveComponent(t *testing.T) {
	world := NewWorld()
	entity := world.NewEntity()

	comp := &TestComponent{Value: 42}
	entity.AddComponent(comp)
	entity.RemoveComponent(100)

	if entity.HasComponent(100) {
		t.Error("Expected entity to not have TestComponent after removal")
	}
}

func TestSystemFilter(t *testing.T) {
	world := NewWorld()

	system := &TestSystem{
		BaseSystem: NewBaseSystem(100),
	}
	world.AddSystem(system)

	e1 := world.NewEntity()
	e1.AddComponent(&TestComponent{Value: 1})

	e2 := world.NewEntity()
	e2.AddComponent(&TestComponent{Value: 2})

	world.NewEntity()

	world.Update(0.1)

	if system.Updated != 2 {
		t.Errorf("Expected system to update 2 entities, got %d", system.Updated)
	}
}

func TestWorldRemoveEntity(t *testing.T) {
	world := NewWorld()
	entity := world.NewEntity()

	world.RemoveEntity(entity.ID)

	if world.EntityCount() != 0 {
		t.Errorf("Expected entity count to be 0, got %d", world.EntityCount())
	}

	_, ok := world.GetEntity(entity.ID)
	if ok {
		t.Error("Expected entity to not be found after removal")
	}
}
