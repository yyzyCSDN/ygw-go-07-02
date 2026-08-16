# Metric Export Fanout

Metric Export Fanout validates metric descriptors and samples, normalizes batches, filters labels, sends each batch to multiple sinks, retries transient failures, records sink health, and renders OpenMetrics text.

Run `go run ./cmd/metric-demo`. Verify with `go test ./...`, `go build ./...`, and `go vet ./...`.
