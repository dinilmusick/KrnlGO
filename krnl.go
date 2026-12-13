package krnlgo

import (
	"context"
	"fmt"
	"sync"

	gutgo "github.com/dinilmusick/GutGO"
)

// Handler executes a semantic backend service.
type Handler func(ctx context.Context, payload map[string]any) (any, error)

// KernelRegistry stores and invokes semantic backend services.
type KernelRegistry struct {
	mu       sync.RWMutex
	services map[string]Handler
}

// NewKernelRegistry creates an initialized KernelRegistry.
func NewKernelRegistry() *KernelRegistry {
	return &KernelRegistry{services: make(map[string]Handler)}
}

// Register binds a named handler.
func (r *KernelRegistry) Register(name string, h Handler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.services[name] = h
}

// Execute invokes a registered service and returns a GutGO Result.
func (r *KernelRegistry) Execute(ctx context.Context, name string, payload map[string]any) gutgo.Result[any] {
	r.mu.RLock()
	h, ok := r.services[name]
	r.mu.RUnlock()
	if !ok {
		return gutgo.Failure[any](fmt.Sprintf("service %q not registered", name))
	}
	res, err := h(ctx, payload)
	if err != nil {
		return gutgo.Failure[any](err.Error())
	}
	return gutgo.Success(res)
}
