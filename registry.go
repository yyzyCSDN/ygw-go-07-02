package metricexport

import (
	"sort"
	"sync"
)

type Registry struct {
	mu          sync.RWMutex
	descriptors map[string]Descriptor
}

func NewRegistry() *Registry { return &Registry{descriptors: make(map[string]Descriptor)} }

func (r *Registry) Register(descriptor Descriptor) error {
	if err := ValidateDescriptor(descriptor); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.descriptors[descriptor.Name]; exists {
		return ErrDescriptorExists
	}
	r.descriptors[descriptor.Name] = descriptor.Clone()
	return nil
}

func (r *Registry) Get(name string) (Descriptor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	descriptor, exists := r.descriptors[name]
	if !exists {
		return Descriptor{}, ErrDescriptorMissing
	}
	return descriptor.Clone(), nil
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.descriptors))
	for name := range r.descriptors {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
