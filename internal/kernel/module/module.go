// Package module defines the feature-module contract and an ordered registry.
package module

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// Module is implemented by every backend feature package.
type Module interface {
	Name() string
	Migrations() []store.Migration
	RegisterTools(r *tools.Registry)
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Registry stores modules in fixed order.
type Registry struct {
	mu      sync.RWMutex
	order   []string
	modules map[string]Module
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{modules: map[string]Module{}}
}

// Register adds a module. Names must be unique.
func (r *Registry) Register(m Module) error {
	if m == nil {
		return errors.New("module is nil")
	}
	name := m.Name()
	if name == "" {
		return errors.New("module name is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.modules[name]; exists {
		return fmt.Errorf("duplicate module %q", name)
	}
	r.modules[name] = m
	r.order = append(r.order, name)
	return nil
}

// MustRegister registers and panics on error.
func (r *Registry) MustRegister(m Module) {
	if err := r.Register(m); err != nil {
		panic(err)
	}
}

// Names returns module names in registration order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.order...)
}

// Get returns a module by name.
func (r *Registry) Get(name string) (Module, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.modules[name]
	return m, ok
}

// All returns modules in registration order.
func (r *Registry) All() []Module {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Module, 0, len(r.order))
	for _, n := range r.order {
		out = append(out, r.modules[n])
	}
	return out
}

// Migrations collects migrations from every module in order.
func (r *Registry) Migrations() []store.Migration {
	var out []store.Migration
	for _, m := range r.All() {
		out = append(out, m.Migrations()...)
	}
	return out
}

// RegisterTools registers every module's tools.
func (r *Registry) RegisterTools(reg *tools.Registry) error {
	for _, m := range r.All() {
		m.RegisterTools(reg)
	}
	return nil
}

// Start starts modules in order.
func (r *Registry) Start(ctx context.Context) error {
	for _, m := range r.All() {
		if err := m.Start(ctx); err != nil {
			return fmt.Errorf("start module %s: %w", m.Name(), err)
		}
	}
	return nil
}

// Stop stops modules in reverse order, joining errors.
func (r *Registry) Stop(ctx context.Context) error {
	all := r.All()
	var errs []error
	for i := len(all) - 1; i >= 0; i-- {
		if err := all[i].Stop(ctx); err != nil {
			errs = append(errs, fmt.Errorf("stop module %s: %w", all[i].Name(), err))
		}
	}
	return errors.Join(errs...)
}
