package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"

	"auth/internal/storage"
)

// ErrInvalidCredentials is returned when the provided login or password is not valid.
var ErrInvalidCredentials = errors.New("invalid credentials")

// Service describes the available authentication operations.
type Service interface {
	Authenticate(ctx context.Context, login, password string) (Response, error)
}

// Response represents the payload returned to the client after a successful authentication.
type Response struct {
	TokenString string `json:"token_string"`
	Username    string `json:"username"`
	FullName    string `json:"fullname"`
	Role        string `json:"role"`
}

// NewService creates a new authentication service.
func NewService(repo storage.UserRepository) Service {
	return &service{repo: repo}
}

type service struct {
	repo storage.UserRepository
}

// Authenticate validates user credentials and returns profile information.
func (s *service) Authenticate(ctx context.Context, login, password string) (Response, error) {
	if login == "" || password == "" {
		return Response{}, ErrInvalidCredentials
	}

	user, err := s.repo.GetByUsername(ctx, login)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return Response{}, ErrInvalidCredentials
		}
		return Response{}, err
	}

	if !verifyPassword(password, user.PasswordHash) {
		return Response{}, ErrInvalidCredentials
	}

	return Response{
		TokenString: user.Token,
		Username:    user.Username,
		FullName:    user.FullName,
		Role:        user.Role,
	}, nil
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func verifyPassword(password, storedHash string) bool {
	calculated := hashPassword(password)
	if len(calculated) != len(storedHash) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(calculated), []byte(storedHash)) == 1
}
