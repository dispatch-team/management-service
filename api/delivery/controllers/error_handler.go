package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func handleError(ctx *gin.Context, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		status := http.StatusInternalServerError

		switch appErr.Code {
		case domain.ErrCodeBadRequest:
			status = http.StatusBadRequest
		case domain.ErrCodeNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeUnauthorized:
			status = http.StatusUnauthorized
		case domain.ErrCodeForbidden:
			status = http.StatusForbidden
		case domain.ErrCodeConflict:
			status = http.StatusConflict
		case domain.ErrCodeInternal:
			status = http.StatusInternalServerError
		}

		ctx.AbortWithStatusJSON(status, domain.Response{
			"error": appErr.Message,
			"code":  appErr.Code,
		})
		return
	}

	ctx.AbortWithStatusJSON(http.StatusInternalServerError, domain.Response{
		"error": "Internal server error",
	})
}
