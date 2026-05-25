.PHONY: docs

NAME = "pixpayment-go"

include .env


install:
	@echo "installing swaggo..."
	@go install github.com/swaggo/swag@latest
	@echo "installing air (hot reaload)..."
	@go install github.com/air-verse/air@latest
	@echo "downloading project dependencies..."
	@go mod tidy

watch:
	@air

compile:
	env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o $(PWD)/build/$(name)  .

.PHONY: compress
compress:
	@upx $(PWD)/build/$(name)

.PHONY: build
build: compile compress


.PHONY: test
test: clean
	@echo "running tests"
	go test -v ./... -coverprofile=coverage.out
	go tool cover -func coverage.out


coverage:
	@echo "run go tool coverage"
	go tool cover -html=coverage.out


.PHONY: clean
clean:
	@echo "cleaning releases"
	@GOOS=linux go clean -i -x ./...
	@rm -rf build/


open-swagger:
	open http://localhost:8080/swagger/index.html

open-jaeger:
	open http://localhost:16686/search

docs:
	@swag init --parseDependency
