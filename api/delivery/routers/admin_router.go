package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/delivery/controllers"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func NewAdminRouter(api *gin.RouterGroup, authMiddleware gin.HandlerFunc, clientRoleMiddleware func(...domain.UserRole) gin.HandlerFunc, adminUsecase domain.AdminUsecase) {
	adminController := controllers.NewAdminController(adminUsecase)

	admin := api.Group("/admins")

	admin.POST("/login", adminController.Login)

	admin.Use(authMiddleware)
	admin.Use(clientRoleMiddleware(domain.UserRoleAdmin))
	admin.GET("/profile", adminController.GetProfile)
	admin.PATCH("/profile", adminController.UpdateProfile)
	admin.GET("/users/:id", adminController.GetUserInfo)
	admin.GET("/users/username/:username", adminController.GetUserInfoByUsername)
}
