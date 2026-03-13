package domain

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Response gin.H

// Admin represents an administrative user of the system.
type Admin struct {
	gorm.Model
	KeycloakID       string     `json:"keycloak_id" gorm:"unique;not null"`
	KeycloakUsername string     `json:"keycloak_username" gorm:"unique;not null"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	Email            string     `json:"email" gorm:"unique;not null"`
	PhoneNumber      string     `json:"phone_number"`
	Status           UserStatus `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
}
