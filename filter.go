package metricexport

func Filter(batch Batch, required map[string]string) Batch {
	out := Batch{ID: batch.ID, Metrics: make([]Metric, 0, len(batch.Metrics))}
	for _, metric := range batch.Metrics {
		matches := true
		for key, value := range required {
			if metric.Labels[key] != value {
				matches = false
				break
			}
		}
		if matches {
			// Clone so callers can relabel the filtered metrics (e.g. for
			// secondary routing) without mutating the source batch or other
			// Filter results that share the same metric. Labels is a map, so a
			// plain value copy would alias the original's backing map.
			out.Metrics = append(out.Metrics, metric.Clone())
		}
	}
	return out
}
