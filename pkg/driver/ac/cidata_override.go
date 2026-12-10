// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
	"github.com/lima-vm/lima/v2/pkg/networks"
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

var (
	slirpGatewayEnv = regexp.MustCompile(`(?m)^LIMA_CIDATA_SLIRP_GATEWAY=.*$`)
	slirpGatewayURL = regexp.MustCompile(`(?m)://` + regexp.QuoteMeta(networks.SlirpGateway) + `([:/"]|$)`)
)

// setCIDataHostAddress replaces Lima's user-mode host address (networks.SlirpGateway) with
// gw, the Mac's address on the container's network, in the instance's cidata: the gateway
// that Lima's boot scripts write as host.lima.internal (lima.env), and the localhost
// replacement in proxy variables (etc_environment). It runs before boot.sh reads them.
func setCIDataHostAddress(instDir, gw string) error {
	edits := []struct {
		file string
		re   *regexp.Regexp
		repl string
	}{
		{"lima.env", slirpGatewayEnv, "LIMA_CIDATA_SLIRP_GATEWAY=" + gw},
		{"etc_environment", slirpGatewayURL, "://" + gw + "${1}"},
	}
	for _, e := range edits {
		path := filepath.Join(instDir, filenames.CIDataISODir, e.file)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := osutil.WriteFileBeneathDir(path, e.re.ReplaceAll(b, []byte(e.repl)), 0o700); err != nil {
			return err
		}
	}
	return nil
}
