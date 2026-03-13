package db

import (
	"fmt"
	"log"

	"github.com/timid-zy/dispatch-management-service/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(env *domain.EnvironmentVariables) (*gorm.DB, error) {
	connString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		env.DB_HOST, env.DB_PORT, env.DB_USER, env.DB_PASSWORD, env.DB_NAME, env.DB_SSL_MODE)

	db, err := gorm.Open(postgres.Open(connString), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %v", err)
	}

	log.Println("Successfully connected to the database")

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %v", err)
	}

	return db, nil
}

func runMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(&domain.Admin{})
	if err != nil {
		return fmt.Errorf("migration failed: %v", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}
