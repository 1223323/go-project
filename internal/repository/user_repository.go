package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jashchauhan/go-project/db/sqlc"
)

// UserRepository handles database operations for users
type UserRepository struct {
	queries *sqlc.Queries
	db      *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

// Create creates a new user in the database
func (r *UserRepository) Create(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error) {
	user, err := r.queries.CreateUser(ctx, params)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("failed to create user: %w", err)
	}
	return user, nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return sqlc.User{}, fmt.Errorf("user not found")
		}
		return sqlc.User{}, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// List retrieves a list of users with pagination
func (r *UserRepository) List(ctx context.Context, params sqlc.ListUsersParams) ([]sqlc.User, error) {
	users, err := r.queries.ListUsers(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, params sqlc.UpdateUserParams) (sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, params)
	if err != nil {
		if err == sql.ErrNoRows {
			return sqlc.User{}, fmt.Errorf("user not found")
		}
		return sqlc.User{}, fmt.Errorf("failed to update user: %w", err)
	}
	return user, nil
}

// Delete deletes a user by ID
func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// Count returns the total number of users
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	count, err := r.queries.CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}
