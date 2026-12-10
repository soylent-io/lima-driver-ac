// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/lima-vm/lima/v2/pkg/downloader"
	"github.com/opencontainers/go-digest"
)

// The guest kernel released from this repository (kernel/, .github/workflows/kernel.yml),
// with CONFIG_INET_DIAG for Lima's port forwarding; Kata's kernel that container installs
// lacks it. Bumped by hand with its digests.
const kernelRelease = "6.18.67-ac.1"

var kernelDigests = map[string]digest.Digest{
	"arm64":  "sha256:f80ea039e7395abe8f4f2862b17bb6585bedf046376491e2deea7ca40ad36a18",
	"x86_64": "sha256:3c011c0bc40aea55b974abaae7f284e46212d5e17aa3252eb83fb6ef22a5d4bd",
}

// kernelAsset returns the release archive's URL and digest, and the kernel's name in it, for
// goarch: Virtualization.framework boots the uncompressed image on arm64, the bzImage on x86_64.
func kernelAsset(goarch string) (url string, d digest.Digest, member string, err error) {
	var arch, image string
	switch goarch {
	case "arm64":
		arch, image = "arm64", "vmlinux"
	case "amd64":
		arch, image = "x86_64", "vmlinuz"
	default:
		return "", "", "", fmt.Errorf("no guest kernel for %s", goarch)
	}
	url = fmt.Sprintf("https://github.com/soylent-io/lima-driver-ac/releases/download/kernel-%[1]s/kernel-%[1]s-%[2]s.tar.zst",
		kernelRelease, arch)
	return url, kernelDigests[arch], image + "-" + kernelRelease, nil
}

// defaultKernel returns the path of the guest kernel for goarch, downloading and extracting
// it into cacheDir/kernel/<release> once.
func defaultKernel(ctx context.Context, cacheDir, goarch string) (string, error) {
	url, d, member, err := kernelAsset(goarch)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cacheDir, "kernel", kernelRelease)
	path := filepath.Join(dir, member)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	archive := filepath.Join(dir, filepath.Base(url))
	// Download skips digest validation for an existing local file: never reuse one.
	_ = os.Remove(archive)
	if _, err := downloader.Download(ctx, archive, url,
		downloader.WithExpectedDigest(d), downloader.WithDecompress(false),
		downloader.WithDescription("guest kernel "+kernelRelease)); err != nil {
		return "", fmt.Errorf("downloading the guest kernel: %w", err)
	}
	tmp, err := os.MkdirTemp(dir, "extract-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	// macOS's tar (libarchive) reads zstd.
	if out, err := exec.CommandContext(ctx, "/usr/bin/tar", "-xf", archive, "-C", tmp, member).CombinedOutput(); err != nil {
		return "", fmt.Errorf("extracting %s from %s: %w: %s", member, archive, err, out)
	}
	if err := os.Rename(filepath.Join(tmp, member), path); err != nil {
		return "", err
	}
	_ = os.Remove(archive)
	return path, nil
}

// kernelCacheDir is where defaultKernel keeps kernels.
func kernelCacheDir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "lima-driver-ac"), nil
}

// kernelFromContainer in vmOpts.ac.kernel keeps container's default kernel.
const kernelFromContainer = "container"

// resolveKernel returns the kernel for `container create --kernel`, or "" for container's
// default: vmOpts.ac.kernel unset means this repository's guest kernel.
func resolveKernel(ctx context.Context, kernel string) (string, error) {
	switch kernel {
	case kernelFromContainer:
		return "", nil
	case "":
		cacheDir, err := kernelCacheDir()
		if err != nil {
			return "", err
		}
		return defaultKernel(ctx, cacheDir, runtime.GOARCH)
	}
	return kernel, nil
}
