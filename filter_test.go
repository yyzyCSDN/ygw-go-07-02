package metricexport

import (
	"testing"
	"time"
)

func TestFilterReturnsIndependentLabels(t *testing.T) {
	input := Batch{ID: "filter", Metrics: []Metric{{Name: "jobs", Value: 1, Labels: map[string]string{"region": "cn"}, Timestamp: time.Unix(1, 0)}}}
	filtered := Filter(input, map[string]string{"region": "cn"})
	filtered.Metrics[0].Labels["region"] = "us"
	if input.Metrics[0].Labels["region"] != "cn" {
		t.Fatalf("filtered result changed input labels: %+v", input.Metrics[0].Labels)
	}
	again := Filter(input, map[string]string{"region": "cn"})
	if again.Metrics[0].Labels["region"] != "cn" {
		t.Fatalf("filtered results shared labels: %+v", again.Metrics[0].Labels)
	}
}
