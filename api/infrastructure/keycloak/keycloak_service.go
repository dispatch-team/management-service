package keycloak

import (
	"context"
	"fmt"

	"github.com/Nerzal/gocloak/v13"
	"github.com/timid-zy/dispatch-management-service/domain"
)

type KeycloakService struct {
	client *gocloak.GoCloak
	env    *domain.EnvironmentVariables
}

func NewKeycloakService(env *domain.EnvironmentVariables) (domain.KeycloakService, error) {
	client := gocloak.NewClient(env.KEYCLOAK_HOST)
	return &KeycloakService{
		client: client,
		env:    env,
	}, nil
}

func (s *KeycloakService) CreateUser(ctx context.Context, token, realm string, user gocloak.User) (string, error) {
	return s.client.CreateUser(ctx, token, realm, user)
}

func (s *KeycloakService) GetUserByID(ctx context.Context, token, realm, userID string) (*gocloak.User, error) {
	return s.client.GetUserByID(ctx, token, realm, userID)
}

func (s *KeycloakService) GetUsers(ctx context.Context, token, realm string, params gocloak.GetUsersParams) ([]*gocloak.User, error) {
	return s.client.GetUsers(ctx, token, realm, params)
}

func (s *KeycloakService) UpdateUser(ctx context.Context, token, realm string, user gocloak.User) error {
	return s.client.UpdateUser(ctx, token, realm, user)
}

func (s *KeycloakService) DeleteUser(ctx context.Context, token, realm, userID string) error {
	return s.client.DeleteUser(ctx, token, realm, userID)
}

func (s *KeycloakService) GetToken(ctx context.Context, realm, clientID, clientSecret, username, password string) (*gocloak.JWT, error) {
	return s.client.Login(ctx, clientID, clientSecret, realm, username, password)
}

func (s *KeycloakService) RefreshToken(ctx context.Context, realm, clientID, clientSecret, refreshToken string) (*gocloak.JWT, error) {
	return s.client.RefreshToken(ctx, refreshToken, clientID, clientSecret, realm)
}

func (s *KeycloakService) ValidateToken(
	ctx context.Context,
	realm, token string,
) (*domain.AuthenticatedUser, error) {
	introspect, err := s.client.RetrospectToken(
		ctx,
		token,
		s.env.KEYCLOAK_CLIENT_ID,
		s.env.KEYCLOAK_CLIENT_SECRET,
		realm,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to introspect token: %w", err)
	}

	if introspect.Active == nil || !*introspect.Active {
		return nil, fmt.Errorf("token is not active")
	}

	_, claims, err := s.client.DecodeAccessToken(ctx, token, realm)
	if err != nil {
		return nil, fmt.Errorf("failed to decode access token: %w", err)
	}

	c := *claims
	sub, ok := c["sub"].(string)
	if !ok || sub == "" {
		return nil, fmt.Errorf("subject missing in token")
	}

	username, _ := c["preferred_username"].(string)
	email, _ := c["email"].(string)
	emailVerified, _ := c["email_verified"].(bool)
	firstName, _ := c["given_name"].(string)
	lastName, _ := c["family_name"].(string)
	fullName, _ := c["name"].(string)
	sessionID, _ := c["session_state"].(string)

	var clientRoles []string
	if resourceAccess, ok := c["resource_access"].(map[string]interface{}); ok {
		if client, ok := resourceAccess[s.env.KEYCLOAK_CLIENT_ID].(map[string]interface{}); ok {
			if roles, ok := client["roles"].([]interface{}); ok {
				for _, r := range roles {
					if roleStr, ok := r.(string); ok {
						clientRoles = append(clientRoles, roleStr)
					}
				}
			}
		}
	}

	return &domain.AuthenticatedUser{
		UserID:        sub,
		Username:      username,
		Email:         email,
		EmailVerified: emailVerified,
		FirstName:     firstName,
		LastName:      lastName,
		FullName:      fullName,
		ClientRoles:   clientRoles,
		SessionID:     sessionID,
	}, nil
}

func (s *KeycloakService) AddClientRoleToUser(ctx context.Context, token, realm, clientID, userID string, role domain.UserRole) error {
	clients, err := s.client.GetClients(ctx, token, realm, gocloak.GetClientsParams{
		ClientID: gocloak.StringP(clientID),
	})
	if err != nil || len(clients) == 0 {
		return fmt.Errorf("failed to find client: %w", err)
	}
	clientUUID := *clients[0].ID

	r, err := s.client.GetClientRole(ctx, token, realm, clientUUID, string(role))
	if err != nil {
		return fmt.Errorf("failed to find role %s: %w", role, err)
	}

	err = s.client.AddClientRoleToUser(ctx, token, realm, clientUUID, userID, []gocloak.Role{*r})
	if err != nil {
		return fmt.Errorf("failed to add role to user: %w", err)
	}

	return nil
}
