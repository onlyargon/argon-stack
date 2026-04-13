.PHONY: build build-all clean dev

BINARY_NAME=argon-stack
NPM_BIN=npm/bin

# Build for current platform
build:
	go build -o $(NPM_BIN)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH) .

# Build for all target platforms
build-all:
	GOOS=darwin GOARCH=arm64 go build -o $(NPM_BIN)/$(BINARY_NAME)-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 go build -o $(NPM_BIN)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=linux GOARCH=amd64 go build -o $(NPM_BIN)/$(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -o $(NPM_BIN)/$(BINARY_NAME)-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build -o $(NPM_BIN)/$(BINARY_NAME)-windows-amd64.exe .

# Run directly for development
dev:
	go run .

clean:
	rm -f $(NPM_BIN)/$(BINARY_NAME)-*
