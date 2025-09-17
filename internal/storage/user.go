package storage

import "context"

// User represents a row in the users table.
type User struct {
	ID           int64
	Username     string
	FullName     string
	PasswordHash string
	Role         string
	Token        string
}

// UserRepository provides access to user records.
type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (User, error)
}
