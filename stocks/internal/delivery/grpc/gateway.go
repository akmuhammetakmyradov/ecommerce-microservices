package grpcserver

import (
	"context"
	"log"
	"net/http"

	stocksapi "stocks/pkg/api/stocks"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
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

func NewGateway(ctx context.Context, grpcPort, gatewayPort string) (Gateway, error) {
	mux := runtime.NewServeMux(
		runtime.WithErrorHandler(errorHandler),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	err := stocksapi.RegisterStockServiceHandlerFromEndpoint(ctx, mux, "localhost:"+grpcPort, opts)
	if err != nil {
		return nil, err
	}

	return &Server{
		server: &http.Server{
			Addr:    ":" + gatewayPort,
			Handler: mux,
		},
	}, nil
}

func errorHandler(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	s, ok := status.FromError(err)
	if !ok {
		s = status.New(codes.Unknown, err.Error())
	}

	log.Printf("gRPC-Gateway error: %v | Method: %s | Path: %s | Code: %s",
		s.Message(),
		r.Method,
		r.URL.Path,
		s.Code().String())

	w.Header().Set("Content-Type", marshaler.ContentType("application/json"))
	w.WriteHeader(runtime.HTTPStatusFromCode(s.Code()))

	response := map[string]interface{}{
		"error":  s.Message(),
		"code":   s.Code().String(),
		"method": r.Method,
		"path":   r.URL.Path,
	}

	if details := s.Details(); len(details) > 0 {
		response["details"] = details
	}

	if err := marshaler.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode error response: %v", err)
	}
}

func (g *Server) Run() error {
	log.Printf("Starting gRPC-Gateway on %s", g.server.Addr)
	return g.server.ListenAndServe()
}

func (g *Server) Shutdown(ctx context.Context) error {
	return g.server.Shutdown(ctx)
}
