APP := radioplayer
PKG := ./cmd/radioplayer
# Versione: ultimo tag vX.Y.Z (con suffisso -N-gSHA se ci sono commit successivi).
VERSION ?= $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude '*-python' 2>/dev/null | sed 's/^v//')
ifeq ($(VERSION),)
VERSION := dev
endif
LDFLAGS := -s -w -X github.com/buzzqw/radioplayer/internal/models.Version=$(VERSION)

.PHONY: hooks version package-windows all all-arm64 test fmt lint cover install uninstall release build-linux build-linux-arm64 build-windows build-freebsd build-freebsd-arm64 clean

all: build-linux build-windows build-freebsd build-linux-arm64 build-freebsd-arm64

# mpv per Windows incluso nello zip di release (build pinnata + checksum).
MPV_WIN_TAG    := 2026-12-02-6a98198312
MPV_WIN_FILE   := mpv-x86_64-20261202-git-6a98198312.7z
MPV_WIN_SHA256 := 3440bc447676b28a9748728eb9efb19224175f31d0611ec089d09e46779ad0df
MPV_WIN_URL    := https://github.com/zhongfly/mpv-winbuild/releases/download/$(MPV_WIN_TAG)/$(MPV_WIN_FILE)

# Zip Windows: radioplayer.exe + mpv.exe (richiede curl, 7z e zip).
package-windows: build-windows
	mkdir -p dist/mpv-win
	curl -fsSL -o dist/mpv-win/$(MPV_WIN_FILE) $(MPV_WIN_URL)
	echo "$(MPV_WIN_SHA256)  dist/mpv-win/$(MPV_WIN_FILE)" | sha256sum -c -
	7z x -y -odist/mpv-win/ex dist/mpv-win/$(MPV_WIN_FILE) mpv.exe >/dev/null
	rm -rf dist/pkg-windows && mkdir -p dist/pkg-windows
	cp dist/$(APP)-windows-amd64.exe dist/pkg-windows/$(APP).exe
	cp dist/mpv-win/ex/mpv.exe dist/pkg-windows/mpv.exe
	cp LICENSE packaging/THIRD-PARTY-WINDOWS.txt dist/pkg-windows/
	rm -f dist/$(APP)-windows-amd64.zip
	cd dist/pkg-windows && zip -q -9 ../$(APP)-windows-amd64.zip *
	rm -rf dist/mpv-win dist/pkg-windows

hooks:
	git config core.hooksPath .githooks
	git config push.followTags true
	@echo "Hook attivati: ogni commit crea un tag di versione (.githooks/post-commit)"

version:
	@echo $(VERSION)

fmt:
	gofmt -w $$(git ls-files '*.go')

lint:
	test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	GOOS=windows go vet ./...
	GOOS=freebsd go vet ./...

test:
	go vet ./...
	GOOS=windows go vet ./...
	GOOS=freebsd go vet ./...
	go test -race -coverprofile=coverage.out ./...

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

install:
	./install.sh

uninstall:
	./install.sh --uninstall

# Crea il tag della versione e lo pubblica. Richiede un albero pulito.
release:
	@test -n "$(VERSION)" || (echo "Versione non determinata: crea prima il commit" >&2; exit 1)
	@test -z "$$(git status --porcelain)" || (echo "Albero di lavoro non pulito" >&2; exit 1)
	git tag -a "v$(VERSION)" -m "Release v$(VERSION)"
	git push origin main
	git push origin "v$(VERSION)"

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
	rm -rf dist/ coverage.out
