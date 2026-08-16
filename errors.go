package metricexport

import "errors"

var (
	ErrInvalidDescriptor = errors.New("invalid metric descriptor")
	ErrDescriptorExists  = errors.New("metric descriptor already exists")
	ErrDescriptorMissing = errors.New("metric descriptor not found")
	ErrInvalidMetric     = errors.New("invalid metric sample")
	ErrInvalidBatch      = errors.New("invalid metric batch")
	ErrInvalidSink       = errors.New("invalid metric sink")
)
