package metricexport

import (
	"context"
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
