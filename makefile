.PHONY: install lint test run

install:
	go mod tidy
	go mod vendor

lint:
	golangci-lint run ./...

test:
	go test -cover ./...

run:
	go run ./cmd/main.go
