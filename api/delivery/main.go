package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/timid-zy/dispatch-management-service/delivery/env"
	"github.com/timid-zy/dispatch-management-service/delivery/routers"
	"github.com/timid-zy/dispatch-management-service/infrastructure/db"
	"github.com/timid-zy/dispatch-management-service/infrastructure/keycloak"
	"github.com/timid-zy/dispatch-management-service/repository"
	"github.com/timid-zy/dispatch-management-service/usecase"
)

func main() {
	if err := env.LoadEnvironmentVariables(".env"); err != nil {
		log.Fatalf("Failed to load environment variables: %v", err)
	}

	db, err := db.ConnectDB(&env.ENV)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	// services
	keycloakService, err := keycloak.NewKeycloakService(&env.ENV)
	if err != nil {
		log.Fatalf("Failed to create keycloak service: %v", err)
	}

	// repositories
	adminRepo := repository.NewAdminRepository(db)

	// usecases
	adminUsecase := usecase.NewAdminUsecase(adminRepo, keycloakService, &env.ENV)

	app := gin.Default()
	routers.SetupRoutes(app, &env.ENV, keycloakService, adminUsecase)
	log.Printf("Starting server on port %d", env.ENV.PORT)
	log.Fatal(app.Run(fmt.Sprintf(":%d", env.ENV.PORT)))
}
