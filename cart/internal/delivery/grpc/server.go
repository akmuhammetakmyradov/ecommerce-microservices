package grpcserver

import (
	"context"
	"errors"
	"log"
	"time"

	"cart/internal/constants"
	"cart/internal/service"
	cartapi "cart/pkg/api/cart"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type grpcServer struct {
	cartapi.UnimplementedCartServiceServer
	service service.CartService
}

func NewGRPCServer(svc service.CartService) *grpc.Server {
	grpcServer := &grpcServer{
		service: svc,
	}

	srv := grpc.NewServer(
		grpc.UnaryInterceptor(metricsInterceptor),
	)
	reflection.Register(srv)

	cartapi.RegisterCartServiceServer(srv, grpcServer)
	return srv
}

func metricsInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)

	statusCode := codes.OK
	if err != nil {
		if s, ok := status.FromError(err); ok {
			statusCode = s.Code()
		} else {
			statusCode = codes.Unknown
		}
	}

	log.Printf("gRPC call - Method: %s, Duration: %v, Status: %v",
		info.FullMethod,
		duration,
		statusCode.String(),
	)

	return resp, err
}

func (s *grpcServer) AddItemToCart(ctx context.Context, req *cartapi.AddItemToCartRequest) (*cartapi.AddItemToCartResponse, error) {
	if err := ValidateAddItemToCart(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.service.AddItemToCart(ctx, ToAddItemCartModel(req))
	if err != nil {
		if errors.Is(err, constants.ErrInsufficientStocks) || errors.Is(err, constants.ErrInvalidSKU) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		return nil, status.Error(codes.Internal, constants.InternalServerErrMessage)
	}

	return &cartapi.AddItemToCartResponse{Message: "item succesfully added"}, nil
}

func (s *grpcServer) DeleteItemFromCart(ctx context.Context, req *cartapi.DeleteItemFromCartRequest) (*cartapi.DeleteItemFromCartResponse, error) {
	if err := ValidateDeleteItemFromCart(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.service.DeleteItemFromCart(ctx, ToDeleteCartItemModel(req))
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		return nil, status.Error(codes.Internal, constants.InternalServerErrMessage)
	}

	return &cartapi.DeleteItemFromCartResponse{Message: "Stock deleted successfully"}, nil
}

func (s *grpcServer) CartList(ctx context.Context, req *cartapi.CartListRequest) (*cartapi.CartListResponse, error) {
	if err := ValidateCartList(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result, err := s.service.ListCartItems(ctx, req.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, constants.InternalServerErrMessage)
	}

	return ToCartListResponse(result), nil
}

func (s *grpcServer) ClearCart(ctx context.Context, req *cartapi.ClearCartRequest) (*cartapi.ClearCartResponse, error) {
	if err := ValidateClearCart(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.service.ClearCart(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		return nil, status.Error(codes.Internal, constants.InternalServerErrMessage)
	}

	return &cartapi.ClearCartResponse{Message: "cart succesfully cleared"}, nil
}
