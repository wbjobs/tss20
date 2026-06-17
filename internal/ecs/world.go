package ecs

import (
	"sync"
)

type World struct {
	mu         sync.RWMutex
	Entities   map[EntityID]*Entity
	Systems    []System
	nextEntityID EntityID
	eventBus   *EventBus
}

func NewWorld() *World {
	return &World{
		Entities: make(map[EntityID]*Entity),
		Systems:  make([]System, 0),
		eventBus: NewEventBus(),
	}
}

func (w *World) NewEntity() *Entity {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.nextEntityID++
	e := NewEntity(w.nextEntityID, w)
	w.Entities[e.ID] = e
	return e
}

func (w *World) GetEntity(id EntityID) (*Entity, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	e, ok := w.Entities[id]
	return e, ok
}

func (w *World) RemoveEntity(id EntityID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.Entities, id)
}

func (w *World) AddSystem(s System) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Systems = append(w.Systems, s)
}

func (w *World) Update(dt float64) {
	w.mu.RLock()
	systems := make([]System, len(w.Systems))
	copy(systems, w.Systems)
	w.mu.RUnlock()

	for _, s := range systems {
		s.Update(w, dt)
	}
}

func (w *World) onComponentAdded(e *Entity, c Component) {
	w.PublishEvent(Event{
		Type:    EventTypeComponentAdded,
		Payload: ComponentEventPayload{EntityID: e.ID, Component: c},
	})
}

func (w *World) onComponentRemoved(e *Entity, ctype ComponentType) {
	w.PublishEvent(Event{
		Type:    EventTypeComponentRemoved,
		Payload: ComponentEventPayload{EntityID: e.ID, ComponentType: ctype},
	})
}

func (w *World) Subscribe(eventType EventType, handler EventHandler) {
	w.eventBus.Subscribe(eventType, handler)
}

func (w *World) Unsubscribe(eventType EventType, handler EventHandler) {
	w.eventBus.Unsubscribe(eventType, handler)
}

func (w *World) PublishEvent(event Event) {
	w.eventBus.Publish(event)
}

func (w *World) EntityCount() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return len(w.Entities)
}
