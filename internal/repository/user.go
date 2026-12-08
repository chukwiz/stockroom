package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chukwiz/stockroom/internal/repository/sqlcgen"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserRepository struct {
	q            *sqlcgen.Queries
	queryTimeout time.Duration
}

func NewUserRepository(pool *pgxpool.Pool, queryTimeout time.Duration) *UserRepository {
	return &UserRepository{
		queryTimeout: queryTimeout,
		q:            sqlcgen.New(pool),
	}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	user, err := r.q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
	})

	if err != nil {
		if isUniqueViolation(err, usersEmailUniqueIndex) {
			return User{}, fmt.Errorf("repository: create user: %w", ErrEmailTaken)
		}

		return User{}, fmt.Errorf("repository: create user: %w", err)
	}

	return toUser(user), nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	user, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("repository: get user by email: %w", err)
	}

	return toUser(user), nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	user, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("repository: get user by id: %w", err)
	}

	return toUser(user), nil
}

func toUser(user sqlcgen.User) User {
	return User{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}
