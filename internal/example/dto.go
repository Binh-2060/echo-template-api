package example

import (
	"time"

	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// CreateRequest is the JSON body for POST /examples/new.
type CreateRequest struct {
	Name string `json:"name" validate:"required,notblank"`
	Tel  string `json:"tel" validate:"required"`
}

// toInput converts the HTTP body to the service input.
func (r CreateRequest) toInput() CreateInput {
	return CreateInput{Name: r.Name, Tel: r.Tel}
}

// Response is the example JSON returned to clients.
type Response struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Tel  string `json:"tel"`
}

func toResponse(ex Example) Response {
	return Response{ID: ex.ID, Name: ex.Name, Tel: ex.Tel}
}

// LoginRequest is the JSON body for POST /examples/login.
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

func (r LoginRequest) toInput() LoginInput {
	return LoginInput{Username: r.Username, Password: r.Password}
}

// LoginResponse holds the token to send as "Authorization: Bearer <accessToken>".
type LoginResponse struct {
	AccessToken string    `json:"accessToken"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// UserResponse is the signed-in user returned by GET /examples/me.
type UserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func toUserResponse(u token.User) UserResponse {
	return UserResponse{ID: u.ID, Username: u.Username, Role: u.Role}
}
