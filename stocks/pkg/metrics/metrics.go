package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics interface {
	ObserveLatency(path string, duration float64)
	IncError(path string)
}

var _ Metrics = &StockMetrics{}

type StockMetrics struct {
	ResponseLatency *prometheus.HistogramVec
	ErrorsTotal     *prometheus.CounterVec
}

func RegisterMetrics() *StockMetrics {
	responseLatency := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "response_time_seconds",
			Help:    "HTTP response latencies",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path", "method"},
	)

	errorCounter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "failed_requests_total",
			Help: "Total failed HTTP requests",
		},
		[]string{"path", "method", "status"},
	)

	prometheus.MustRegister(responseLatency, errorCounter)

	return &StockMetrics{
		ResponseLatency: responseLatency,
		ErrorsTotal:     errorCounter,
	}
}

func (a *StockMetrics) ObserveLatency(path string, duration float64) {
	a.ResponseLatency.With(prometheus.Labels{"path": path}).Observe(duration)
}

func (a *StockMetrics) IncError(path string) {
	a.ErrorsTotal.With(prometheus.Labels{"path": path}).Inc()
}
