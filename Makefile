GO ?= go
PREFIX ?= /usr/local
GOLANGCI_LINT ?= golangci-lint
SHELLCHECK ?= shellcheck

BIN = lima-driver-ac

# Images are built with Buildah on a Linux host over SSH (not acola: rootless Buildah needs
# the whole subordinate UID range). IMAGES empty means all of images/.
IMAGE_HOST ?= acola-builder
IMAGE_SRC ?= .cache/lima-driver-ac/src
IMAGES ?=
ARCHES = amd64 arm64
OUT = _output

.PHONY: all build install test lint lint-go lint-sh images publish-images clean

all: build

build:
	@for a in $(ARCHES); do \
		GOOS=darwin GOARCH=$$a $(GO) build -o $(OUT)/$$a/$(BIN) ./cmd/$(BIN) || exit 1; \
	done

# Installs the host-arch binary where Lima looks for external drivers.
install: build
	install -d $(DESTDIR)$(PREFIX)/libexec/lima
	install -m 755 $(OUT)/$$($(GO) env GOARCH)/$(BIN) $(DESTDIR)$(PREFIX)/libexec/lima/$(BIN)

test:
	GOOS=darwin $(GO) test ./...

lint: lint-go lint-sh

lint-go:
	GOOS=darwin $(GOLANGCI_LINT) run ./...

lint-sh:
	$(SHELLCHECK) pkg/driver/ac/boot.Linux/*.sh

images:
	ssh $(IMAGE_HOST) mkdir -p $(IMAGE_SRC)
	rsync -a --delete images hack $(IMAGE_HOST):$(IMAGE_SRC)/
	ssh $(IMAGE_HOST) 'cd $(IMAGE_SRC) && hack/build-images.sh $(IMAGES)'
	mkdir -p dist/images
	rsync -a $(IMAGE_HOST):$(IMAGE_SRC)/dist/images/ dist/images/

# Pushes the archives from the build host; `skopeo login` there first.
publish-images:
	ssh $(IMAGE_HOST) 'cd $(IMAGE_SRC) && hack/publish-images.sh $(IMAGES)'

clean:
	rm -rf $(OUT) dist
