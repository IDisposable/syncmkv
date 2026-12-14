.PHONY: test build cross dist clean

VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -s -w -X syncmkv/internal/batch.Version=$(VERSION)
PLATFORMS := linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64 windows-arm64

# These use $* from the cross-% and dist-% rules, for example "linux-amd64".
OS = $(word 1,$(subst -, ,$*))
ARCH = $(word 2,$(subst -, ,$*))
PKG = syncmkv_$(VERSION)_$(OS)_$(ARCH)
EXE = $(if $(filter windows,$(OS)),.exe)

test:
	go test ./...

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/syncmkv ./cmd/syncmkv

# cross builds each platform into bin/<package>/.
cross: $(addprefix cross-,$(PLATFORMS))

# dist puts each package in an archive in bin/dist/, with checksums.txt.
dist: $(addprefix dist-,$(PLATFORMS))
	cd bin/dist && sha256sum syncmkv_* > checksums.txt

cross-%:
	CGO_ENABLED=0 GOOS=$(OS) GOARCH=$(ARCH) go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(PKG)/syncmkv$(EXE) ./cmd/syncmkv
	cp README.md LICENSE bin/$(PKG)/

# The files go at the archive root. The winget manifest uses the path syncmkv.exe in the zip.
dist-%: cross-%
	mkdir -p bin/dist
	$(if $(filter windows,$(OS)),cd bin/$(PKG) && zip -q ../dist/$(PKG).zip syncmkv.exe README.md LICENSE,tar -C bin/$(PKG) -czf bin/dist/$(PKG).tar.gz syncmkv README.md LICENSE)

clean:
	rm -rf bin
