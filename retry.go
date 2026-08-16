package metricexport

import (
	"context"
	"time"
)

func ExportWithRetry(ctx context.Context, sink Sink, batch Batch, attempts int, delay time.Duration) error {
	if attempts < 1 || nilSink(sink) {
		return ErrInvalidSink
	}
	var last error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := sink.Export(ctx, batch.Clone()); err == nil {
			return nil
		} else {
			last = err
		}
		if attempt+1 < attempts {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return last
}
