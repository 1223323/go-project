package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jashchauhan/go-project/db/sqlc"
	"github.com/jashchauhan/go-project/internal/models"
	"github.com/jashchauhan/go-project/internal/repository"
)

// UserService handles business logic for user operations
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	// Parse the DOB string
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid date format: %w", err)
	}

	// Create user in database
	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
	}, nil
}

// GetUser retrieves a user by ID and calculates their age
func (s *UserService) GetUser(ctx context.Context, id int32) (models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserResponse{}, err
	}

	age := models.CalculateAge(user.Dob)

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  age,
	}, nil
}

// ListUsers retrieves a paginated list of users with ages
func (s *UserService) ListUsers(ctx context.Context, pagination models.PaginationQuery) ([]models.UserResponse, error) {
	limit, offset := pagination.GetDefaults()

	users, err := s.repo.List(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserResponse, len(users))
	for i, user := range users {
		age := models.CalculateAge(user.Dob)
		responses[i] = models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  user.Dob.Format("2006-01-02"),
			Age:  age,
		}
	}

	return responses, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	// Parse the DOB string
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid date format: %w", err)
	}

	// Update user in database
	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
	}, nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}
