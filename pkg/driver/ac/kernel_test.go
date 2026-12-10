// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"strings"
	"testing"
)

func TestKernelAsset(t *testing.T) {
	for goarch, want := range map[string]struct{ suffix, member string }{
		"arm64": {"-arm64.tar.zst", "vmlinux-" + kernelRelease},
		"amd64": {"-x86_64.tar.zst", "vmlinuz-" + kernelRelease},
	} {
		url, d, member, err := kernelAsset(goarch)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(url, want.suffix) || !strings.Contains(url, "/kernel-"+kernelRelease+"/") {
			t.Errorf("%s: url %q", goarch, url)
		}
		if member != want.member {
			t.Errorf("%s: member %q, want %q", goarch, member, want.member)
		}
		if err := d.Validate(); err != nil {
			t.Errorf("%s: digest %q: %v", goarch, d, err)
		}
	}
	if _, _, _, err := kernelAsset("riscv64"); err == nil {
		t.Error("want an error for riscv64")
	}
}

func TestResolveKernelPath(t *testing.T) {
	if k, err := resolveKernel(t.Context(), kernelFromContainer, "arm64"); err != nil || k != "" {
		t.Errorf("container: %q, %v", k, err)
	}
	if k, err := resolveKernel(t.Context(), "/k/vmlinuz", "arm64"); err != nil || k != "/k/vmlinuz" {
		t.Errorf("path: %q, %v", k, err)
	}
}
