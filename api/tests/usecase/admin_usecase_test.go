package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/Nerzal/gocloak/v13"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/domain/dtos"
	test_helpers "github.com/timid-zy/dispatch-management-service/tests/helpers"
)

func TestAdminUsecase_GetAdminProfile(t *testing.T) {
	ctx := context.Background()
	user := &domain.AuthenticatedUser{UserID: "admin-1"}

	tests := []struct {
		name          string
		setupMocks    func(m *test_helpers.AdminUsecaseMocks)
		expectedError string
	}{
		{
			name: "success",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{
					KeycloakID: "admin-1",
					Email:      "admin@example.com",
					Status:     domain.UserStatusActive,
				}
				m.AdminRepo.On("GetByKeycloakID", ctx, user.UserID).Return(admin, nil)
			},
		},
		{
			name: "repo error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByKeycloakID", ctx, user.UserID).Return(nil, errors.New("db error"))
			},
			expectedError: "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := test_helpers.SetupAdminUsecase(t)
			tt.setupMocks(m)

			res, err := m.Usecase.GetAdminProfile(ctx, user)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "admin@example.com", res.Email)
			}
		})
	}
}

func TestAdminUsecase_UpdateAdminProfile(t *testing.T) {
	ctx := context.Background()
	user := &domain.AuthenticatedUser{UserID: "admin-1"}
	dto := &dtos.UpdateAdminDTO{
		FirstName:   test_helpers.StrPointer("Updated"),
		LastName:    test_helpers.StrPointer("Admin"),
		Email:       test_helpers.StrPointer("admin@test.com"),
		PhoneNumber: test_helpers.StrPointer("1234567890"),
	}
	tests := []struct {
		name          string
		setupMocks    func(m *test_helpers.AdminUsecaseMocks)
		expectedError string
	}{
		{
			name: "success",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{
					KeycloakID: "admin-1",
					FirstName:  "Original",
				}
				m.AdminRepo.On("GetByKeycloakID", ctx, user.UserID).Return(admin, nil)
				m.AdminRepo.On("Update", ctx, mock.AnythingOfType("*domain.Admin")).Return(nil)
			},
		},
		{
			name: "get admin error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByKeycloakID", ctx, user.UserID).Return(nil, errors.New("db error"))
			},
			expectedError: "db error",
		},
		{
			name: "update error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{
					KeycloakID: "admin-1",
				}
				m.AdminRepo.On("GetByKeycloakID", ctx, user.UserID).Return(admin, nil)
				m.AdminRepo.On("Update", ctx, mock.Anything).Return(errors.New("update error"))
			},
			expectedError: "update error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := test_helpers.SetupAdminUsecase(t)
			tt.setupMocks(m)

			res, err := m.Usecase.UpdateAdminProfile(ctx, user, dto)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, *dto.FirstName, res.FirstName)
			}
		})
	}
}

func TestAdminUsecase_Login(t *testing.T) {
	ctx := context.Background()
	req := &dtos.LoginRequest{Username: "admin@example.com", Password: "password"}

	tests := []struct {
		name          string
		setupMocks    func(m *test_helpers.AdminUsecaseMocks)
		expectedError string
	}{
		{
			name: "success - existing user",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{
					KeycloakUsername: "admin",
					Email:            req.Username,
					Status:           domain.UserStatusActive,
				}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(&gocloak.JWT{AccessToken: "token"}, nil)
				m.KeycloakService.On("ValidateToken", ctx, m.Env.KEYCLOAK_REALM, "token").Return(&domain.AuthenticatedUser{UserID: "admin-1", ClientRoles: []string{string(domain.UserRoleAdmin)}}, nil)
				m.AdminRepo.On("Update", ctx, mock.AnythingOfType("*domain.Admin")).Return(nil)
			},
		},
		{
			name: "success - new user created",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(nil, errors.New("admin not found")).Once()
				m.AdminRepo.On("Create", ctx, mock.AnythingOfType("*domain.Admin")).Return(nil)
				admin := &domain.Admin{
					KeycloakUsername: "admin",
					Email:            req.Username,
					Status:           domain.UserStatusActive,
				}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil).Once()
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(&gocloak.JWT{AccessToken: "token"}, nil)
				m.KeycloakService.On("ValidateToken", ctx, m.Env.KEYCLOAK_REALM, "token").Return(&domain.AuthenticatedUser{UserID: "admin-1", ClientRoles: []string{string(domain.UserRoleAdmin)}}, nil)
				m.AdminRepo.On("Update", ctx, mock.AnythingOfType("*domain.Admin")).Return(nil)
			},
		},
		{
			name: "fail - get admin initial error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(nil, errors.New("db error"))
			},
			expectedError: "unable to get admin by email",
		},
		{
			name: "fail - create new admin error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(nil, errors.New("admin not found")).Once()
				m.AdminRepo.On("Create", ctx, mock.Anything).Return(errors.New("create error"))
			},
			expectedError: "invalid credentials",
		},
		{
			name: "fail - get admin after create error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(nil, errors.New("admin not found")).Once()
				m.AdminRepo.On("Create", ctx, mock.Anything).Return(nil)
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(nil, errors.New("db error")).Once()
			},
			expectedError: "unable to create and retrieve new admin",
		},
		{
			name: "fail - user account not active",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{Status: domain.UserStatusInactive}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
			},
			expectedError: "user account is not active",
		},
		{
			name: "fail - get token error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{KeycloakUsername: "admin", Status: domain.UserStatusActive}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(nil, errors.New("auth error"))
			},
			expectedError: "invalid credentials",
		},
		{
			name: "fail - validate token error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{KeycloakUsername: "admin", Status: domain.UserStatusActive}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(&gocloak.JWT{AccessToken: "token"}, nil)
				m.KeycloakService.On("ValidateToken", ctx, m.Env.KEYCLOAK_REALM, "token").Return(nil, errors.New("validate error"))
			},
			expectedError: "failed to validate token",
		},
		{
			name: "fail - not an admin",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{KeycloakUsername: "admin", Status: domain.UserStatusActive}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(&gocloak.JWT{AccessToken: "token"}, nil)
				m.KeycloakService.On("ValidateToken", ctx, m.Env.KEYCLOAK_REALM, "token").Return(&domain.AuthenticatedUser{UserID: "user-1", ClientRoles: []string{string(domain.UserRoleMerchant)}}, nil)
			},
			expectedError: "user is not authorized for this service",
		},
		{
			name: "fail - update admin error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				admin := &domain.Admin{KeycloakUsername: "admin", Status: domain.UserStatusActive}
				m.AdminRepo.On("GetByEmail", ctx, req.Username).Return(admin, nil)
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, admin.KeycloakUsername, req.Password).Return(&gocloak.JWT{AccessToken: "token"}, nil)
				m.KeycloakService.On("ValidateToken", ctx, m.Env.KEYCLOAK_REALM, "token").Return(&domain.AuthenticatedUser{UserID: "admin-1", ClientRoles: []string{string(domain.UserRoleAdmin)}}, nil)
				m.AdminRepo.On("Update", ctx, mock.Anything).Return(errors.New("update error"))
			},
			expectedError: "unable to update admin with keycloak id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := test_helpers.SetupAdminUsecase(t)
			tt.setupMocks(m)

			res, err := m.Usecase.Login(ctx, req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "token", res.AccessToken)
			}
		})
	}
}

func TestAdminUsecase_GetUserInfo(t *testing.T) {
	ctx := context.Background()
	keycloakID := "user-123"

	tests := []struct {
		name          string
		setupMocks    func(m *test_helpers.AdminUsecaseMocks)
		expectedError string
	}{
		{
			name: "success",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				user := &gocloak.User{
					ID:            test_helpers.StrPointer(keycloakID),
					Username:      test_helpers.StrPointer("testuser"),
					Email:         test_helpers.StrPointer("test@example.com"),
					FirstName:     test_helpers.StrPointer("Test"),
					LastName:      test_helpers.StrPointer("User"),
					EmailVerified: gocloak.BoolP(true),
					Enabled:       gocloak.BoolP(true),
					Attributes:    &map[string][]string{"test": {"attr"}},
				}
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(&gocloak.JWT{AccessToken: "admin-token"}, nil)
				m.KeycloakService.On("GetUserByID", ctx, "admin-token", m.Env.KEYCLOAK_REALM, keycloakID).Return(user, nil)
			},
		},
		{
			name: "get token error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(nil, errors.New("token error"))
			},
			expectedError: "token error",
		},
		{
			name: "keycloak error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(&gocloak.JWT{AccessToken: "admin-token"}, nil)
				m.KeycloakService.On("GetUserByID", ctx, "admin-token", m.Env.KEYCLOAK_REALM, keycloakID).Return(nil, errors.New("keycloak error"))
			},
			expectedError: "keycloak error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := test_helpers.SetupAdminUsecase(t)
			tt.setupMocks(m)

			res, err := m.Usecase.GetUserInfo(ctx, keycloakID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, keycloakID, res.ID)
				assert.Equal(t, "testuser", res.Username)
			}
		})
	}
}

func TestAdminUsecase_GetUserInfoByUsername(t *testing.T) {
	ctx := context.Background()
	username := "testuser"

	tests := []struct {
		name          string
		setupMocks    func(m *test_helpers.AdminUsecaseMocks)
		expectedError string
	}{
		{
			name: "success",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				users := []*gocloak.User{
					{
						ID:            test_helpers.StrPointer("user-123"),
						Username:      test_helpers.StrPointer(username),
						Email:         test_helpers.StrPointer("test@example.com"),
						FirstName:     test_helpers.StrPointer("Test"),
						LastName:      test_helpers.StrPointer("User"),
						EmailVerified: gocloak.BoolP(true),
						Enabled:       gocloak.BoolP(true),
						Attributes:    &map[string][]string{"test": {"attr"}},
					},
				}
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(&gocloak.JWT{AccessToken: "admin-token"}, nil)
				m.KeycloakService.On("GetUsers", ctx, "admin-token", m.Env.KEYCLOAK_REALM, gocloak.GetUsersParams{
					Username: &username,
					Exact:    gocloak.BoolP(true),
				}).Return(users, nil)
			},
		},
		{
			name: "not found",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(&gocloak.JWT{AccessToken: "admin-token"}, nil)
				m.KeycloakService.On("GetUsers", ctx, "admin-token", m.Env.KEYCLOAK_REALM, gocloak.GetUsersParams{
					Username: &username,
					Exact:    gocloak.BoolP(true),
				}).Return([]*gocloak.User{}, nil)
			},
			expectedError: "user not found",
		},
		{
			name: "keycloak error",
			setupMocks: func(m *test_helpers.AdminUsecaseMocks) {
				m.KeycloakService.On("GetToken", ctx, m.Env.KEYCLOAK_REALM, m.Env.KEYCLOAK_CLIENT_ID, m.Env.KEYCLOAK_CLIENT_SECRET, m.Env.KEYCLOAK_ADMIN_USERNAME, m.Env.KEYCLOAK_ADMIN_PASSWORD).Return(&gocloak.JWT{AccessToken: "admin-token"}, nil)
				m.KeycloakService.On("GetUsers", ctx, "admin-token", m.Env.KEYCLOAK_REALM, gocloak.GetUsersParams{
					Username: &username,
					Exact:    gocloak.BoolP(true),
				}).Return(nil, errors.New("keycloak error"))
			},
			expectedError: "keycloak error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := test_helpers.SetupAdminUsecase(t)
			tt.setupMocks(m)

			res, err := m.Usecase.GetUserInfoByUsername(ctx, username)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, username, res.Username)
			}
		})
	}
}
