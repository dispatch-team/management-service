package middleware_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/infrastructure/middleware"
	"github.com/timid-zy/dispatch-management-service/mocks"
	test_helpers "github.com/timid-zy/dispatch-management-service/tests/helpers"
)

func TestKeycloakAuthMiddleware(t *testing.T) {
	realm := "test-realm"

	tests := []struct {
		name           string
		setupMocks     func(mKeycloak *mocks.MockKeycloakService)
		apiKeyHeader   string
		authHeader     string
		expectedStatus int
		expectedUser   *domain.AuthenticatedUser
	}{
		{
			name: "success - valid Bearer token",
			setupMocks: func(mKeycloak *mocks.MockKeycloakService) {
				user := &domain.AuthenticatedUser{UserID: "kc-user-1"}
				mKeycloak.On("ValidateToken", mock.Anything, realm, "valid-token").Return(user, nil)
			},
			authHeader:     "Bearer valid-token",
			expectedStatus: http.StatusOK,
			expectedUser:   &domain.AuthenticatedUser{UserID: "kc-user-1"},
		},
		{
			name: "error - invalid Bearer token",
			setupMocks: func(mKeycloak *mocks.MockKeycloakService) {
				mKeycloak.On("ValidateToken", mock.Anything, realm, "invalid-token").Return(nil, errors.New("invalid"))
			},
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error - authorization header missing",
			setupMocks:     func(mKeycloak *mocks.MockKeycloakService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "error - invalid authorization header format",
			setupMocks:     func(mKeycloak *mocks.MockKeycloakService) {},
			authHeader:     "Basic dXNlcjpwYXNz",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mKeycloak := mocks.NewMockKeycloakService(t)
			tt.setupMocks(mKeycloak)

			ctx, w := test_helpers.SetupGinContext()
			if tt.apiKeyHeader != "" {
				ctx.Request.Header.Set("X-API-KEY", tt.apiKeyHeader)
			}
			if tt.authHeader != "" {
				ctx.Request.Header.Set("Authorization", tt.authHeader)
			}

			handler := middleware.NewKeycloakAuthMiddleware(mKeycloak, realm)
			handler(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedUser != nil {
				user, exists := ctx.Get("user")
				assert.True(t, exists)
				assert.Equal(t, tt.expectedUser, user)
			}
		})
	}
}
