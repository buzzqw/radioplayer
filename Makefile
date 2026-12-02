APP := radioplayer
PKG := ./cmd/radioplayer
LDFLAGS := -s -w

.PHONY: all all-arm64 test build-linux build-linux-arm64 build-windows build-freebsd build-freebsd-arm64 clean

all: build-linux build-windows build-freebsd build-linux-arm64 build-freebsd-arm64

test:
	go vet ./...
	GOOS=windows go vet ./...
	GOOS=freebsd go vet ./...
	go test -race -v ./...

build-linux:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP)-linux-amd64 $(PKG)

build-linux-arm64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP)-linux-arm64 $(PKG)

build-windows:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP)-windows-amd64.exe $(PKG)

build-freebsd:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP)-freebsd-amd64 $(PKG)

build-freebsd-arm64:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=freebsd GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP)-freebsd-arm64 $(PKG)

clean:
	rm -rf dist/
