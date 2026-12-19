package events

import "sync"

// Handler receives an event payload.
type Handler func(name string, payload any)

// EmitFunc is the frontend emit hook installed by the shell (Wails Event.Emit).
type EmitFunc func(name string, payload any)

// Bus is a tiny in-process pub/sub used by the runtime and tests.
type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	emit     EmitFunc
}

// NewBus creates an empty bus.
func NewBus() *Bus {
	return &Bus{handlers: map[string][]Handler{}}
}

// SetEmit installs the frontend emit function. Emit calls it in addition to local handlers.
func (b *Bus) SetEmit(fn EmitFunc) {
	b.mu.Lock()
	b.emit = fn
	b.mu.Unlock()
}

// Subscribe registers a handler for an event name (or "*" for all events).
func (b *Bus) Subscribe(name string, fn Handler) {
	b.mu.Lock()
	b.handlers[name] = append(b.handlers[name], fn)
	b.mu.Unlock()
}

// Emit delivers payload to local handlers and the frontend emit hook.
func (b *Bus) Emit(name string, payload any) {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers[name]...)
	hs = append(hs, b.handlers["*"]...)
	emit := b.emit
	b.mu.RUnlock()
	for _, h := range hs {
		h(name, payload)
	}
	if emit != nil {
		emit(name, payload)
	}
}

// Changed emits islamic-guide:changed for a module mutation.
func (b *Bus) Changed(module, action string, ids ...int64) {
	b.Emit(Changed, ChangedPayload{Module: module, Action: action, IDs: ids})
}
