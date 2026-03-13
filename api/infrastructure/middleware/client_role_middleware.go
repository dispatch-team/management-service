package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func ClientRoleMiddleware(requiredRoles ...domain.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRaw, exists := c.Get("user")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "User not found in context",
			})
			return
		}

		user, ok := userRaw.(*domain.AuthenticatedUser)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user type in context",
			})
			return
		}

		if user.ClientRoles == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "No resource access found",
			})
			return
		}

		if !hasAnyRequiredRole(user.ClientRoles, requiredRoles) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Insufficient permissions",
			})
			return
		}

		c.Next()
	}
}

func hasAnyRequiredRole(userRoles []string, requiredRoles []domain.UserRole) bool {
	roleSet := make(map[string]struct{})
	for _, role := range userRoles {
		roleSet[role] = struct{}{}
	}

	for _, required := range requiredRoles {
		if _, exists := roleSet[string(required)]; exists {
			return true
		}
	}

	return false
}
