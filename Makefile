BINARY_NAME ?= ime-privacy
BUILD_DIR ?= dist/local

.PHONY: lint lint-fix test build clean security ci release dry-release

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run

lint-fix:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run --fix

test:
	go test -mod=readonly ./...

build:
	go build -mod=readonly -trimpath -ldflags "-s -w" -o "$(BUILD_DIR)/$(BINARY_NAME).exe" .

clean:
ifeq ($(OS),Windows_NT)
	powershell.exe -NoProfile -Command "if (Test-Path -LiteralPath '$(BUILD_DIR)/$(BINARY_NAME).exe') { Remove-Item -LiteralPath '$(BUILD_DIR)/$(BINARY_NAME).exe' -ErrorAction Stop }"
else
	rm -f "$(BUILD_DIR)/$(BINARY_NAME).exe"
endif

security:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

ci: lint test security build

release:
	goreleaser release --clean

dry-release:
	goreleaser release --snapshot --clean
