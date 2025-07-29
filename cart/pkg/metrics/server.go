package metrics

import (
	"context"
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	metricsServer *http.Server
}

type MetricsServer interface {
	Run() error
	Shutdown(ctx context.Context) error
}

func NewServer(m Metrics, metricsPort int64) MetricsServer {
	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return &Server{
		metricsServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", metricsPort),
			Handler: mux,
		},
	}
}

func (s *Server) Run() error {
	if err := s.metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("metrics server error: %w", err)
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.metricsServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("metrics server shutdown error: %w", err)
	}

	return nil
}
