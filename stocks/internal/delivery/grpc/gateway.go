package grpcserver

import (
	"context"
	"net/http"
	"stocks/pkg/log"

	stocksapi "stocks/pkg/api/stocks"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Server struct {
	server *http.Server
}

type Gateway interface {
	Run() error
	Shutdown(ctx context.Context) error
}

func NewGateway(ctx context.Context, grpcPort, gatewayPort string, logger log.Logger) (Gateway, error) {
	mux := runtime.NewServeMux(
		runtime.WithErrorHandler(errorHandler(logger)),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	err := stocksapi.RegisterStockServiceHandlerFromEndpoint(ctx, mux, "localhost:"+grpcPort, opts)
	if err != nil {
		return nil, err
	}

	handler := otelhttp.NewHandler(mux, "stocks-grpc-gateway")

	return &Server{
		server: &http.Server{
			Addr:    ":" + gatewayPort,
			Handler: handler,
		},
	}, nil
}

func errorHandler(logger log.Logger) runtime.ErrorHandlerFunc {
	return func(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
		s, ok := status.FromError(err)
		if !ok {
			s = status.New(codes.Unknown, err.Error())
		}

		var traceID string
		if span := trace.SpanFromContext(ctx); span != nil && span.SpanContext().IsValid() {
			traceID = span.SpanContext().TraceID().String()
		}

		httpStatus := runtime.HTTPStatusFromCode(s.Code())

		logger.Error("gRPC-Gateway error",
			log.String("method", r.Method),
			log.String("path", r.URL.Path),
			log.Int("status", httpStatus),
			log.String("trace_id", traceID),
			log.String("error", s.Message()),
		)

		w.Header().Set("Content-Type", marshaler.ContentType("application/json"))
		w.WriteHeader(runtime.HTTPStatusFromCode(s.Code()))

		response := map[string]interface{}{
			"error": s.Message(),
			"code":  s.Code(),
		}

		if details := s.Details(); len(details) > 0 {
			response["details"] = details
		}

		if err := marshaler.NewEncoder(w).Encode(response); err != nil {
			logger.Errorf("Failed to encode error response: %v", err)
		}
	}
}

func (g *Server) Run() error {
	return g.server.ListenAndServe()
}

func (g *Server) Shutdown(ctx context.Context) error {
	return g.server.Shutdown(ctx)
}
