package metricexport

import (
	"strings"
	"testing"
	"time"
)

func TestOpenMetricsLabelsAreStableAndEscaped(t *testing.T) {
	batch := Batch{ID: "text", Metrics: []Metric{{Name: "queue_depth", Value: 4, Labels: map[string]string{"zone": `a"b`, "queue": "main"}, Timestamp: time.UnixMilli(1234)}}}
	text := EncodeOpenMetrics(batch)
	if !strings.Contains(text, `queue="main",zone="a\"b"`) || !strings.HasSuffix(text, " 1234\n") {
		t.Fatalf("unexpected text: %q", text)
	}
}

func TestOpenMetricsEscapesBackslashAndNewline(t *testing.T) {
	batch := Batch{ID: "escape", Metrics: []Metric{{Name: "build_info", Value: 1, Labels: map[string]string{"path": "a\\b\nc"}, Timestamp: time.Unix(1, 0)}}}
	text := EncodeOpenMetrics(batch)
	if !strings.Contains(text, `path="a\\b\nc"`) {
		t.Fatalf("label value was not escaped: %q", text)
	}
}

func TestRegistryReturnsIndependentLabelNames(t *testing.T) {
	registry := NewRegistry()
	descriptor := Descriptor{Name: "jobs_total", Kind: Counter, LabelNames: []string{"state"}}
	if err := registry.Register(descriptor); err != nil {
		t.Fatal(err)
	}
	loaded, err := registry.Get(descriptor.Name)
	if err != nil {
		t.Fatal(err)
	}
	loaded.LabelNames[0] = "changed"
	again, _ := registry.Get(descriptor.Name)
	if again.LabelNames[0] != "state" {
		t.Fatal("registered descriptor was mutated through caller")
	}
}
