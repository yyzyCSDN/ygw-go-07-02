package metricexport

import (
	"context"
	"sync"
)

type Sink interface {
	Export(context.Context, Batch) error
}

type MemorySink struct {
	mu      sync.Mutex
	batches []Batch
	fail    error
}

func (s *MemorySink) Export(ctx context.Context, batch Batch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	s.batches = append(s.batches, batch.Clone())
	return nil
}

func (s *MemorySink) SetFailure(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

func (s *MemorySink) Batches() []Batch {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Batch, len(s.batches))
	for index, batch := range s.batches {
		out[index] = batch.Clone()
	}
	return out
}
