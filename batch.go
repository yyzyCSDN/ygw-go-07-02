package metricexport

import (
	"fmt"
	"sort"
)

func Normalize(batch Batch) (Batch, error) {
	if batch.ID == "" || len(batch.Metrics) == 0 {
		return Batch{}, ErrInvalidBatch
	}
	out := Batch{ID: batch.ID, Metrics: make([]Metric, 0, len(batch.Metrics))}
	seen := make(map[string]struct{}, len(batch.Metrics))
	for _, metric := range batch.Metrics {
		key := seriesKey(metric)
		if _, exists := seen[key]; exists {
			return Batch{}, fmt.Errorf("%w: duplicate series %s", ErrInvalidBatch, metric.Name)
		}
		seen[key] = struct{}{}
		out.Metrics = append(out.Metrics, metric.Clone())
	}
	sort.Slice(out.Metrics, func(i, j int) bool { return seriesKey(out.Metrics[i]) < seriesKey(out.Metrics[j]) })
	return out, nil
}

func seriesKey(metric Metric) string {
	keys := make([]string, 0, len(metric.Labels))
	for key := range metric.Labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := metric.Name
	for _, key := range keys {
		result += "\x00" + key + "=" + metric.Labels[key]
	}
	return result
}
