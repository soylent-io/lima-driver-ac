GO ?= go
PREFIX ?= /usr/local
GOLANGCI_LINT ?= golangci-lint
SHELLCHECK ?= shellcheck

BIN = lima-driver-ac
# VERSION and ARCH: set them on the command line; an environment variable of the same name is ignored.
VERSION = $(shell git describe --tags --match 'v*' --dirty --always 2>/dev/null)
LDFLAGS = -s -w -X main.version=$(VERSION)
# Where Lima looks for drivers below PREFIX: libexec/lima, or lib/lima for Homebrew.
DRIVERDIR ?= libexec/lima

# Images are built with Buildah on a Linux host over SSH: IMAGE_HOST, no default. Rootless
# Buildah needs the whole subordinate UID range. IMAGES empty means all of images/.
IMAGE_HOST ?=
IMAGE_SRC ?= .cache/lima-driver-ac/src
IMAGES ?=
ARCHES = amd64 arm64
ARCH = $(shell $(GO) env GOARCH)
OUT = _output

.PHONY: all build install install-files dist test test-templates lint lint-go lint-sh images publish-images image-host clean

all: build

build:
	@for a in $(ARCHES); do \
		GOOS=darwin GOARCH=$$a $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o $(OUT)/$$a/$(BIN) ./cmd/$(BIN) || exit 1; \
	done

# Installs the ARCH binary where Lima looks for external drivers, and the templates where
# `template:ac` finds them.
install: build
	$(MAKE) --no-print-directory install-files

install-files:
	install -d $(DESTDIR)$(PREFIX)/$(DRIVERDIR) $(DESTDIR)$(PREFIX)/share/lima/templates
	install -m 755 $(OUT)/$(ARCH)/$(BIN) $(DESTDIR)$(PREFIX)/$(DRIVERDIR)/$(BIN)
	install -m 644 templates/*.yaml $(DESTDIR)$(PREFIX)/share/lima/templates/

# dist/release: one tarball per arch, laid out below a PREFIX, and SHA256SUMS. Files only:
# directory entries would reset the owner and mode of an existing PREFIX/share on extraction.
dist: build
	@[ -n "$(VERSION)" ] || { echo "dist: VERSION is empty (no git; set VERSION=)" >&2; exit 1; }
	rm -rf dist/release
	@for a in $(ARCHES); do \
		r=dist/release/$(BIN)-$(VERSION)-darwin-$$a; \
		$(MAKE) --no-print-directory install-files DESTDIR=$$r PREFIX= ARCH=$$a DRIVERDIR=libexec/lima || exit 1; \
		install -d $$r/share/doc/$(BIN) && install -m 644 README.md LICENSE docs/ac.md $$r/share/doc/$(BIN)/; \
		tar -C $$r -czf $$r.tar.gz --uid 0 --gid 0 $$(cd $$r && find libexec share -type f) || exit 1; \
		rm -rf $$r; \
	done
	cd dist/release && shasum -a 256 *.tar.gz > SHA256SUMS

test:
	GOOS=darwin $(GO) test ./...

# Lima's template tests against the ac templates; boots instances (see hack/test-templates.sh).
test-templates:
	$(MAKE) --no-print-directory build ARCHES=$(ARCH)
	ARCH=$(ARCH) hack/test-templates.sh $(TEMPLATES)

lint: lint-go lint-sh

lint-go:
	GOOS=darwin $(GOLANGCI_LINT) run ./...

lint-sh:
	$(SHELLCHECK) pkg/driver/ac/boot.Linux/*.sh pkg/driver/ac/cidata-override/*/*.sh hack/*.sh kernel/build.sh

image-host:
	@[ -n "$(IMAGE_HOST)" ] || { echo "set IMAGE_HOST=<Linux host with Buildah>" >&2; exit 1; }

images: image-host
	ssh $(IMAGE_HOST) mkdir -p $(IMAGE_SRC)
	rsync -a --delete images hack $(IMAGE_HOST):$(IMAGE_SRC)/
	ssh $(IMAGE_HOST) 'cd $(IMAGE_SRC) && hack/build-images.sh $(IMAGES)'
	mkdir -p dist/images
	rsync -a $(IMAGE_HOST):$(IMAGE_SRC)/dist/images/ dist/images/

# Pushes the archives from the build host; `skopeo login` there first.
publish-images: image-host
	ssh $(IMAGE_HOST) 'cd $(IMAGE_SRC) && hack/publish-images.sh $(IMAGES)'

clean:
	rm -rf $(OUT) dist
