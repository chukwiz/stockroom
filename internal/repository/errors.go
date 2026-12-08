package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserNotFound = errors.New("repository: user not found")
	ErrEmailTaken   = errors.New("repository: email already taken")
)

const (
	pgUniqueViolation     = "23505"
	usersEmailUniqueIndex = "users_email_lower_idx"
)

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == constraint
}
