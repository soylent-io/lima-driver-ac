// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
)

const ociScheme = "oci://"

// ociRef returns the first oci:// reference in images[] for the given arch. Other entries
// for the arch are skipped: a template's `base` (e.g. Lima's docker template) contributes
// its own disk images, which `ac` cannot use.
func ociRef(images []limatype.Image, arch limatype.Arch) (string, error) {
	first := ""
	for _, img := range images {
		if img.Arch != arch {
			continue
		}
		if strings.HasPrefix(img.Location, ociScheme) && len(img.Location) > len(ociScheme) {
			return strings.TrimPrefix(img.Location, ociScheme), nil
		}
		if first == "" {
			first = img.Location
		}
	}
	if first != "" {
		return "", fmt.Errorf("vmType %s needs images[].location as %s<reference>, got %q", vmType, ociScheme, first)
	}
	return "", fmt.Errorf("vmType %s: no image for arch %q", vmType, arch)
}

// writeImagePlaceholder writes <instance>/image so that Lima does not download
// images[] itself; Lima skips the download when that file exists.
func writeImagePlaceholder(instanceDir, ref string) error {
	p := filepath.Join(instanceDir, filenames.Image)
	if _, err := os.Stat(p); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(p, []byte(ociScheme+ref+"\n"), 0o644)
}

// machineFlags let an image's init run as PID 1, as `container machine` does.
var machineFlags = []string{"--cap-add", "ALL", "--masked-path", "NONE", "--read-only-path", "NONE"}

// createArgs are the `container` arguments that create the instance's container.
func createArgs(name, ref string, cpus, memoryMiB int, opts acOpts, mounts []hostMount) []string {
	args := []string{
		"create", "--name", name,
		"--cpus", fmt.Sprintf("%d", cpus),
		"--memory", fmt.Sprintf("%dM", memoryMiB),
		"--entrypoint", "/sbin/init",
	}
	args = append(args, machineFlags...)
	if opts.Kernel != "" {
		args = append(args, "--kernel", opts.Kernel)
	}
	args = append(args, mountArgs(mounts)...)
	return append(args, ref)
}
