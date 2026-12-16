package krnlgo

import "sync"

type ServiceRuntime struct {
	mu       sync.RWMutex
	services map[string]map[string]any
	state    map[string]any
	events   []string
}

func NewServiceRuntime() *ServiceRuntime {
	return &ServiceRuntime{
		services: map[string]map[string]any{},
		state:    map[string]any{},
		events:   []string{},
	}
}

func (r *ServiceRuntime) Register(name string, meta map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.services[name] = meta
	r.events = append(r.events, "register:"+name)
}

func (r *ServiceRuntime) Resolve(name string) (map[string]any, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.services[name]
	return m, ok
}

func (r *ServiceRuntime) SetState(k string, v any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state[k] = v
}

func (r *ServiceRuntime) GetState(k string) (any, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.state[k]
	return v, ok
}

func (r *ServiceRuntime) Events() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.events))
	copy(out, r.events)
	return out
}
