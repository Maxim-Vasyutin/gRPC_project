package application

import (
	"context"
	"fmt"

	"user-service/internal/core/corerrors"
	"user-service/internal/core/ports/inbound"
	"user-service/internal/core/ports/outbound"
)

// Проверка при компиляции: use case реализует inbound-порт.
var _ inbound.Authenticator = (*AuthenticateUseCase)(nil)

type AuthenticateUseCase struct {
	verifier outbound.TokenVerifier
}

func NewAuthenticateUseCase(verifier outbound.TokenVerifier) *AuthenticateUseCase {
	// по образцу NewLogoutUseCase
	return &AuthenticateUseCase{
		verifier: verifier,
	}
}

func (uc *AuthenticateUseCase) Authenticate(ctx context.Context, accessToken string) (string, error) {
	if accessToken == "" {
		return "", corerrors.ErrUnauthenticated
	}

	userID, err := uc.verifier.Verify(accessToken)
	if err != nil {
		return "", fmt.Errorf("%w: %w", corerrors.ErrUnauthenticated, err)
	}

	return userID, nil
}
