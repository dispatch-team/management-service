package domain

type EnvironmentVariables struct {
	PORT                   int
	GRPC_PORT              int
	ROUTE_PREFIX           string
	DB_HOST                string
	DB_PORT                string
	DB_USER                string
	DB_PASSWORD            string
	DB_NAME                string
	DB_SSL_MODE            string
	S3_ENDPOINT            string
	S3_ACCESS_KEY_ID       string
	S3_SECRET_ACCESS_KEY   string
	S3_BUCKET_NAME         string
	KEYCLOAK_HOST          string
	KEYCLOAK_REALM         string
	KEYCLOAK_CLIENT_ID     string
	KEYCLOAK_CLIENT_SECRET string
	KEYCLOAK_ADMIN_USERNAME string
	KEYCLOAK_ADMIN_PASSWORD string
}
