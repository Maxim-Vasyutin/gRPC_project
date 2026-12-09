package grpcadapter

import (
	"context"
	userv1 "contracts/generated/user/v1"
	"errors"
	"strings"
	"user-service/internal/core/corerrors"
	"user-service/internal/core/ports/inbound"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var publicMethods = map[string]bool{
	userv1.UserService_Register_FullMethodName: true,
	userv1.UserService_Login_FullMethodName:    true,
	userv1.UserService_Refresh_FullMethodName:  true,
	userv1.UserService_Logout_FullMethodName:   true,
}

// userIDKey — ключ для userID в context. Свой тип, чтобы не столкнуться с чужими ключами.
type userIDKey struct{}

// UserIDFromContext достаёт userID, который положил AuthInterceptor.
// Им будут пользоваться хендлеры защищённых методов (GetProfile, UpdateProfile).
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok
}

func AuthInterceptor(auth inbound.Authenticator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {

		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		token, found := strings.CutPrefix(values[0], "Bearer ")
		if !found {
			return nil, status.Error(codes.Unauthenticated, "authorization header must be: Bearer <token>")
		}

		userID, err := auth.Authenticate(ctx, token)
		if err != nil {
			if errors.Is(err, corerrors.ErrUnauthenticated) {
				return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
			}
			return nil, status.Error(codes.Internal, "internal error")
		}

		ctx = context.WithValue(ctx, userIDKey{}, userID)

		return handler(ctx, req)

	}
}
