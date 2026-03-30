package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func GetUserFromContext(ctx *gin.Context) (*domain.AuthenticatedUser, bool) {
	tempUser, ok := ctx.Get("user")
	if !ok || tempUser == nil {
		return nil, false
	}

	user := tempUser.(*domain.AuthenticatedUser)
	return user, true
}
