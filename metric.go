package metricexport

import "time"

type Kind string

const (
	Counter Kind = "counter"
	Gauge   Kind = "gauge"
)

type Descriptor struct {
	Name        string
	Kind        Kind
	Description string
	LabelNames  []string
}

func (d Descriptor) Clone() Descriptor {
	d.LabelNames = append([]string(nil), d.LabelNames...)
	return d
}

type Metric struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

func (m Metric) Clone() Metric {
	if m.Labels != nil {
		labels := m.Labels
		m.Labels = make(map[string]string, len(labels))
		for key, value := range labels {
			m.Labels[key] = value
		}
	}
	return m
}

type Batch struct {
	ID      string
	Metrics []Metric
}

func (b Batch) Clone() Batch {
	metrics := b.Metrics
	b.Metrics = make([]Metric, len(metrics))
	for index, metric := range metrics {
		b.Metrics[index] = metric.Clone()
	}
	return b
}
