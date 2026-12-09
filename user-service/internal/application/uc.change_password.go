package application

import (
	"context"
	"fmt"
	"user-service/internal/core/corerrors"
	"user-service/internal/core/dto"
	"user-service/internal/core/ports/inbound"
	"user-service/internal/core/ports/outbound"
)

type ChangePasswordUseCase struct {
	users  outbound.PasswordUserRepository
	hasher outbound.PasswordHasher
}

func NewChangePasswordUseCase(
	users outbound.PasswordUserRepository,
	hasher outbound.PasswordHasher) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		users:  users,
		hasher: hasher,
	}
}

func (uc *ChangePasswordUseCase) ChangePassword(ctx context.Context, input dto.ChangePasswordInput) error {

	user, err := uc.users.GetByID(ctx, input.UserID)
	if err != nil {
		return fmt.Errorf("get by id: %w", err)
	}

	err = uc.hasher.Verify(input.CurrentPassword, user.PasswordHash)
	if err != nil {
		return corerrors.ErrInvalidCredentials
	}

	newHash, err := uc.hasher.Hash(input.NewPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	err = uc.users.UpdatePassword(ctx, user.ID, newHash)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

var _ inbound.PasswordChanger = (*ChangePasswordUseCase)(nil)
