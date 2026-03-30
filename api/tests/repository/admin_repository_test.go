package tests

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timid-zy/dispatch-management-service/domain"
	"github.com/timid-zy/dispatch-management-service/repository"
)

func TestAdminRepository_Create(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	tests := []struct {
		name          string
		admin         *domain.Admin
		expectedError bool
	}{
		{
			name: "success",
			admin: &domain.Admin{
				KeycloakID:       "keycloak-1",
				KeycloakUsername: "admin1",
				FirstName:        "Admin",
				LastName:         "One",
				Email:            "admin1@example.com",
				PhoneNumber:      "1234567890",
				Status:           domain.UserStatusActive,
			},
			expectedError: false,
		},
		{
			name: "duplicate email",
			admin: &domain.Admin{
				KeycloakID:       "keycloak-2",
				KeycloakUsername: "admin2",
				FirstName:        "Admin",
				LastName:         "Two",
				Email:            "admin1@example.com", // Duplicate
				PhoneNumber:      "0987654321",
				Status:           domain.UserStatusActive,
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(ctx, tt.admin)
			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotZero(t, tt.admin.ID)
			}
		})
	}
}

func TestAdminRepository_GetByID(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	admin := &domain.Admin{
		KeycloakID:       "keycloak-1",
		KeycloakUsername: "admin1",
		Email:            "admin1@example.com",
	}
	db.Create(admin)
	adminID := fmt.Sprintf("%d", admin.ID)

	tests := []struct {
		name          string
		id            string
		expectedError bool
	}{
		{
			name:          "success",
			id:            adminID,
			expectedError: false,
		},
		{
			name:          "not found",
			id:            "999",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := repo.GetByID(ctx, tt.id)
			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, admin.ID, res.ID)
			}
		})
	}
}

func TestAdminRepository_GetByKeycloakID(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	admin := &domain.Admin{
		KeycloakID:       "keycloak-1",
		KeycloakUsername: "admin1",
		Email:            "admin1@example.com",
	}
	db.Create(admin)

	tests := []struct {
		name          string
		keycloakID    string
		expectedError bool
	}{
		{
			name:          "success",
			keycloakID:    "keycloak-1",
			expectedError: false,
		},
		{
			name:          "not found",
			keycloakID:    "non-existent",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := repo.GetByKeycloakID(ctx, tt.keycloakID)
			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, admin.KeycloakID, res.KeycloakID)
			}
		})
	}
}

func TestAdminRepository_GetByEmail(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	admin := &domain.Admin{
		KeycloakID:       "keycloak-1",
		KeycloakUsername: "admin1",
		Email:            "admin1@example.com",
	}
	db.Create(admin)

	tests := []struct {
		name          string
		email         string
		expectedError bool
	}{
		{
			name:          "success",
			email:         "admin1@example.com",
			expectedError: false,
		},
		{
			name:          "not found",
			email:         "notfound@example.com",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := repo.GetByEmail(ctx, tt.email)
			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, admin.Email, res.Email)
			}
		})
	}
}

func TestAdminRepository_Update(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	admin := &domain.Admin{
		KeycloakID:       "keycloak-1",
		KeycloakUsername: "admin1",
		Email:            "admin1@example.com",
		FirstName:        "Original",
	}
	db.Create(admin)

	admin.FirstName = "Updated"
	err := repo.Update(ctx, admin)
	assert.NoError(t, err)

	var updated domain.Admin
	db.First(&updated, admin.ID)
	assert.Equal(t, "Updated", updated.FirstName)
}

func TestAdminRepository_Delete(t *testing.T) {
	db, cleanup := SetupTestDB()
	defer cleanup()
	repo := repository.NewAdminRepository(db)
	ctx := context.Background()

	admin := &domain.Admin{
		KeycloakID:       "keycloak-1",
		KeycloakUsername: "admin1",
		Email:            "admin1@example.com",
	}
	db.Create(admin)
	adminID := fmt.Sprintf("%d", admin.ID)

	err := repo.Delete(ctx, adminID)
	assert.NoError(t, err)

	var count int64
	db.Model(&domain.Admin{}).Where("id = ?", admin.ID).Count(&count)
	assert.Equal(t, int64(0), count)
}
