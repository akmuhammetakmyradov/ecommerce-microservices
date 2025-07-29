package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics interface {
	ObserveLatency(path, method, status string, duration float64)
	IncError(path, method, status string)
}

var _ Metrics = &StockMetrics{}

type StockMetrics struct {
	ResponseLatency *prometheus.HistogramVec
	ErrorsTotal     *prometheus.CounterVec
}

func RegisterMetrics() *StockMetrics {
	responseLatency := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_time_seconds",
			Help:    "HTTP response latencies in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path", "method", "status"},
	)

	errorCounter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_failed_requests_total",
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

func (m *StockMetrics) ObserveLatency(path, method, status string, duration float64) {
	m.ResponseLatency.With(prometheus.Labels{
		"path":   path,
		"method": method,
		"status": status,
	}).Observe(duration)
}

func (m *StockMetrics) IncError(path, method, status string) {
	m.ErrorsTotal.With(prometheus.Labels{
		"path":   path,
		"method": method,
		"status": status,
	}).Inc()
}
