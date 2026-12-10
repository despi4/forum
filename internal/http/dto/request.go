package dto

import "github.com/google/uuid"

type SingInRequest struct {
	UsernameOrEmail string `json:"usernameOrEmail"`
	Password        string `json:"password"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type CreatePostRequest struct {
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	CategoryID uuid.UUID `json:"categoryID"`
}
