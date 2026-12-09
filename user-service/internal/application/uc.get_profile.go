package application

import (
	"context"
	"fmt"
	"user-service/internal/core/dto"
	"user-service/internal/core/ports/inbound"
	"user-service/internal/core/ports/outbound"
)

var _ inbound.ProfileGetter = (*GetProfileUseCase)(nil)

type GetProfileUseCase struct {
	users outbound.ProfileUserRepository
}

func NewGetProfileUseCase(users outbound.ProfileUserRepository) *GetProfileUseCase {
	return &GetProfileUseCase{users: users}
}

func (uc *GetProfileUseCase) GetProfile(ctx context.Context, userID string) (dto.ProfileOutput, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return dto.ProfileOutput{}, fmt.Errorf("get profile: %w", err)
	}
	return dto.ProfileOutput{
		UserID: user.ID,
		Email:  user.Email,
		Login:  user.Login,
	}, nil
}
