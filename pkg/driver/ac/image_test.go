// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

func image(arch limatype.Arch, location string) limatype.Image {
	return limatype.Image{File: limatype.File{Location: location, Arch: arch}}
}

func TestOCIRef(t *testing.T) {
	images := []limatype.Image{
		image(limatype.AARCH64, "oci://example.com/lima/ubuntu:24.04-arm64"),
		image(limatype.X8664, "oci://local/lima-ubuntu:24.04"),
	}
	ref, err := ociRef(images, limatype.X8664)
	if err != nil || ref != "local/lima-ubuntu:24.04" {
		t.Fatalf("x86_64: got %q, %v", ref, err)
	}
	ref, err = ociRef(images, limatype.AARCH64)
	if err != nil || ref != "example.com/lima/ubuntu:24.04-arm64" {
		t.Fatalf("aarch64: got %q, %v", ref, err)
	}
	if _, err := ociRef(images, limatype.RISCV64); err == nil {
		t.Fatal("riscv64: want an error for a missing arch")
	}
}

func TestOCIRefSkipsBaseImages(t *testing.T) {
	// A base template's disk images may come before the template's own reference.
	images := []limatype.Image{
		image(limatype.X8664, "https://cloud-images.ubuntu.com/x.img"),
		image(limatype.X8664, "oci://ghcr.io/x/ubuntu:26.04"),
	}
	if ref, err := ociRef(images, limatype.X8664); err != nil || ref != "ghcr.io/x/ubuntu:26.04" {
		t.Fatalf("got %q, %v", ref, err)
	}
}

func TestOCIRefRejectsOtherLocations(t *testing.T) {
	for _, loc := range []string{
		"https://example.com/rootfs.tar.gz",
		"/tmp/rootfs.tar",
		"oci://",
	} {
		_, err := ociRef([]limatype.Image{image(limatype.X8664, loc)}, limatype.X8664)
		if err == nil || !strings.Contains(err.Error(), "oci://") {
			t.Errorf("%q: want an error naming oci://, got %v", loc, err)
		}
	}
}

func TestWriteImagePlaceholder(t *testing.T) {
	dir := t.TempDir()
	if err := writeImagePlaceholder(dir, "local/x:1"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "image"))
	if err != nil || string(b) != "oci://local/x:1\n" {
		t.Fatalf("got %q, %v", b, err)
	}
	// An existing file is kept.
	if err := writeImagePlaceholder(dir, "local/y:2"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "image")); string(b) != "oci://local/x:1\n" {
		t.Fatalf("overwritten: %q", b)
	}
}

func TestCreateArgs(t *testing.T) {
	args := createArgs("lima-x", "local/img:1", 2, 2048, acOpts{}, nil)
	want := []string{
		"create", "--name", "lima-x", "--cpus", "2", "--memory", "2048M",
		"--entrypoint", "/sbin/init",
		"--cap-add", "ALL", "--masked-path", "NONE", "--read-only-path", "NONE",
		"local/img:1",
	}
	if !slices.Equal(args, want) {
		t.Fatalf("got %q\nwant %q", args, want)
	}
	args = createArgs("lima-x", "local/img:1", 2, 2048, acOpts{Kernel: "/k/vmlinuz"}, nil)
	if i := slices.Index(args, "--kernel"); i < 0 || args[i+1] != "/k/vmlinuz" || args[len(args)-1] != "local/img:1" {
		t.Fatalf("kernel: got %q", args)
	}
}

func TestValidateRequiresOCI(t *testing.T) {
	arch := limatype.NewArch(runtime.GOARCH)
	cfg := &limatype.LimaYAML{Arch: &arch, Images: []limatype.Image{image(arch, "https://example.com/rootfs.tar")}}
	if err := ValidateContainerDriverConfig(cfg, vmType, []limatype.MountType{limatype.VIRTIOFS}); err == nil {
		t.Fatal("want an error for a tarball location")
	}
	cfg.Images = []limatype.Image{image(arch, "oci://local/lima-ubuntu:24.04")}
	if err := ValidateContainerDriverConfig(cfg, vmType, []limatype.MountType{limatype.VIRTIOFS}); err != nil {
		t.Fatal(err)
	}
}
