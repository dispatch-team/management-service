package middleware_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/infrastructure/middleware"
	test_helpers "github.com/timid-zy/dispatch-management-service/tests/helpers"
)

func TestClientRoleMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		requiredRoles  []domain.UserRole
		user           *domain.AuthenticatedUser
		injectUser     bool
		expectedStatus int
	}{
		{
			name:           "user not found in context",
			requiredRoles:  []domain.UserRole{domain.UserRoleMerchant},
			injectUser:     false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid user type in context",
			requiredRoles:  []domain.UserRole{domain.UserRoleMerchant},
			injectUser:     true,
			user:           nil,
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:          "no resource access found",
			requiredRoles: []domain.UserRole{domain.UserRoleMerchant},
			injectUser:    true,
			user: &domain.AuthenticatedUser{
				UserID:      "user-1",
				ClientRoles: nil,
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "insufficient permissions",
			requiredRoles: []domain.UserRole{domain.UserRoleMerchant},
			injectUser:    true,
			user: &domain.AuthenticatedUser{
				UserID:      "user-1",
				ClientRoles: []string{string(domain.UserRoleMerchantAPI)},
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "success - exact role",
			requiredRoles: []domain.UserRole{domain.UserRoleMerchant},
			injectUser:    true,
			user: &domain.AuthenticatedUser{
				UserID:      "user-1",
				ClientRoles: []string{string(domain.UserRoleMerchant)},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "success - one of many roles",
			requiredRoles: []domain.UserRole{domain.UserRoleMerchant, domain.UserRoleMerchantAPI},

			injectUser: true,
			user: &domain.AuthenticatedUser{
				UserID:      "user-1",
				ClientRoles: []string{string(domain.UserRoleMerchantAPI)},
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, w := test_helpers.SetupGinContext()

			if tt.injectUser {
				if tt.user == nil {
					ctx.Set("user", "invalid type")
				} else {
					test_helpers.InjectMockUser(ctx, tt.user)
				}
			}

			handler := middleware.ClientRoleMiddleware(tt.requiredRoles...)
			handler(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
