package metricexport

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCollectPreservesMissingDescriptorCause(t *testing.T) {
	service := NewService()
	batch := Batch{
		ID: "missing",
		Metrics: []Metric{{
			Name:      "unknown_metric",
			Value:     1,
			Timestamp: time.Unix(1, 0),
		}},
	}

	_, err := service.Collect(context.Background(), batch)
	if err == nil {
		t.Fatal("Collect() error = nil, want missing descriptor error")
	}
	if !errors.Is(err, ErrDescriptorMissing) {
		t.Fatalf("Collect() error = %v, want ErrDescriptorMissing in error chain", err)
	}
	if !strings.Contains(err.Error(), "metric 0") {
		t.Fatalf("Collect() error = %q, want metric position", err)
	}
}
