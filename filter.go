package metricexport

func Filter(batch Batch, required map[string]string) Batch {
	out := Batch{ID: batch.ID, Metrics: make([]Metric, 0)}
	for _, metric := range batch.Metrics {
		matches := true
		for key, value := range required {
			if metric.Labels[key] != value {
				matches = false
				break
			}
		}
		if matches {
			out.Metrics = append(out.Metrics, metric.Clone())
		}
	}
	return out
}
