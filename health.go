package metricexport

type Health struct {
	Total     int
	Succeeded int
	Failed    map[string]string
}

func Summarize(results []SinkResult) Health {
	health := Health{Total: len(results), Failed: make(map[string]string)}
	for _, result := range results {
		if result.Err == nil {
			health.Succeeded++
		} else {
			health.Failed[result.Name] = result.Err.Error()
		}
	}
	return health
}
