package ecs

import (
	"sync"
)

type EventType int

const (
	EventTypeComponentAdded EventType = iota
	EventTypeComponentRemoved
	EventTypeEntityCreated
	EventTypeEntityDestroyed
	EventTypeUnitMoved
	EventTypeUnitAttacked
	EventTypeUnitDamaged
	EventTypeUnitDied
	EventTypeTurnStarted
	EventTypeTurnEnded
	EventTypeGameEnded
)

type EventHandler func(Event)

type Event struct {
	Type    EventType
	Payload interface{}
}

type ComponentEventPayload struct {
	EntityID      EntityID
	Component     Component
	ComponentType ComponentType
}

type EventBus struct {
	mu       sync.RWMutex
	handlers map[EventType][]EventHandler
}

func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[EventType][]EventHandler),
	}
}

func (eb *EventBus) Subscribe(eventType EventType, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

func (eb *EventBus) Unsubscribe(eventType EventType, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	handlers := eb.handlers[eventType]
	for i, h := range handlers {
		if &h == &handler {
			eb.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	handlers, ok := eb.handlers[event.Type]
	eb.mu.RUnlock()
	if !ok {
		return
	}
	for _, handler := range handlers {
		handler(event)
	}
}
