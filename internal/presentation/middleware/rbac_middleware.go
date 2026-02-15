package middleware

import (
	"backend-budget-tracker/internal/domain/valueobject"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RBAC checks if the user has the required role
func RBAC(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user role from context
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(401, gin.H{
				"error": "User role not found",
			})
			c.Abort()
			return
		}

		userRoleStr, ok := userRole.(string)
		if !ok {
			c.JSON(401, gin.H{
				"error": "Invalid user role",
			})
			c.Abort()
			return
		}

		// Convert string to Role
		userRoleValue := valueobject.Role(userRoleStr)

		// Check if user has any of the required roles
		for _, roleStr := range roles {
			role := valueobject.Role(roleStr)
			if userRoleValue == role {
				c.Next()
				return
			}
		}

		c.JSON(403, gin.H{
			"error": "Insufficient permissions",
		})
		c.Abort()
	}
}

// CheckOwnership checks if the user owns the resource
func CheckOwnership(getResourceUserID func(c *gin.Context) uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context
		userIDStr, exists := c.Get("user_id")
		if !exists {
			c.JSON(401, gin.H{
				"error": "User ID not found",
			})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.JSON(400, gin.H{
				"error": "Invalid user ID",
			})
			c.Abort()
			return
		}

		// Get resource owner ID
		resourceUserID := getResourceUserID(c)

		// Check if user is admin or owns the resource
		userRole, _ := c.Get("role")
		if userRole == "admin" || userID == resourceUserID {
			c.Next()
			return
		}

		c.JSON(403, gin.H{
			"error": "You don't have permission to access this resource",
		})
		c.Abort()
	}
}
