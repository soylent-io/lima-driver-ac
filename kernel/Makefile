# Copyright © 2025-2026 Apple Inc. and the Containerization project authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#   https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

KSOURCE ?= https://cdn.kernel.org/pub/linux/kernel/v6.x/linux-6.18.67.tar.xz
# From kernel.org's signed sha256sums.asc; bump with KSOURCE.
KSOURCE_SHA256 ?= 5101aecb9198c8153f6915b5f5186333b8e5f01b7f19ae465f39c14dc3a0a54c
KIMAGE ?= kernel-build:0.1
MAKEFILE_DIR := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
TARGET_ARCH ?=

# Resolve the effective target arch (TARGET_ARCH override, else host).
EFFECTIVE_ARCH := $(if $(TARGET_ARCH),$(TARGET_ARCH),$(shell uname -m))
ifneq (,$(filter $(EFFECTIVE_ARCH),aarch64))
EFFECTIVE_ARCH := arm64
endif
ifneq (,$(filter $(EFFECTIVE_ARCH),amd64))
EFFECTIVE_ARCH := x86_64
endif

# Compressed (vmlinuz) for x86_64 bzImage; uncompressed (vmlinux) for arm64 Image.
ifeq ($(EFFECTIVE_ARCH),x86_64)
KERNEL_OUTPUT := vmlinuz-x86_64
else
KERNEL_OUTPUT := vmlinux-arm64
endif

BIN_DIR := $(abspath $(MAKEFILE_DIR)/../_output/kernel)

.DEFAULT_GOAL := all

.PHONY: all
all:
	$(MAKE) -f $(lastword $(MAKEFILE_LIST)) kernel-build-image
	$(MAKE) -f $(lastword $(MAKEFILE_LIST)) kernel-build
	$(MAKE) -f $(lastword $(MAKEFILE_LIST)) kernel-install

# LINUX_RUNNER is docker (default) or container (apple/container). LOCALVERSION is the
# kernel release suffix; .github/workflows/kernel.yml sets -ac.<n>.
LINUX_RUNNER ?= docker
LOCALVERSION ?= -ac-dev

.PHONY: kernel-build-image
kernel-build-image:
	$(LINUX_RUNNER) build $(MAKEFILE_DIR)/image -f $(MAKEFILE_DIR)/image/Dockerfile -t ${KIMAGE}

.PHONY: kernel-build
kernel-build:
ifeq (,$(wildcard $(MAKEFILE_DIR)/source.tar.xz))
	curl -fSsL -o $(MAKEFILE_DIR)/source.tar.xz.tmp ${KSOURCE} && mv $(MAKEFILE_DIR)/source.tar.xz.tmp $(MAKEFILE_DIR)/source.tar.xz
endif
	echo "$(KSOURCE_SHA256)  $(MAKEFILE_DIR)/source.tar.xz" | shasum -a 256 -c - \
		|| { echo "source.tar.xz is not $(KSOURCE) (an older one? remove it)" >&2; exit 1; }
	$(LINUX_RUNNER) run --rm \
		$(if $(filter container,$(LINUX_RUNNER)),--cpus 8 --memory 16g,) \
		-v $(MAKEFILE_DIR):/kernel \
		--env LOCALVERSION=$(LOCALVERSION) \
		--env TARGET_ARCH=$(EFFECTIVE_ARCH) \
		$(if $(filter container,$(LINUX_RUNNER)),--cwd,-w) /kernel \
		${KIMAGE} \
		/bin/bash -c "./build.sh"

.PHONY: kernel-install
kernel-install:
	@mkdir -p $(BIN_DIR)
	@cp -L $(MAKEFILE_DIR)/$(KERNEL_OUTPUT) $(BIN_DIR)/$(KERNEL_OUTPUT)
	@echo "Installed $(KERNEL_OUTPUT) -> $(BIN_DIR)/$(KERNEL_OUTPUT)"

