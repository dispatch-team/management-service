package domain

import (
	"context"

	"github.com/Nerzal/gocloak/v13"
	"github.com/timid-zy/dispatch-management-service/domain/dtos"
)

type AdminRepository interface {
	Create(ctx context.Context, admin *Admin) error
	GetByID(ctx context.Context, id string) (*Admin, error)
	GetByKeycloakID(ctx context.Context, keycloakID string) (*Admin, error)
	GetByEmail(ctx context.Context, email string) (*Admin, error)
	Update(ctx context.Context, admin *Admin) error
	Delete(ctx context.Context, id string) error
}

type AdminUsecase interface {
	GetAdminProfile(ctx context.Context, user *AuthenticatedUser) (*dtos.AdminDTO, error)
	UpdateAdminProfile(ctx context.Context, user *AuthenticatedUser, dto *dtos.UpdateAdminDTO) (*dtos.AdminDTO, error)
	Login(ctx context.Context, req *dtos.LoginRequest) (*dtos.LoginResponse, error)
	GetUserInfo(ctx context.Context, token string, keycloakID string) (*dtos.KeycloakUserDTO, error)
	GetUserInfoByUsername(ctx context.Context, token string, username string) (*dtos.KeycloakUserDTO, error)
}

type KeycloakService interface {
	CreateUser(ctx context.Context, token, realm string, user gocloak.User) (string, error)
	GetUserByID(ctx context.Context, token, realm, userID string) (*gocloak.User, error)
	GetUsers(ctx context.Context, token, realm string, params gocloak.GetUsersParams) ([]*gocloak.User, error)
	UpdateUser(ctx context.Context, token, realm string, user gocloak.User) error
	DeleteUser(ctx context.Context, token, realm, userID string) error
	GetToken(ctx context.Context, realm, clientID, clientSecret, username, password string) (*gocloak.JWT, error)
	RefreshToken(ctx context.Context, realm, clientID, clientSecret, refreshToken string) (*gocloak.JWT, error)
	ValidateToken(ctx context.Context, realm, token string) (*AuthenticatedUser, error)
	AddClientRoleToUser(ctx context.Context, token, realm, clientID, userID string, role UserRole) error
}

type UserValidationService interface {
	IsValidUserStatus(status string) bool
}
