package dto

type ChangePasswordInput struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
}
