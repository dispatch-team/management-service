package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func NewKeycloakAuthMiddleware(keycloakService domain.KeycloakService, realm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.Response{"error": "Authorization header missing"})
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.Response{"error": "Invalid authorization header format"})
			return
		}

		token := tokenParts[1]
		authenticatedUser, err := keycloakService.ValidateToken(c.Request.Context(), realm, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.Response{"error": "Invalid token: " + err.Error()})
			return
		}

		c.Set("user", authenticatedUser)
		c.Next()
	}
}
