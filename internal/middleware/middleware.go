package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jashchauhan/go-project/internal/logger"
	"go.uber.org/zap"
)

// RequestID adds a unique request ID to each request
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if request ID already exists in headers
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			// Generate a new UUID
			requestID = uuid.New().String()
		}
		
		// Set request ID in context and response header
		c.Locals("requestID", requestID)
		c.Set("X-Request-ID", requestID)
		
		return c.Next()
	}
}

// Logger logs request details
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		
		// Get request ID from context
		requestID, _ := c.Locals("requestID").(string)
		
		// Log incoming request
		logger.Log.Info("incoming request",
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
		)
		
		// Process request
		err := c.Next()
		
		// Calculate duration
		duration := time.Since(start)
		
		// Log response
		logger.Log.Info("request completed",
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
		)
		
		return err
	}
}

// Recovery handles panics and returns 500 error
func Recovery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := c.Locals("requestID").(string)
				logger.Log.Error("panic recovered",
					zap.String("request_id", requestID),
					zap.Any("error", r),
				)
				
				_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Internal server error",
				})
			}
		}()
		
		return c.Next()
	}
}
