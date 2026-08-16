package metricexport

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

var metricNamePattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:]*$`)

func ValidateDescriptor(descriptor Descriptor) error {
	if !metricNamePattern.MatchString(descriptor.Name) || (descriptor.Kind != Counter && descriptor.Kind != Gauge) {
		return ErrInvalidDescriptor
	}
	seen := make(map[string]struct{}, len(descriptor.LabelNames))
	for _, label := range descriptor.LabelNames {
		if !metricNamePattern.MatchString(label) {
			return ErrInvalidDescriptor
		}
		if _, exists := seen[label]; exists {
			return fmt.Errorf("%w: duplicate label %q", ErrInvalidDescriptor, label)
		}
		seen[label] = struct{}{}
	}
	return nil
}

func ValidateMetric(descriptor Descriptor, metric Metric) error {
	if metric.Name != descriptor.Name || math.IsNaN(metric.Value) || math.IsInf(metric.Value, 0) || metric.Timestamp.IsZero() {
		return ErrInvalidMetric
	}
	if descriptor.Kind == Counter && metric.Value < 0 {
		return ErrInvalidMetric
	}
	expected := append([]string(nil), descriptor.LabelNames...)
	actual := make([]string, 0, len(metric.Labels))
	for label := range metric.Labels {
		actual = append(actual, label)
	}
	sort.Strings(expected)
	sort.Strings(actual)
	if strings.Join(expected, "\x00") != strings.Join(actual, "\x00") {
		return ErrInvalidMetric
	}
	return nil
}
