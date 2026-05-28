package usecase

import (
	"context"
	"strings"

	"github.com/Nerzal/gocloak/v13"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/domain/dtos"
)

type AdminUsecase struct {
	adminRepo       domain.AdminRepository
	keycloakService domain.KeycloakService
	env             *domain.EnvironmentVariables
}

func NewAdminUsecase(
	adminRepo domain.AdminRepository,
	keycloakService domain.KeycloakService,
	env *domain.EnvironmentVariables,
) domain.AdminUsecase {
	return &AdminUsecase{
		adminRepo:       adminRepo,
		keycloakService: keycloakService,
		env:             env,
	}
}

func (u *AdminUsecase) GetAdminProfile(ctx context.Context, user *domain.AuthenticatedUser) (*dtos.AdminDTO, error) {
	admin, err := u.adminRepo.GetByKeycloakID(ctx, user.UserID)
	if err != nil {
		return nil, err
	}

	return u.mapToDTO(admin), nil
}

func (u *AdminUsecase) UpdateAdminProfile(ctx context.Context, user *domain.AuthenticatedUser, dto *dtos.UpdateAdminDTO) (*dtos.AdminDTO, error) {
	admin, err := u.adminRepo.GetByKeycloakID(ctx, user.UserID)
	if err != nil {
		return nil, err
	}

	if dto.FirstName != nil {
		admin.FirstName = *dto.FirstName
	}
	if dto.LastName != nil {
		admin.LastName = *dto.LastName
	}
	if dto.PhoneNumber != nil {
		admin.PhoneNumber = *dto.PhoneNumber
	}
	if dto.Email != nil {
		admin.Email = *dto.Email
	}

	if err := u.adminRepo.Update(ctx, admin); err != nil {
		return nil, err
	}

	return u.mapToDTO(admin), nil
}

func (u *AdminUsecase) Login(ctx context.Context, req *dtos.LoginRequest) (*dtos.LoginResponse, error) {
	existingUser, err := u.adminRepo.GetByEmail(ctx, req.Username)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			err := u.adminRepo.Create(ctx, &domain.Admin{
				KeycloakID:       "",
				FirstName:        "",
				LastName:         "",
				Email:            req.Username,
				PhoneNumber:      "",
				Status:           domain.UserStatusActive,
				KeycloakUsername: req.Username,
			})
			if err != nil {
				return nil, domain.NewUnauthorizedError("invalid credentials")
			}

			existingUser, err = u.adminRepo.GetByEmail(ctx, req.Username)
			if err != nil {
				return nil, domain.NewInternalError("unable to create and retrieve new admin", err)
			}
		} else {
			return nil, domain.NewInternalError("unable to get admin by email", err)
		}
	}

	if existingUser.Status != domain.UserStatusActive {
		return nil, domain.NewForbiddenError("user account is not active")
	}

	token, err := u.keycloakService.GetToken(
		ctx,
		u.env.KEYCLOAK_REALM,
		u.env.KEYCLOAK_CLIENT_ID,
		u.env.KEYCLOAK_CLIENT_SECRET,
		existingUser.KeycloakUsername,
		req.Password,
	)
	if err != nil {
		return nil, domain.NewUnauthorizedError("invalid credentials" + err.Error())
	}

	user, err := u.keycloakService.ValidateToken(ctx, u.env.KEYCLOAK_REALM, token.AccessToken)
	if err != nil {
		return nil, domain.NewUnauthorizedError("failed to validate token")
	}

	if !user.IsAdmin() {
		return nil, domain.NewForbiddenError("user is not authorized for this service")
	}

	existingUser.KeycloakID = user.UserID
	if err := u.adminRepo.Update(ctx, existingUser); err != nil {
		return nil, domain.NewInternalError("unable to update admin with keycloak id", err)
	}

	return &dtos.LoginResponse{
		AccessToken:      token.AccessToken,
		ExpiresIn:        token.ExpiresIn,
		RefreshExpiresIn: token.RefreshExpiresIn,
		RefreshToken:     token.RefreshToken,
		TokenType:        token.TokenType,
		NotBeforePolicy:  token.NotBeforePolicy,
		SessionState:     token.SessionState,
		Scope:            token.Scope,
	}, nil
}

func (u *AdminUsecase) GetUserInfo(ctx context.Context, keycloakID string) (*dtos.KeycloakUserDTO, error) {
	adminToken, err := u.keycloakService.GetToken(ctx, u.env.KEYCLOAK_REALM, u.env.KEYCLOAK_CLIENT_ID, u.env.KEYCLOAK_CLIENT_SECRET, u.env.KEYCLOAK_ADMIN_USERNAME, u.env.KEYCLOAK_ADMIN_PASSWORD)
	if err != nil {
		return nil, err
	}

	user, err := u.keycloakService.GetUserByID(ctx, adminToken.AccessToken, u.env.KEYCLOAK_REALM, keycloakID)
	if err != nil {
		return nil, err
	}

	return &dtos.KeycloakUserDTO{
		ID:            *user.ID,
		Username:      *user.Username,
		Email:         *user.Email,
		FirstName:     *user.FirstName,
		LastName:      *user.LastName,
		EmailVerified: *user.EmailVerified,
		Enabled:       *user.Enabled,
		Attributes:    *user.Attributes,
	}, nil
}

func (u *AdminUsecase) GetUserInfoByUsername(ctx context.Context, username string) (*dtos.KeycloakUserDTO, error) {
	adminToken, err := u.keycloakService.GetToken(ctx, u.env.KEYCLOAK_REALM, u.env.KEYCLOAK_CLIENT_ID, u.env.KEYCLOAK_CLIENT_SECRET, u.env.KEYCLOAK_ADMIN_USERNAME, u.env.KEYCLOAK_ADMIN_PASSWORD)
	if err != nil {
		return nil, err
	}

	users, err := u.keycloakService.GetUsers(ctx, adminToken.AccessToken, u.env.KEYCLOAK_REALM, gocloak.GetUsersParams{
		Username: &username,
		Exact:    gocloak.BoolP(true),
	})
	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return nil, domain.NewNotFoundError("user not found")
	}

	user := users[0]
	return &dtos.KeycloakUserDTO{
		ID:            *user.ID,
		Username:      *user.Username,
		Email:         *user.Email,
		FirstName:     *user.FirstName,
		LastName:      *user.LastName,
		EmailVerified: *user.EmailVerified,
		Enabled:       *user.Enabled,
		Attributes:    *user.Attributes,
	}, nil
}

func (u *AdminUsecase) mapToDTO(admin *domain.Admin) *dtos.AdminDTO {
	return &dtos.AdminDTO{
		ID:          admin.ID,
		KeycloakID:  admin.KeycloakID,
		FirstName:   admin.FirstName,
		LastName:    admin.LastName,
		Email:       admin.Email,
		PhoneNumber: admin.PhoneNumber,
		Status:      string(admin.Status),
	}
}
