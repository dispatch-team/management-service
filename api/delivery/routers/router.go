package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/infrastructure/middleware"
)

func SetupRoutes(
	app *gin.Engine,
	env *domain.EnvironmentVariables,
	keycloakService domain.KeycloakService,
	adminUsecase domain.AdminUsecase,
) {
	api := app.Group("/api/" + env.ROUTE_PREFIX)

	authMiddleware := middleware.NewKeycloakAuthMiddleware(keycloakService, env.KEYCLOAK_REALM)
	clientRoleMiddleware := middleware.ClientRoleMiddleware

	NewAdminRouter(api, authMiddleware, clientRoleMiddleware, adminUsecase)
}
