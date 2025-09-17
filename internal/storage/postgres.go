package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ErrUserNotFound is returned when the requested user does not exist.
var ErrUserNotFound = errors.New("user not found")

// PostgresUserRepository retrieves users by invoking the psql command-line client.
type PostgresUserRepository struct {
	databaseURL string
}

// NewPostgresUserRepository creates a new repository backed by PostgreSQL.
func NewPostgresUserRepository(databaseURL string) *PostgresUserRepository {
	return &PostgresUserRepository{databaseURL: databaseURL}
}

// GetByUsername loads a user by username.
func (r *PostgresUserRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	if username == "" {
		return User{}, ErrUserNotFound
	}

	query := fmt.Sprintf("SELECT id, username, full_name, password_hash, role, token FROM users WHERE username = '%s' LIMIT 1;", escapeLiteral(username))

	out, err := r.runQuery(ctx, query)
	if err != nil {
		return User{}, err
	}

	line := strings.TrimSpace(out)
	if line == "" {
		return User{}, ErrUserNotFound
	}

	fields := strings.Split(line, ",")
	if len(fields) != 6 {
		return User{}, fmt.Errorf("unexpected column count: %d", len(fields))
	}

	id, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 10, 64)
	if err != nil {
		return User{}, fmt.Errorf("parse id: %w", err)
	}

	user := User{
		ID:           id,
		Username:     strings.TrimSpace(fields[1]),
		FullName:     strings.TrimSpace(fields[2]),
		PasswordHash: strings.TrimSpace(fields[3]),
		Role:         strings.TrimSpace(fields[4]),
		Token:        strings.TrimSpace(fields[5]),
	}

	return user, nil
}

func (r *PostgresUserRepository) runQuery(ctx context.Context, sql string) (string, error) {
	if _, err := exec.LookPath("psql"); err != nil {
		return "", fmt.Errorf("psql binary not found: %w", err)
	}

	cmd := exec.CommandContext(ctx, "psql", r.databaseURL, "-v", "ON_ERROR_STOP=1", "-q", "-X", "-t", "-A", "-F", ",", "-c", sql)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
		}
		return "", err
	}

	return stdout.String(), nil
}

func escapeLiteral(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
