package test_helpers

import (
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/mocks"
	"github.com/timid-zy/dispatch-management-service/usecase"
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

type AdminUsecaseMocks struct {
	AdminRepo       *mocks.MockAdminRepository
	KeycloakService *mocks.MockKeycloakService
	Env             *domain.EnvironmentVariables
	Usecase         domain.AdminUsecase
}

func SetupAdminUsecase(t interface {
	mock.TestingT
	Cleanup(func())
}) *AdminUsecaseMocks {
	adminRepo := mocks.NewMockAdminRepository(t)
	keycloakService := mocks.NewMockKeycloakService(t)
	env := &domain.EnvironmentVariables{
		KEYCLOAK_REALM:         "test-realm",
		KEYCLOAK_CLIENT_ID:     "test-client",
		KEYCLOAK_CLIENT_SECRET: "test-secret",
	}

	usecase := usecase.NewAdminUsecase(adminRepo, keycloakService, env)

	return &AdminUsecaseMocks{
		AdminRepo:       adminRepo,
		KeycloakService: keycloakService,
		Env:             env,
		Usecase:         usecase,
	}
}

func StrPointer(s string) *string {
	return &s
}
