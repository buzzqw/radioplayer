APP := radioplayer
PKG := ./cmd/radioplayer
# Versione: ultimo tag vX.Y.Z (con suffisso -N-gSHA se ci sono commit successivi).
VERSION ?= $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude '*-python' 2>/dev/null | sed 's/^v//')
ifeq ($(VERSION),)
VERSION := dev
endif
LDFLAGS := -s -w -X github.com/buzzqw/radioplayer/internal/models.Version=$(VERSION)

.PHONY: hooks version all all-arm64 test build-linux build-linux-arm64 build-windows build-freebsd build-freebsd-arm64 clean

all: build-linux build-windows build-freebsd build-linux-arm64 build-freebsd-arm64

hooks:
	git config core.hooksPath .githooks
	git config push.followTags true
	@echo "Hook attivati: ogni commit crea un tag di versione (.githooks/post-commit)"

version:
	@echo $(VERSION)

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
