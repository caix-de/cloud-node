package daemon

import (
	"context"
	"sync"
	"time"
)

// serviceRegistry tracks the forwarded services so that they can be stopped.
type serviceRegistry struct {
	mu     sync.Mutex
	active map[int]*forwarding
}

type forwarding struct {
	cancel context.CancelFunc
}

var services = &serviceRegistry{active: make(map[int]*forwarding)}

// start registers a service and stops a previous forwarding of the same ID. The
// context is cancelled by stop; done must be called when forwarding has ended.
func (r *serviceRegistry) start(serviceID int) (ctx context.Context, done func()) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if previous, ok := r.active[serviceID]; ok {
		previous.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	current := &forwarding{cancel: cancel}
	r.active[serviceID] = current

	return ctx, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		cancel()
		if r.active[serviceID] == current {
			delete(r.active, serviceID)
		}
	}
}

// stop ends the forwarding of a service and reports whether there was one.
func (r *serviceRegistry) stop(serviceID int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.active[serviceID]
	if ok {
		current.cancel()
		delete(r.active, serviceID)
	}
	return ok
}

// sleep waits for the delay and returns false if ctx is cancelled first.
func sleep(ctx context.Context, delay time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(delay):
		return true
	}
}
