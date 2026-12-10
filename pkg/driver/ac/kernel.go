// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/lima-vm/lima/v2/pkg/downloader"
	"github.com/lima-vm/lima/v2/pkg/lockutil"
	"github.com/opencontainers/go-digest"
)

// The guest kernel released from this repository (kernel/, .github/workflows/kernel.yml),
// with CONFIG_INET_DIAG for Lima's port forwarding; Kata's kernel that container installs
// lacks it. Bumped by hand with its digests.
const kernelRelease = "6.18.67-ac.1"

// kernelAssets is the release archive per GOARCH: its arch name, the kernel in it
// (Virtualization.framework boots the uncompressed image on arm64, the bzImage on x86_64),
// and its digest.
var kernelAssets = map[string]struct {
	arch, image string
	digest      digest.Digest
}{
	"arm64": {"arm64", "vmlinux", "sha256:f80ea039e7395abe8f4f2862b17bb6585bedf046376491e2deea7ca40ad36a18"},
	"amd64": {"x86_64", "vmlinuz", "sha256:3c011c0bc40aea55b974abaae7f284e46212d5e17aa3252eb83fb6ef22a5d4bd"},
}

// kernelFromContainer in vmOpts.ac.kernel keeps container's default kernel.
const kernelFromContainer = "container"

// kernelAsset returns the release archive's URL and digest, and the kernel's name in it.
func kernelAsset(goarch string) (url string, d digest.Digest, member string, err error) {
	a, ok := kernelAssets[goarch]
	if !ok {
		return "", "", "", fmt.Errorf("no guest kernel for %s", goarch)
	}
	url = fmt.Sprintf("https://github.com/soylent-io/lima-driver-ac/releases/download/kernel-%[1]s/kernel-%[1]s-%[2]s.tar.zst",
		kernelRelease, a.arch)
	return url, a.digest, a.image + "-" + kernelRelease, nil
}

// resolveKernel returns the kernel for `container create --kernel`, or "" for container's
// default: vmOpts.ac.kernel unset means this repository's guest kernel for the host's goarch.
func resolveKernel(ctx context.Context, kernel, goarch string) (string, error) {
	switch kernel {
	case kernelFromContainer:
		return "", nil
	case "":
		ucd, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		return defaultKernel(ctx, filepath.Join(ucd, "lima-driver-ac"), goarch)
	}
	return kernel, nil
}

// defaultKernel returns the path of the guest kernel for goarch. The archive is downloaded
// into Lima's cache (digest checked, kept for `limactl prune`) and the kernel extracted once
// into cacheDir/kernel/<release>, under a lock against parallel starts.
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
	err = lockutil.WithDirLock(dir, func() error {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		res, err := downloader.Download(ctx, "", url, downloader.WithCache(),
			downloader.WithExpectedDigest(d), downloader.WithDecompress(false),
			downloader.WithDescription("guest kernel "+kernelRelease))
		if err != nil {
			return fmt.Errorf("downloading the guest kernel (vmOpts.ac.kernel: %s uses container's default): %w", kernelFromContainer, err)
		}
		// Left by an extraction that was killed.
		old, _ := filepath.Glob(filepath.Join(dir, "extract-*"))
		for _, o := range old {
			_ = os.RemoveAll(o)
		}
		tmp, err := os.MkdirTemp(dir, "extract-")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(tmp) }()
		// macOS's tar (libarchive) reads zstd.
		if out, err := exec.CommandContext(ctx, "/usr/bin/tar", "-xf", res.CachePath, "-C", tmp, member).CombinedOutput(); err != nil {
			return fmt.Errorf("extracting %s from %s: %w: %s", member, res.CachePath, err, out)
		}
		return os.Rename(filepath.Join(tmp, member), path)
	})
	if err != nil {
		return "", err
	}
	return path, nil
}
