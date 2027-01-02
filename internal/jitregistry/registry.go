// Package jitregistry guards executable mappings while native calls are active.
package jitregistry

import "sync"

// Registry is safe for concurrent use. Its zero value is ready to use.
// Calls may run concurrently; release waits until all current calls return.
// A release also temporarily blocks calls to other mappings.
type Registry struct {
	mu      sync.RWMutex
	regions map[uintptr]uintptr
}

// Register records a newly allocated mapping. The allocator must ensure an
// address is not already registered.
func (r *Registry) Register(addr, length uintptr) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.regions == nil {
		r.regions = make(map[uintptr]uintptr)
	}
	r.regions[addr] = length
}

// Call runs f while the mapping remains registered and cannot be released.
// The callback must not recursively release any mapping in this registry.
func (r *Registry) Call(addr uintptr, f func()) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.regions[addr]; !ok {
		return false
	}
	f()
	return true
}

// Release runs unmap under exclusive protection. On an unmap failure the
// mapping remains registered, so callers can retry rather than leak it.
func (r *Registry) Release(addr uintptr, unmap func(uintptr) error) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	length, ok := r.regions[addr]
	if !ok {
		return false, nil
	}
	if err := unmap(length); err != nil {
		return true, err
	}
	delete(r.regions, addr)
	return true, nil
}
