//Принимает запрос из protobuf request
//Вытаскивает данные. Отправляет в core. И формирует ответ.

package grpcadapter

import (
	"context"
	userv1 "contracts/generated/user/v1"
	"errors"
	"user-service/internal/core/corerrors"
	"user-service/internal/core/ports/inbound"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

var _ userv1.UserServiceServer = (*Server)(nil)

type Server struct {
	userv1.UnimplementedUserServiceServer
	register       inbound.Register
	login          inbound.Login
	refresh        inbound.Refresh
	logout         inbound.Logout
	profile        inbound.ProfileGetter
	passwordChange inbound.PasswordChanger
	logger         *zap.Logger
}

func NewServer(
	register inbound.Register,
	login inbound.Login,
	refresh inbound.Refresh,
	logout inbound.Logout,
	profile inbound.ProfileGetter,
	passwordChange inbound.PasswordChanger,
	logger *zap.Logger,
) *Server {
	return &Server{
		register:       register,
		login:          login,
		refresh:        refresh,
		logout:         logout,
		profile:        profile,
		passwordChange: passwordChange,
		logger:         logger,
	}
}

func (s *Server) Register(ctx context.Context, req *userv1.RegisterRequest) (*userv1.RegisterResponse, error) {
	input := toRegisterInput(req)

	output, err := s.register.Register(ctx, input)
	if err != nil {
		if errors.Is(err, corerrors.ErrUserAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		s.logger.Error("register failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return toRegisterResponse(output), nil
}

func (s *Server) Login(ctx context.Context, req *userv1.LoginRequest) (*userv1.LoginResponse, error) {
	input := toLoginInput(req)

	output, err := s.login.Login(ctx, input)
	if err != nil {
		if errors.Is(err, corerrors.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		s.logger.Error("login failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return toLoginResponse(output), nil
}

func (s *Server) Refresh(ctx context.Context, req *userv1.RefreshRequest) (*userv1.RefreshResponse, error) {
	input := toRefreshInput(req)

	output, err := s.refresh.Refresh(ctx, input)
	if err != nil {
		if errors.Is(err, corerrors.ErrSessionNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		}
		s.logger.Error("refresh failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return toRefreshResponse(output), nil
}

func (s *Server) Logout(ctx context.Context, req *userv1.LogoutRequest) (*emptypb.Empty, error) {
	//input := dto.LogoutInput{
	//	RefreshToken: req.RefreshToken,
	//}

	input := toLogoutInput(req)

	err := s.logout.Logout(ctx, input)
	if err != nil {
		s.logger.Error("logout failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetProfile(ctx context.Context, _ *userv1.GetProfileRequest) (*userv1.GetProfileResponse, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		// сюда можно попасть только если интерсептор не положил userID — это баг сервера, а не клиента
		return nil, status.Error(codes.Internal, "internal error")
	}

	out, err := s.profile.GetProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, corerrors.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	return toGetProfileResponse(out), nil
}

func (s *Server) ChangePassword(ctx context.Context, req *userv1.ChangePasswordRequest) (*userv1.ChangePasswordResponse, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Internal, "internal error")
	}

	err := s.passwordChange.ChangePassword(ctx, toChangePasswordInput(req, userID))
	if err != nil {
		if errors.Is(err, corerrors.ErrInvalidCredentials) {
			return nil, status.Error(codes.InvalidArgument, "current password is incorrect")
		}
		if errors.Is(err, corerrors.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &userv1.ChangePasswordResponse{}, nil
}
