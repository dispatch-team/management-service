.PHONY: run fresh test test-controller test-grpc-handler test-middleware test-usecase test-repository coverage

run:
	cd api && go run delivery/main.go

fresh:
	cd api && fresh

test:
	cd api && go test ./tests/...

test-controller:
	cd api && go test -coverprofile=cover.out -coverpkg=./delivery/controllers ./tests/delivery/controllers/...

test-grpc-handler:
	cd api && go test -coverprofile=cover.out -coverpkg=./delivery/grpc ./tests/delivery/grpc/...

test-middleware:
	cd api && go test -coverprofile=cover.out -coverpkg=./infrastructure/middleware ./tests/infrastructure/middleware/...

test-usecase:
	cd api && go test -coverprofile=cover.out -coverpkg=./usecase ./tests/usecase/...

test-repository:
	cd api && go test -coverprofile=cover.out -coverpkg=./repository ./tests/repository/...

coverage:
	cd api && go tool cover -html=cover.out -o coverage.html
