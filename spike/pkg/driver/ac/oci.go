// SPDX-License-Identifier: Apache-2.0

// Spike (B0): start instances from OCI images instead of `container image import`.

package ac

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
)

const ociScheme = "oci://"

// ociRef returns the OCI reference of the image for the instance's arch, if it is one.
func ociRef(inst *limatype.Instance) (string, bool) {
	for _, img := range inst.Config.Images {
		if img.Arch == *inst.Config.Arch && strings.HasPrefix(img.Location, ociScheme) {
			return strings.TrimPrefix(img.Location, ociScheme), true
		}
	}
	return "", false
}

// writeImagePlaceholder makes Lima skip its own image download (instance.Prepare
// downloads images[] unless <dir>/image or <dir>/disk exists).
func writeImagePlaceholder(inst *limatype.Instance, ref string) error {
	p := filepath.Join(inst.Dir, filenames.Image)
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	return os.WriteFile(p, []byte(ociScheme+ref+"\n"), 0o644)
}

// machineFlags are the flags `container machine` uses so an image's init runs as PID 1.
// LIMA_AC_NO_CAPS=1 drops them (B0 task 2.2).
func machineFlags() []string {
	if os.Getenv("LIMA_AC_NO_CAPS") == "1" {
		return nil
	}
	return []string{"--cap-add", "ALL", "--masked-path", "NONE", "--read-only-path", "NONE"}
}

// kernelFlags passes a guest kernel built with CONFIG_INET_DIAG (F-b0-inet-diag):
// LIMA_AC_KERNEL=<path> (B0 spike; B3 decides how it is configured).
func kernelFlags() []string {
	if k := os.Getenv("LIMA_AC_KERNEL"); k != "" {
		return []string{"--kernel", k}
	}
	return nil
}

// cidataMounted reports whether cidata is mounted read-only instead of copied (B0 task 2.3, Q2).
func cidataMounted() bool { return os.Getenv("LIMA_AC_CIDATA_MOUNT") == "1" }

func cidataFlags(instanceDir string) []string {
	if !cidataMounted() {
		return nil
	}
	src := filepath.Join(instanceDir, filenames.CIDataISODir)
	return []string{"--mount", "type=virtiofs,source=" + src + ",target=/mnt/lima-cidata,readonly"}
}
