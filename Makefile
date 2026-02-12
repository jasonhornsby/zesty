.PHONY: swag build test

swag:
	go run github.com/swaggo/swag/cmd/swag@latest init -g internal/api/docs.go -o docs --parseDependency --parseInternal

build:
	go build ./...

test:
	go test ./...
