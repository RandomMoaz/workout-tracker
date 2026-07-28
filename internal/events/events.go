// Package events implements the OBSERVER pattern.
//
// The service layer publishes domain events (a workout was logged, a personal
// record was set) without knowing who cares. Subscribers register interest and
// react independently — logging, notifications, achievements, analytics — so
// new reactions can be added without touching the code that emits the event.
package events

import (
	"sync"

	"workout-api/internal/models"
)

// Event type names.
const (
	WorkoutLogged  = "workout.logged"
	PersonalRecord = "workout.pr"
)

// Event is a domain event carrying just enough context for subscribers.
type Event struct {
	Type    string
	Workout models.Workout
	Message string // human-readable detail, used by PR events
}

// Handler reacts to an event. Implement this, or use HandlerFunc for closures.
type Handler interface {
	Handle(Event)
}

// HandlerFunc adapts an ordinary function to the Handler interface.
type HandlerFunc func(Event)

// Handle calls the wrapped function.
func (f HandlerFunc) Handle(e Event) { f(e) }

// Publisher is the "subject": it keeps a registry of handlers per event type.
type Publisher struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

// NewPublisher returns an empty publisher.
func NewPublisher() *Publisher {
	return &Publisher{handlers: make(map[string][]Handler)}
}

// Subscribe registers a handler for a given event type.
func (p *Publisher) Subscribe(eventType string, h Handler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers[eventType] = append(p.handlers[eventType], h)
}

// Publish delivers an event to every subscriber of its type.
// Delivery is synchronous here; swapping in a goroutine + channel would make
// it asynchronous without changing any caller.
func (p *Publisher) Publish(e Event) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, h := range p.handlers[e.Type] {
		h.Handle(e)
	}
}
