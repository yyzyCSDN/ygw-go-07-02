package metricexport

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"sync"
)

type SinkResult struct {
	Name string
	Err  error
}

type Exporter struct {
	mu    sync.RWMutex
	sinks map[string]Sink
}

func NewExporter() *Exporter { return &Exporter{sinks: make(map[string]Sink)} }

func (e *Exporter) Add(name string, sink Sink) error {
	if name == "" || nilSink(sink) {
		return ErrInvalidSink
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sinks[name] = sink
	return nil
}

func (e *Exporter) Remove(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, exists := e.sinks[name]; !exists {
		return false
	}
	delete(e.sinks, name)
	return true
}

func (e *Exporter) Names() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	names := make([]string, 0, len(e.sinks))
	for name := range e.sinks {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (e *Exporter) Export(ctx context.Context, batch Batch) []SinkResult {
	// Snapshot the sink set under the read lock, then drop the lock before
	// fanning out. A sink is allowed to adjust the export list (for example by
	// removing itself once its batch is done) from inside its own Export
	// callback; holding the read lock across the fan-out would deadlock that
	// write lock and block the whole fan-out forever.
	e.mu.RLock()
	sinks := make(map[string]Sink, len(e.sinks))
	for name, sink := range e.sinks {
		sinks[name] = sink
	}
	e.mu.RUnlock()

	results := make(chan SinkResult, len(sinks))
	var workers sync.WaitGroup
	for name, sink := range sinks {
		workers.Add(1)
		go func(name string, sink Sink) {
			defer workers.Done()
			err := sink.Export(ctx, batch.Clone())
			if err != nil {
				err = fmt.Errorf("sink %s: %w", name, err)
			}
			results <- SinkResult{Name: name, Err: err}
		}(name, sink)
	}
	workers.Wait()
	close(results)
	out := make([]SinkResult, 0, len(sinks))
	for result := range results {
		out = append(out, result)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func nilSink(sink Sink) bool {
	if sink == nil {
		return true
	}
	value := reflect.ValueOf(sink)
	return value.Kind() == reflect.Pointer && value.IsNil()
}
