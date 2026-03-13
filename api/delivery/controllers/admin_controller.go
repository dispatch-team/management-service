package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/domain/dtos"
)

type AdminController struct {
	adminUsecase domain.AdminUsecase
}

func NewAdminController(adminUsecase domain.AdminUsecase) *AdminController {
	return &AdminController{adminUsecase}
}

func (c *AdminController) GetProfile(ctx *gin.Context) {
	user, ok := ctx.MustGet("user").(*domain.AuthenticatedUser)
	if !ok {
		handleError(ctx, domain.NewUnauthorizedError("unauthorized"))
		return
	}

	admin, err := c.adminUsecase.GetAdminProfile(ctx.Request.Context(), user)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, admin)
}

func (c *AdminController) UpdateProfile(ctx *gin.Context) {
	user, ok := ctx.MustGet("user").(*domain.AuthenticatedUser)
	if !ok {
		handleError(ctx, domain.NewUnauthorizedError("unauthorized"))
		return
	}

	var dto dtos.UpdateAdminDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		handleError(ctx, domain.NewBadRequestError(err.Error()))
		return
	}

	admin, err := c.adminUsecase.UpdateAdminProfile(ctx.Request.Context(), user, &dto)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, admin)
}

func (c *AdminController) Login(ctx *gin.Context) {
	var req dtos.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handleError(ctx, domain.NewBadRequestError(err.Error()))
		return
	}

	res, err := c.adminUsecase.Login(ctx.Request.Context(), &req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}
