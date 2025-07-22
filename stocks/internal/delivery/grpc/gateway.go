package grpcserver

import (
	"context"
	"log"
	"net/http"

	stocksapi "stocks/pkg/api/stocks"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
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
	w.Header().Set("Content-Type", marshaler.ContentType("application/json"))
	s, _ := status.FromError(err)
	w.WriteHeader(runtime.HTTPStatusFromCode(s.Code()))
	_ = marshaler.NewEncoder(w).Encode(map[string]interface{}{
		"error": s.Message(),
		"code":  s.Code(),
	})
}

func (g *Server) Run() error {
	log.Printf("Starting gRPC-Gateway on %s", g.server.Addr)
	return g.server.ListenAndServe()
}

func (g *Server) Shutdown(ctx context.Context) error {
	return g.server.Shutdown(ctx)
}
