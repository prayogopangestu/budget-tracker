package middleware

import (
	"fmt"

	"backend-budget-tracker/internal/infrastructure/logger"

	"github.com/gin-gonic/gin"
)

// ErrorHandling handles error responses and recovers from panics
func ErrorHandling(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				err := fmt.Errorf("panic recovered: %v", r)
				log.Error("Panic recovered",
					"error", err,
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
				)
				c.JSON(500, gin.H{
					"error": "Internal server error",
				})
				c.Abort()
			}
		}()

		c.Next()

		// Check for errors in context
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			log.Error("Request error",
				"error", err.Error(),
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
			)
		}
	}
}
