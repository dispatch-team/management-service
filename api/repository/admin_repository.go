package repository

import (
	"context"

	"github.com/timid-zy/dispatch-management-service/domain"
	"gorm.io/gorm"
)

type AdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) domain.AdminRepository {
	return &AdminRepository{db}
}

func (r *AdminRepository) Create(ctx context.Context, admin *domain.Admin) error {
	if err := r.db.WithContext(ctx).Create(admin).Error; err != nil {
		return domain.NewInternalError("unable to create admin", err)
	}
	return nil
}

func (r *AdminRepository) GetByID(ctx context.Context, id string) (*domain.Admin, error) {
	var admin domain.Admin
	if err := r.db.WithContext(ctx).First(&admin, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewNotFoundError("admin not found")
		}
		return nil, domain.NewInternalError("unable to get admin by id", err)
	}
	return &admin, nil
}

func (r *AdminRepository) GetByKeycloakID(ctx context.Context, keycloakID string) (*domain.Admin, error) {
	var admin domain.Admin
	if err := r.db.WithContext(ctx).First(&admin, "keycloak_id = ?", keycloakID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewNotFoundError("admin not found")
		}
		return nil, domain.NewInternalError("unable to get admin by keycloak id", err)
	}
	return &admin, nil
}

func (r *AdminRepository) GetByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	var admin domain.Admin
	if err := r.db.WithContext(ctx).First(&admin, "email = ?", email).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewNotFoundError("admin not found")
		}
		return nil, domain.NewInternalError("unable to get admin by email", err)
	}
	return &admin, nil
}

func (r *AdminRepository) Update(ctx context.Context, admin *domain.Admin) error {
	if err := r.db.WithContext(ctx).Save(admin).Error; err != nil {
		return domain.NewInternalError("unable to update admin", err)
	}
	return nil
}

func (r *AdminRepository) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Admin{}, "id = ?", id).Error; err != nil {
		return domain.NewInternalError("unable to delete admin", err)
	}
	return nil
}
