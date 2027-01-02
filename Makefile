.PHONY: test fuzz build cross dist notes formula apt clean

VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -s -w -X syncmkv/internal/batch.Version=$(VERSION)
PLATFORMS := linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64 windows-arm64

# These use $* from the cross-% and dist-% rules, for example "linux-amd64".
OS = $(word 1,$(subst -, ,$*))
ARCH = $(word 2,$(subst -, ,$*))
PKG = syncmkv_$(VERSION)_$(OS)_$(ARCH)
EXE = $(if $(filter windows,$(OS)),.exe)

# Debian and Homebrew versions have no "v" prefix.
# In a Debian version, "~" sorts before the release, so 1.3.0~rc1 is older than 1.3.0.
PLAINVER = $(VERSION:v%=%)
DEBVER = $(subst -,~,$(PLAINVER))
DEB = syncmkv_$(DEBVER)_$(ARCH)

test:
	go test ./...

# fuzz runs each fuzz target for FUZZTIME. Go fuzzes one target at a time.
FUZZTIME ?= 30s
FUZZ_TARGETS := FuzzFromPath FuzzWildPath FuzzSame
fuzz:
	$(foreach f,$(FUZZ_TARGETS),go test ./internal/name/ -run='^$$' -fuzz='^$(f)$$' -fuzztime=$(FUZZTIME) &&) true

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/syncmkv ./cmd/syncmkv

# cross builds each platform into bin/<package>/.
cross: $(addprefix cross-,$(PLATFORMS))

# dist puts each package in an archive in bin/dist/, with the Debian packages and checksums.txt.
dist: $(addprefix dist-,$(PLATFORMS)) deb-linux-amd64 deb-linux-arm64
	cd bin/dist && sha256sum syncmkv_* > checksums.txt

# notes writes the CHANGELOG.md section for VERSION to bin/notes.md, and fails when it is empty.
# A prerelease with no section of its own uses the Unreleased section.
SECTION = awk -v want='[$(1)]' '/^\#\# /{ if (on) exit; on = ($$2 == want); next } on' CHANGELOG.md
notes:
	mkdir -p bin
	$(call SECTION,$(PLAINVER)) > bin/notes.md
	$(if $(findstring -,$(VERSION)),grep -q '[^[:space:]]' bin/notes.md || $(call SECTION,Unreleased) > bin/notes.md)
	grep -q '[^[:space:]]' bin/notes.md || { echo "CHANGELOG.md has no notes for $(VERSION)" >&2; exit 1; }

# formula writes the Homebrew formula for VERSION to bin/syncmkv.rb.
# It reads the archive hashes from bin/dist/checksums.txt.
formula:
	sed -e '1d' -e 's/@VERSION@/$(PLAINVER)/g' -e 's/@TAG@/$(VERSION)/g' \
		$(foreach p,darwin_amd64 darwin_arm64 linux_amd64 linux_arm64,-e "s/@SHA_$(p)@/$$(grep '_$(p)\.tar\.gz$$' bin/dist/checksums.txt | cut -d' ' -f1)/") \
		packaging/homebrew/syncmkv.rb > bin/syncmkv.rb
	! grep -n 'sha256 ""' bin/syncmkv.rb

# apt writes a signed flat APT repository to bin/apt/ from the .deb files in bin/dist/.
# APT_KEY is the ID of the GPG key that signs it. syncmkv.gpg is the public key for users.
apt:
	$(if $(APT_KEY),,$(error Set APT_KEY to the GPG key ID))
	rm -rf bin/apt
	mkdir -p bin/apt
	cp bin/dist/*.deb bin/apt/
	cd bin/apt && apt-ftparchive packages . > Packages && gzip -9kn Packages
	cd bin/apt && apt-ftparchive -o APT::FTPArchive::Release::Origin=syncmkv -o APT::FTPArchive::Release::Label=syncmkv release . > ../Release.tmp
	mv bin/Release.tmp bin/apt/Release
	gpg --batch --yes --local-user $(APT_KEY) --clearsign --output bin/apt/InRelease bin/apt/Release
	gpg --batch --yes --local-user $(APT_KEY) --armor --detach-sign --output bin/apt/Release.gpg bin/apt/Release
	gpg --batch --yes --export --output bin/apt/syncmkv.gpg $(APT_KEY)

cross-%:
	CGO_ENABLED=0 GOOS=$(OS) GOARCH=$(ARCH) go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(PKG)/syncmkv$(EXE) ./cmd/syncmkv
	cp README.md LICENSE CHANGELOG.md bin/$(PKG)/

# The files go at the archive root. The winget manifest uses the path syncmkv.exe in the zip.
dist-%: cross-%
	mkdir -p bin/dist
	$(if $(filter windows,$(OS)),cd bin/$(PKG) && zip -q ../dist/$(PKG).zip syncmkv.exe README.md LICENSE CHANGELOG.md,tar -C bin/$(PKG) -czf bin/dist/$(PKG).tar.gz syncmkv README.md LICENSE CHANGELOG.md)

# deb-% builds a Debian package in bin/dist/, for example deb-linux-amd64.
# It sets the file modes in a temporary folder, because chmod has no effect on a Windows drive in WSL.
deb-%: cross-%
	rm -rf bin/deb/$(DEB)
	mkdir -p bin/deb/$(DEB)/DEBIAN bin/deb/$(DEB)/usr/bin bin/deb/$(DEB)/usr/share/doc/syncmkv bin/dist
	install -m 0755 bin/$(PKG)/syncmkv bin/deb/$(DEB)/usr/bin/syncmkv
	install -m 0644 README.md bin/deb/$(DEB)/usr/share/doc/syncmkv/README.md
	install -m 0644 LICENSE bin/deb/$(DEB)/usr/share/doc/syncmkv/copyright
	gzip -9n < CHANGELOG.md > bin/deb/$(DEB)/usr/share/doc/syncmkv/changelog.gz
	printf '%s\n' \
		'Package: syncmkv' \
		'Version: $(DEBVER)' \
		'Architecture: $(ARCH)' \
		'Maintainer: IDisposable <IDisposable@users.noreply.github.com>' \
		'Section: video' \
		'Priority: optional' \
		'Homepage: https://github.com/IDisposable/syncmkv' \
		'Description: set the Matroska segment title of MKV files' \
		' syncmkv sets the segment title of MKV files from their tags,' \
		' or from the folder name and the file name.' \
		> bin/deb/$(DEB)/DEBIAN/control
	tmp=$$(mktemp -d) && trap 'rm -rf "$$tmp"' EXIT && \
		cp -R bin/deb/$(DEB)/. "$$tmp" && \
		chmod -R u=rw,go=r,a+X "$$tmp" && \
		chmod 0755 "$$tmp/usr/bin/syncmkv" && \
		dpkg-deb --build --root-owner-group "$$tmp" bin/dist/$(DEB).deb

clean:
	rm -rf bin
