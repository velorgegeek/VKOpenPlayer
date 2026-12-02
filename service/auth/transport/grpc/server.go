package grpctransport

import (
	"context"
	"log"

	pb "VKOpenPlayer/gen/auth/v1"
	auth "VKOpenPlayer/service/auth"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service interface {
	Start(ctx context.Context, input auth.StartRequest) (auth.StartResult, error)
	Verify(ctx context.Context, input auth.VerifyRequest) (auth.TokenPair, error)
	Login(ctx context.Context, input auth.LoginRequest) (auth.TokenPair, error)
}

type Server struct {
	pb.UnimplementedAuthServer
	service Service
}

func NewServer(service Service) *Server {
	return &Server{service: service}
}

var _ pb.AuthServer = (*Server)(nil)

func (s *Server) Login(ctx context.Context, request *pb.LoginRequest) (*pb.LoginResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "request is requeired")
	}
	if request.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "Email dont set")
	}
	if request.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "Password dont set")
	}
	tokens, err := s.service.Login(ctx, auth.LoginRequest{
		Login:    request.GetEmail(),
		Password: request.GetPassword(),
	})

	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		log.Printf("Auth.Login failed: %v", err)
		return nil, status.Error(codes.Unavailable, "Auth.Login err")
	}
	return &pb.LoginResponse{Tokens: &pb.TokenPairResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}}, nil

}
func (s *Server) Verify(ctx context.Context, request *pb.VerifyRequest) (*pb.VerifyResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	tokens, err := s.service.Verify(ctx, auth.VerifyRequest{
		RegistrationId: request.GetRegistrationId(), Code: request.GetCode()})
	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		log.Printf("Auth.Verify failed: %v", err)
		return nil, status.Error(codes.Unavailable, "notification delivery could not be confirmed")
	}
	return &pb.VerifyResponse{Tokens: &pb.TokenPairResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}}, nil
}
func (s *Server) Start(ctx context.Context, request *pb.StartRequest) (*pb.StartResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	result, err := s.service.Start(ctx, auth.StartRequest{
		Login: request.GetEmail(), Password: request.GetPassword(),
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		log.Printf("Auth.Verify failed: %v", err)
		return nil, status.Error(codes.Unavailable, "notification delivery could not be confirmed")
	}
	return &pb.StartResponse{RegistrationId: result.RegistrationID}, nil
}
