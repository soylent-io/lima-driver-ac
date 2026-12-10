// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"embed"
	"io/fs"
	"path/filepath"

	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
	"github.com/lima-vm/lima/v2/pkg/osutil"
)

// cidataOverrideFS holds files that replace Lima's own files of the same path in the
// instance's cidata directory. They are not returned by BootScripts: Lima 2.3 writes a
// driver script with the path of a built-in one into the same file, in no fixed order and
// without truncation (lima-vm/lima#5993).
//
//go:embed cidata-override
var cidataOverrideFS embed.FS

// overrideCIData writes cidataOverrideFS over the instance's cidata directory.
func overrideCIData(instDir string) error {
	root, err := fs.Sub(cidataOverrideFS, "cidata-override")
	if err != nil {
		return err
	}
	return fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		return osutil.WriteFileBeneathDir(filepath.Join(instDir, filenames.CIDataISODir, path), b, 0o700)
	})
}
