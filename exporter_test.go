package metricexport

import (
	"context"
	"sync"
	"testing"
	"time"
)

// callbackSink records every batch it receives and then runs an optional
// callback from inside Export. The callback runs while the fan-out is still
// in flight, which lets a test reproduce a sink that mutates the exporter
// (for example by removing itself once its batch is done).
type callbackSink struct {
	mu       sync.Mutex
	batches  []Batch
	callback func() error
}

func (s *callbackSink) Export(ctx context.Context, batch Batch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.batches = append(s.batches, batch.Clone())
	s.mu.Unlock()
	if s.callback != nil {
		return s.callback()
	}
	return nil
}

func (s *callbackSink) Batches() []Batch {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Batch, len(s.batches))
	for index, batch := range s.batches {
		out[index] = batch.Clone()
	}
	return out
}

// TestExporterSinkRemovingItselfDoesNotBlockFanOut guards against the
// regression where a temporary sink that removes itself from the export list
// during its own Export callback deadlocks the whole fan-out: Export held the
// read lock across workers.Wait, so the write lock taken by Remove could never
// be acquired and the call never returned.
func TestExporterSinkRemovingItselfDoesNotBlockFanOut(t *testing.T) {
	exporter := NewExporter()
	other := &MemorySink{}
	if err := exporter.Add("other", other); err != nil {
		t.Fatal(err)
	}
	temp := &callbackSink{
		callback: func() error {
			exporter.Remove("temp")
			return nil
		},
	}
	if err := exporter.Add("temp", temp); err != nil {
		t.Fatal(err)
	}
	batch := Batch{ID: "b1", Metrics: []Metric{{Name: "m", Value: 1}}}

	done := make(chan []SinkResult, 1)
	go func() { done <- exporter.Export(context.Background(), batch) }()
	select {
	case results := <-done:
		if len(results) != 2 {
			t.Fatalf("expected 2 sink results, got %d: %+v", len(results), results)
		}
		for _, result := range results {
			if result.Err != nil {
				t.Fatalf("sink %s returned error: %v", result.Name, result.Err)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Export did not return: self-removing sink deadlocked the fan-out")
	}

	// The current batch must reach every sink that was registered for it,
	// even the one that removed itself mid-export.
	if got := len(temp.Batches()); got != 1 {
		t.Fatalf("self-removing sink received %d batches, want 1", got)
	}
	if got := len(other.Batches()); got != 1 {
		t.Fatalf("other sink received %d batches, want 1", got)
	}

	// The removal takes effect for the subsequent export list: only "other"
	// remains registered.
	if names := exporter.Names(); len(names) != 1 || names[0] != "other" {
		t.Fatalf("expected only [other] to remain, got %v", names)
	}

	// A second export must fan out only to the remaining sink.
	results := exporter.Export(context.Background(), batch)
	if len(results) != 1 || results[0].Name != "other" {
		t.Fatalf("expected only [other] result on second export, got %+v", results)
	}
	if got := len(temp.Batches()); got != 1 {
		t.Fatalf("self-removing sink received an extra batch: %d", got)
	}
	if got := len(other.Batches()); got != 2 {
		t.Fatalf("other sink received %d batches, want 2", got)
	}
}

// TestExporterSinkAddingDuringExportDoesNotJoinCurrentBatch confirms that a
// sink added from inside another sink's Export callback is safe (no deadlock)
// and only joins subsequent batches, never the one already in flight.
func TestExporterSinkAddingDuringExportDoesNotJoinCurrentBatch(t *testing.T) {
	exporter := NewExporter()
	late := &MemorySink{}
	starter := &callbackSink{
		callback: func() error {
			return exporter.Add("late", late)
		},
	}
	if err := exporter.Add("starter", starter); err != nil {
		t.Fatal(err)
	}
	batch := Batch{ID: "b1", Metrics: []Metric{{Name: "m", Value: 1}}}

	done := make(chan []SinkResult, 1)
	go func() { done <- exporter.Export(context.Background(), batch) }()
	select {
	case results := <-done:
		if len(results) != 1 || results[0].Name != "starter" {
			t.Fatalf("expected only [starter] in current batch, got %+v", results)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Export did not return: adding during fan-out deadlocked it")
	}

	if got := len(late.Batches()); got != 0 {
		t.Fatalf("late sink joined the current batch: %d", got)
	}

	// The newly added sink participates in the next export.
	results := exporter.Export(context.Background(), batch)
	if len(results) != 2 {
		t.Fatalf("expected 2 results on second export, got %+v", results)
	}
	if got := len(late.Batches()); got != 1 {
		t.Fatalf("late sink should receive the next batch: %d", got)
	}
}

// TestExporterEmptySinkSetReturnsEmpty guards the buffered-channel edge case
// where len(sinks) is zero (a zero-capacity channel must not block on close).
func TestExporterEmptySinkSetReturnsEmpty(t *testing.T) {
	exporter := NewExporter()
	done := make(chan []SinkResult, 1)
	go func() { done <- exporter.Export(context.Background(), Batch{ID: "b1", Metrics: []Metric{{Name: "m", Value: 1}}}) }()
	select {
	case results := <-done:
		if len(results) != 0 {
			t.Fatalf("expected 0 results, got %d", len(results))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Export with no sinks did not return")
	}
}

// TestExporterRemovalConcurrentWithExport exercises several overlapping
// exports and a concurrent Remove so the race detector can confirm the
// snapshot-then-release-lock discipline is data-race free.
func TestExporterRemovalConcurrentWithExport(t *testing.T) {
	exporter := NewExporter()
	stable := &MemorySink{}
	if err := exporter.Add("stable", stable); err != nil {
		t.Fatal(err)
	}
	volatile := &callbackSink{
		callback: func() error {
			exporter.Remove("volatile")
			return nil
		},
	}
	if err := exporter.Add("volatile", volatile); err != nil {
		t.Fatal(err)
	}
	batch := Batch{ID: "b1", Metrics: []Metric{{Name: "m", Value: 1}}}

	const rounds = 20
	for round := 0; round < rounds; round++ {
		// Re-register the volatile sink so later rounds can remove it again.
		exporter.Add("volatile", volatile)

		var wg sync.WaitGroup
		for index := 0; index < 4; index++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				exporter.Export(context.Background(), batch)
			}()
		}
		// Concurrently mutate the export list while exports are running.
		wg.Add(1)
		go func() {
			defer wg.Done()
			exporter.Remove("volatile")
			exporter.Add("volatile", volatile)
		}()
		wg.Wait()
	}
}
