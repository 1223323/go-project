package handler

import (
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jashchauhan/go-project/internal/logger"
	"github.com/jashchauhan/go-project/internal/models"
	"github.com/jashchauhan/go-project/internal/service"
	"go.uber.org/zap"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	service   *service.UserService
	validator *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator.New(),
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	
	if err := c.BodyParser(&req); err != nil {
		logger.Log.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		logger.Log.Warn("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Validation failed",
			Details: h.formatValidationErrors(err),
		})
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "Failed to create user",
		})
	}

	logger.Log.Info("user created successfully", zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	user, err := h.service.GetUser(c.Context(), int32(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error: "User not found",
			})
		}
		logger.Log.Error("failed to get user", zap.Error(err), zap.Int64("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "Failed to retrieve user",
		})
	}

	return c.JSON(user)
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	var pagination models.PaginationQuery
	
	if err := c.QueryParser(&pagination); err != nil {
		logger.Log.Warn("failed to parse query params", zap.Error(err))
		// Continue with default values
	}

	users, err := h.service.ListUsers(c.Context(), pagination)
	if err != nil {
		logger.Log.Error("failed to list users", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "Failed to retrieve users",
		})
	}

	return c.JSON(users)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	var req models.UpdateUserRequest
	
	if err := c.BodyParser(&req); err != nil {
		logger.Log.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		logger.Log.Warn("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Validation failed",
			Details: h.formatValidationErrors(err),
		})
	}

	user, err := h.service.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error: "User not found",
			})
		}
		logger.Log.Error("failed to update user", zap.Error(err), zap.Int64("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "Failed to update user",
		})
	}

	logger.Log.Info("user updated successfully", zap.Int64("user_id", id))
	return c.JSON(user)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		logger.Log.Error("failed to delete user", zap.Error(err), zap.Int64("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "Failed to delete user",
		})
	}

	logger.Log.Info("user deleted successfully", zap.Int64("user_id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

// formatValidationErrors converts validator errors to a readable format
func (h *UserHandler) formatValidationErrors(err error) map[string]interface{} {
	errors := make(map[string]interface{})
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := strings.ToLower(e.Field())
			errors[field] = h.getErrorMessage(e)
		}
	}
	
	return errors
}

func (h *UserHandler) getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	case "datetime":
		return "Invalid date format, expected YYYY-MM-DD"
	default:
		return "Invalid value"
	}
}
