BINARY_SERVER = server
BINARY_CLIENT = client

SERVER_PKG = ./cmd/server
CLIENT_PKG = ./cmd/client

GOFLAGS = -trimpath -ldflags="-s -w"

.PHONY: all server client static clean deps cross

all: server client

server:
	go build $(GOFLAGS) -o $(BINARY_SERVER) $(SERVER_PKG)

client:
	go build $(GOFLAGS) -o $(BINARY_CLIENT) $(CLIENT_PKG)

static:
	CGO_ENABLED=0 go build $(GOFLAGS) -o $(BINARY_CLIENT)_static $(CLIENT_PKG)

cross-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build $(GOFLAGS) -o $(BINARY_CLIENT)_arm64 $(CLIENT_PKG)

cross-386:
	CGO_ENABLED=0 GOOS=linux GOARCH=386 go build $(GOFLAGS) -o $(BINARY_CLIENT)_386 $(CLIENT_PKG)

cross-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(GOFLAGS) -o $(BINARY_CLIENT).exe $(CLIENT_PKG)

cross-windows-386:
	CGO_ENABLED=0 GOOS=windows GOARCH=386 go build $(GOFLAGS) -o $(BINARY_CLIENT)_386.exe $(CLIENT_PKG)

deps:
	go mod tidy
	go mod vendor

clean:
	rm -f $(BINARY_SERVER) $(BINARY_CLIENT) $(BINARY_CLIENT)_static $(BINARY_CLIENT)_arm64 $(BINARY_CLIENT)_386 $(BINARY_CLIENT).exe $(BINARY_CLIENT)_386.exe
