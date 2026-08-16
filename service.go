package metricexport

import (
	"context"
	"fmt"
)

type Service struct {
	registry *Registry
	exporter *Exporter
}

func NewService() *Service { return &Service{registry: NewRegistry(), exporter: NewExporter()} }

func (s *Service) Register(descriptor Descriptor) error { return s.registry.Register(descriptor) }

func (s *Service) AddSink(name string, sink Sink) error { return s.exporter.Add(name, sink) }

func (s *Service) Collect(ctx context.Context, batch Batch) (Health, error) {
	normalized, err := Normalize(batch)
	if err != nil {
		return Health{}, err
	}
	for index, metric := range normalized.Metrics {
		descriptor, err := s.registry.Get(metric.Name)
		if err != nil {
			return Health{}, fmt.Errorf("metric %d: %w", index, err)
		}
		if err := ValidateMetric(descriptor, metric); err != nil {
			return Health{}, fmt.Errorf("metric %d: %w", index, err)
		}
	}
	return Summarize(s.exporter.Export(ctx, normalized)), nil
}

func (s *Service) SinkNames() []string { return s.exporter.Names() }
