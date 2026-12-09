GO ?= go
PREFIX ?= /usr/local
GOLANGCI_LINT ?= golangci-lint
SHELLCHECK ?= shellcheck

BIN = lima-driver-ac
ARCHES = amd64 arm64
OUT = _output

.PHONY: all build install test lint clean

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

lint:
	GOOS=darwin $(GOLANGCI_LINT) run ./...
	$(SHELLCHECK) pkg/driver/ac/boot.Linux/*.sh

clean:
	rm -rf $(OUT)
