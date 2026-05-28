package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/timid-zy/dispatch-management-service/delivery/controllers"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/domain/dtos"
	"github.com/timid-zy/dispatch-management-service/mocks"
	test_helpers "github.com/timid-zy/dispatch-management-service/tests/helpers"
)

func TestAdminController_GetProfile(t *testing.T) {
	user := &domain.AuthenticatedUser{UserID: "admin-1"}
	tests := []struct {
		name           string
		injectUser     bool
		setupMocks     func(m *mocks.MockAdminUsecase)
		expectedStatus int
	}{
		{
			name:       "success",
			injectUser: true,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetAdminProfile", mock.Anything, user).Return(&dtos.AdminDTO{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "unauthorized",
			injectUser:     false,
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "usecase error",
			injectUser: true,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetAdminProfile", mock.Anything, user).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:       "not found",
			injectUser: true,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetAdminProfile", mock.Anything, user).Return(nil, domain.NewNotFoundError("admin not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:       "conflict",
			injectUser: true,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetAdminProfile", mock.Anything, user).Return(nil, domain.NewConflictError("conflict"))
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:       "internal server error",
			injectUser: true,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetAdminProfile", mock.Anything, user).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mu := mocks.NewMockAdminUsecase(t)
			tt.setupMocks(mu)
			controller := controllers.NewAdminController(mu)

			ctx, w := test_helpers.SetupGinContext()
			ctx.Request, _ = http.NewRequest("GET", "/", nil)

			if tt.injectUser {
				test_helpers.InjectMockUser(ctx, user)
			}

			controller.GetProfile(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAdminController_UpdateProfile(t *testing.T) {
	user := &domain.AuthenticatedUser{UserID: "admin-1"}
	firstName := "Updated"
	lastName := "Admin"
	tests := []struct {
		name           string
		injectUser     bool
		body           interface{}
		setupMocks     func(m *mocks.MockAdminUsecase)
		expectedStatus int
	}{
		{
			name:       "success",
			injectUser: true,
			body: dtos.UpdateAdminDTO{
				FirstName: &firstName,
				LastName:  &lastName,
			},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("UpdateAdminProfile", mock.Anything, user, mock.AnythingOfType("*dtos.UpdateAdminDTO")).Return(&dtos.AdminDTO{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "unauthorized",
			injectUser: false,
			body: dtos.UpdateAdminDTO{
				FirstName: &firstName,
			},
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid body",
			injectUser:     true,
			body:           "invalid",
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "usecase error",
			injectUser: true,
			body: dtos.UpdateAdminDTO{
				FirstName: &firstName,
			},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("UpdateAdminProfile", mock.Anything, user, mock.Anything).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:       "unknown usecase error",
			injectUser: true,
			body: dtos.UpdateAdminDTO{
				FirstName: &firstName,
			},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("UpdateAdminProfile", mock.Anything, user, mock.Anything).Return(nil, errors.New("unknown error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mu := mocks.NewMockAdminUsecase(t)
			tt.setupMocks(mu)
			controller := controllers.NewAdminController(mu)

			jsonBody, _ := json.Marshal(tt.body)
			ctx, w := test_helpers.SetupGinContext()
			ctx.Request, _ = http.NewRequest("PATCH", "/", bytes.NewBuffer(jsonBody))
			ctx.Request.Header.Set("Content-Type", "application/json")

			if tt.injectUser {
				test_helpers.InjectMockUser(ctx, user)
			}

			controller.UpdateProfile(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAdminController_Login(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		setupMocks     func(m *mocks.MockAdminUsecase)
		expectedStatus int
	}{
		{
			name: "success",
			body: dtos.LoginRequest{
				Username: "admin",
				Password: "password",
			},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("Login", mock.Anything, mock.AnythingOfType("*dtos.LoginRequest")).Return(&dtos.LoginResponse{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid body",
			body:           "invalid",
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "unauthorized",
			body: dtos.LoginRequest{Username: "admin", Password: "wrong-password"},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("Login", mock.Anything, mock.Anything).Return(nil, domain.NewUnauthorizedError("invalid credentials"))
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "usecase error",
			body: dtos.LoginRequest{Username: "admin", Password: "password"},
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("Login", mock.Anything, mock.Anything).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mu := mocks.NewMockAdminUsecase(t)
			tt.setupMocks(mu)
			controller := controllers.NewAdminController(mu)

			jsonBody, _ := json.Marshal(tt.body)
			ctx, w := test_helpers.SetupGinContext()
			ctx.Request, _ = http.NewRequest("POST", "/", bytes.NewBuffer(jsonBody))
			ctx.Request.Header.Set("Content-Type", "application/json")

			controller.Login(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAdminController_GetUserInfo(t *testing.T) {
	keycloakID := "user-123"
	token := "valid-token"
	tests := []struct {
		name           string
		keycloakID     string
		token          string
		setupMocks     func(m *mocks.MockAdminUsecase)
		expectedStatus int
	}{
		{
			name:       "success",
			keycloakID: keycloakID,
			token:      "Bearer " + token,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetUserInfo", mock.Anything, token, keycloakID).Return(&dtos.KeycloakUserDTO{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing id",
			keycloakID:     "",
			token:          "Bearer " + token,
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid token format",
			keycloakID:     keycloakID,
			token:          "invalid-token",
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "usecase error",
			keycloakID: keycloakID,
			token:      "Bearer " + token,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetUserInfo", mock.Anything, token, keycloakID).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mu := mocks.NewMockAdminUsecase(t)
			tt.setupMocks(mu)
			controller := controllers.NewAdminController(mu)

			ctx, w := test_helpers.SetupGinContext()
			ctx.Params = []gin.Param{{Key: "id", Value: tt.keycloakID}}
			ctx.Request, _ = http.NewRequest("GET", "/", nil)
			if tt.token != "" {
				ctx.Request.Header.Set("Authorization", tt.token)
			}

			controller.GetUserInfo(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAdminController_GetUserInfoByUsername(t *testing.T) {
	username := "testuser"
	token := "valid-token"
	tests := []struct {
		name           string
		username       string
		token          string
		setupMocks     func(m *mocks.MockAdminUsecase)
		expectedStatus int
	}{
		{
			name:       "success",
			username:   username,
			token:      "Bearer " + token,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetUserInfoByUsername", mock.Anything, token, username).Return(&dtos.KeycloakUserDTO{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing username",
			username:       "",
			token:          "Bearer " + token,
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid token format",
			username:       username,
			token:          "invalid-token",
			setupMocks:     func(m *mocks.MockAdminUsecase) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "usecase error",
			username:   username,
			token:      "Bearer " + token,
			setupMocks: func(m *mocks.MockAdminUsecase) {
				m.On("GetUserInfoByUsername", mock.Anything, token, username).Return(nil, domain.NewInternalError("error", nil))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mu := mocks.NewMockAdminUsecase(t)
			tt.setupMocks(mu)
			controller := controllers.NewAdminController(mu)

			ctx, w := test_helpers.SetupGinContext()
			ctx.Params = []gin.Param{{Key: "username", Value: tt.username}}
			ctx.Request, _ = http.NewRequest("GET", "/", nil)
			if tt.token != "" {
				ctx.Request.Header.Set("Authorization", tt.token)
			}

			controller.GetUserInfoByUsername(ctx)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
