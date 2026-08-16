package metricexport

import (
	"context"
	"testing"
	"time"
)

type selfRemovingSink struct {
	exporter *Exporter
}

func (s *selfRemovingSink) Export(context.Context, Batch) error {
	s.exporter.Remove("self")
	return nil
}

func TestExportAllowsSinkToRemoveItself(t *testing.T) {
	exporter := NewExporter()
	other := &MemorySink{}
	if err := exporter.Add("self", &selfRemovingSink{exporter: exporter}); err != nil {
		t.Fatal(err)
	}
	if err := exporter.Add("other", other); err != nil {
		t.Fatal(err)
	}

	done := make(chan []SinkResult, 1)
	go func() {
		done <- exporter.Export(context.Background(), Batch{ID: "batch"})
	}()

	select {
	case results := <-done:
		if len(results) != 2 {
			t.Fatalf("unexpected results: %v", results)
		}
	case <-time.After(time.Second):
		t.Fatal("fan-out blocked when a sink removed itself")
	}

	if names := exporter.Names(); len(names) != 1 || names[0] != "other" {
		t.Fatalf("unexpected remaining sinks: %v", names)
	}
	if batches := other.Batches(); len(batches) != 1 || batches[0].ID != "batch" {
		t.Fatalf("other sink did not receive the current batch: %v", batches)
	}
}
