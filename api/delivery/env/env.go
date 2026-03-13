package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/timid-zy/dispatch-management-service/domain"
)

var ENV domain.EnvironmentVariables

func LoadEnvironmentVariables(filename string) error {
	if filename != "" {
		err := godotenv.Load(filename)
		if err != nil {
			return fmt.Errorf("error loading .env file: %w", err)
		}
	}

	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		port = 8080
	}
	ENV.PORT = port

	grpcPort, err := strconv.Atoi(os.Getenv("GRPC_PORT"))
	if err != nil {
		grpcPort = 50051
	}
	ENV.GRPC_PORT = grpcPort

	ENV.ROUTE_PREFIX = os.Getenv("ROUTE_PREFIX")
	ENV.DB_HOST = os.Getenv("DB_HOST")
	ENV.DB_PORT = os.Getenv("DB_PORT")
	ENV.DB_USER = os.Getenv("DB_USER")
	ENV.DB_PASSWORD = os.Getenv("DB_PASSWORD")
	ENV.DB_NAME = os.Getenv("DB_NAME")
	ENV.DB_SSL_MODE = os.Getenv("DB_SSL_MODE")
	ENV.KEYCLOAK_HOST = os.Getenv("KEYCLOAK_HOST")
	ENV.KEYCLOAK_REALM = os.Getenv("KEYCLOAK_REALM")
	ENV.KEYCLOAK_CLIENT_ID = os.Getenv("KEYCLOAK_CLIENT_ID")
	ENV.KEYCLOAK_CLIENT_SECRET = os.Getenv("KEYCLOAK_CLIENT_SECRET")
	ENV.KEYCLOAK_ADMIN_USERNAME = os.Getenv("KEYCLOAK_ADMIN_USERNAME")
	ENV.KEYCLOAK_ADMIN_PASSWORD = os.Getenv("KEYCLOAK_ADMIN_PASSWORD")

	if ENV.DB_HOST == "" || ENV.KEYCLOAK_HOST == "" {
		return fmt.Errorf("missing required environment variables")
	}

	return nil
}
