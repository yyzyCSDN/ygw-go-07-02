package metricexport

import (
	"testing"
	"time"
)

func TestFilterSelectsMatchingRegion(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(1, 0)},
		{Name: "requests_total", Value: 2, Labels: map[string]string{"region": "us-west"}, Timestamp: time.Unix(2, 0)},
		{Name: "requests_total", Value: 3, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(3, 0)},
	}}
	filtered := Filter(batch, map[string]string{"region": "us-east"})
	if len(filtered.Metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(filtered.Metrics))
	}
	for _, metric := range filtered.Metrics {
		if metric.Labels["region"] != "us-east" {
			t.Fatalf("non-matching region survived filter: %+v", metric)
		}
	}
}

func TestFilterResultDoesNotMutateSourceBatch(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(1, 0)},
		{Name: "requests_total", Value: 2, Labels: map[string]string{"region": "us-west"}, Timestamp: time.Unix(2, 0)},
	}}
	source := batch.Clone()

	filtered := Filter(batch, map[string]string{"region": "us-east"})
	if len(filtered.Metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(filtered.Metrics))
	}

	// Caller relabels the filtered metrics for secondary routing.
	filtered.Metrics[0].Labels["region"] = "route-zone"
	filtered.Metrics[0].Labels["route"] = "secondary"

	if batch.Metrics[0].Labels["region"] != source.Metrics[0].Labels["region"] {
		t.Fatalf("source batch mutated by filtered relabel: region = %q, want %q",
			batch.Metrics[0].Labels["region"], source.Metrics[0].Labels["region"])
	}
	if _, leaked := batch.Metrics[0].Labels["route"]; leaked {
		t.Fatal("source batch gained the filtered-only 'route' label")
	}
}

func TestFilterResultsAreIndependent(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(1, 0)},
		{Name: "requests_total", Value: 2, Labels: map[string]string{"region": "us-west"}, Timestamp: time.Unix(2, 0)},
	}}

	first := Filter(batch, map[string]string{"region": "us-east"})
	second := Filter(batch, map[string]string{"region": "us-west"})

	if len(first.Metrics) != 1 || len(second.Metrics) != 1 {
		t.Fatalf("expected 1 metric each, got %d and %d", len(first.Metrics), len(second.Metrics))
	}

	// Relabel the first filtered result; the second must not see the change.
	first.Metrics[0].Labels["region"] = "route-zone"
	first.Metrics[0].Labels["route"] = "secondary"

	if second.Metrics[0].Labels["region"] != "us-west" {
		t.Fatalf("second filter result polluted by first: region = %q", second.Metrics[0].Labels["region"])
	}
	if _, leaked := second.Metrics[0].Labels["route"]; leaked {
		t.Fatal("second filter result gained the first's 'route' label")
	}
	if batch.Metrics[0].Labels["region"] != "us-east" || batch.Metrics[1].Labels["region"] != "us-west" {
		t.Fatalf("source batch mutated: regions = %q, %q",
			batch.Metrics[0].Labels["region"], batch.Metrics[1].Labels["region"])
	}
}

func TestFilterEmptyRequiredMatchesAllAndStaysIndependent(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(1, 0)},
	}}
	filtered := Filter(batch, nil)
	if len(filtered.Metrics) != 1 {
		t.Fatalf("expected all metrics to match, got %d", len(filtered.Metrics))
	}
	filtered.Metrics[0].Labels["region"] = "route-zone"
	if batch.Metrics[0].Labels["region"] != "us-east" {
		t.Fatalf("source batch mutated: region = %q", batch.Metrics[0].Labels["region"])
	}
}

func TestFilterNilLabelsDoesNotPanic(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Timestamp: time.Unix(1, 0)},
	}}
	filtered := Filter(batch, map[string]string{"region": "us-east"})
	if len(filtered.Metrics) != 0 {
		t.Fatalf("expected 0 metrics, got %d", len(filtered.Metrics))
	}
}

func TestFilterPreservesBatchID(t *testing.T) {
	batch := Batch{ID: "b42", Metrics: []Metric{
		{Name: "requests_total", Value: 1, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(1, 0)},
	}}
	filtered := Filter(batch, map[string]string{"region": "us-east"})
	if filtered.ID != "b42" {
		t.Fatalf("expected batch id b42, got %q", filtered.ID)
	}
}

func TestFilterMetricValuesAndTimestampsPreserved(t *testing.T) {
	batch := Batch{ID: "b1", Metrics: []Metric{
		{Name: "requests_total", Value: 7.5, Labels: map[string]string{"region": "us-east"}, Timestamp: time.Unix(9, 0)},
	}}
	filtered := Filter(batch, map[string]string{"region": "us-east"})
	if len(filtered.Metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(filtered.Metrics))
	}
	got := filtered.Metrics[0]
	if got.Name != "requests_total" || got.Value != 7.5 || !got.Timestamp.Equal(batch.Metrics[0].Timestamp) {
		t.Fatalf("filtered metric mismatched source: %+v", got)
	}
}
