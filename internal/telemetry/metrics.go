package telemetry

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	Accepted   prometheus.Counter
	Rejected   prometheus.Counter
	Processed  prometheus.Counter
	Duplicates prometheus.Counter
	Failed     prometheus.Counter
	Latency    prometheus.Histogram
}

func NewMetrics(namespace string) *Metrics {
	m := &Metrics{
		Accepted:   prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespace, Name: "events_accepted_total"}),
		Rejected:   prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespace, Name: "events_rejected_total"}),
		Processed:  prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespace, Name: "events_processed_total"}),
		Duplicates: prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespace, Name: "events_duplicates_total"}),
		Failed:     prometheus.NewCounter(prometheus.CounterOpts{Namespace: namespace, Name: "events_failed_total"}),
		Latency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "event_processing_duration_seconds",
			Buckets:   prometheus.DefBuckets,
		}),
	}
	prometheus.MustRegister(m.Accepted, m.Rejected, m.Processed, m.Duplicates, m.Failed, m.Latency)
	return m
}
