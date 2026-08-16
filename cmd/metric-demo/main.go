package main

import (
	"context"
	"fmt"
	"time"

	"example.com/ygw-go-07-02"
)

func main() {
	service := metricexport.NewService()
	_ = service.Register(metricexport.Descriptor{Name: "jobs_total", Kind: metricexport.Counter, LabelNames: []string{"state"}})
	sink := &metricexport.MemorySink{}
	_ = service.AddSink("memory", sink)
	health, err := service.Collect(context.Background(), metricexport.Batch{ID: "demo", Metrics: []metricexport.Metric{{Name: "jobs_total", Value: 5, Labels: map[string]string{"state": "done"}, Timestamp: time.Now()}}})
	if err != nil {
		panic(err)
	}
	fmt.Printf("exported batch to %d sink\n", health.Succeeded)
}
