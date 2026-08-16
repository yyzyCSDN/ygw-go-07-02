package metricexport

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestServiceValidatesAndFansOutIndependentBatches(t *testing.T) {
	service := NewService()
	if err := service.Register(Descriptor{Name: "requests_total", Kind: Counter, LabelNames: []string{"method"}}); err != nil {
		t.Fatal(err)
	}
	first := &MemorySink{}
	second := &MemorySink{}
	if err := service.AddSink("first", first); err != nil {
		t.Fatal(err)
	}
	if err := service.AddSink("second", second); err != nil {
		t.Fatal(err)
	}
	batch := Batch{ID: "batch-1", Metrics: []Metric{{Name: "requests_total", Value: 3, Labels: map[string]string{"method": "GET"}, Timestamp: time.Unix(1, 0)}}}
	health, err := service.Collect(context.Background(), batch)
	if err != nil {
		t.Fatal(err)
	}
	if health.Succeeded != 2 {
		t.Fatalf("unexpected health: %+v", health)
	}
	copy := first.Batches()
	copy[0].Metrics[0].Labels["method"] = "POST"
	if second.Batches()[0].Metrics[0].Labels["method"] != "GET" {
		t.Fatal("sink batches shared labels")
	}
}

func TestNormalizeRejectsDuplicateSeries(t *testing.T) {
	metric := Metric{Name: "temperature", Value: 1, Labels: map[string]string{"room": "a"}, Timestamp: time.Unix(1, 0)}
	if _, err := Normalize(Batch{ID: "duplicate", Metrics: []Metric{metric, metric}}); err == nil {
		t.Fatal("expected duplicate series error")
	}
}

// TestCollectPreservesMissingDescriptorReason verifies that when a metric
// lacks a registered descriptor, Collect reports the offending index while
// keeping the underlying cause classifiable via errors.Is. Previously the
// registry error was formatted with %v, breaking the error chain so callers
// could only treat it as a generic collection failure.
func TestCollectPreservesMissingDescriptorReason(t *testing.T) {
	service := NewService()
	// Only the first metric (by seriesKey) has a registered descriptor.
	if err := service.Register(Descriptor{Name: "aaa", Kind: Counter}); err != nil {
		t.Fatal(err)
	}
	batch := Batch{
		ID: "missing-desc",
		Metrics: []Metric{
			{Name: "aaa", Value: 1, Timestamp: time.Unix(1, 0)},
			{Name: "zzz", Value: 1, Timestamp: time.Unix(1, 0)},
		},
	}
	_, err := service.Collect(context.Background(), batch)
	if err == nil {
		t.Fatal("expected error for metric without descriptor")
	}
	if !errors.Is(err, ErrDescriptorMissing) {
		t.Fatalf("expected error to wrap ErrDescriptorMissing, got %v", err)
	}
	if !strings.Contains(err.Error(), "metric 1") {
		t.Fatalf("expected error to report metric position, got %q", err.Error())
	}
}
