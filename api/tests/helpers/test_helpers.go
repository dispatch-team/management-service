package test_helpers

import (
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/domain"
)

func SetupGinContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest("GET", "/", nil)
	return ctx, w
}

func InjectMockUser(ctx *gin.Context, user *domain.AuthenticatedUser) {
	ctx.Set("user", user)
}

func UintPtr(number uint) *uint {
	return &number
}
