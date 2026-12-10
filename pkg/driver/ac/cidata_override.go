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

var slirpGatewayEnv = regexp.MustCompile(`(?m)^LIMA_CIDATA_SLIRP_GATEWAY=(.*)$`)

// setCIDataHostAddress replaces Lima's user-mode host address (LIMA_CIDATA_SLIRP_GATEWAY,
// networks.SlirpGateway unless a usernet network sets another) with gw, the Mac's address on
// the container's network, in the instance's cidata: the gateway that Lima's boot scripts
// write as host.lima.internal (lima.env), and the localhost replacement in proxy variables
// (etc_environment). It runs before boot.sh reads them.
func setCIDataHostAddress(instDir, gw string) error {
	dir := filepath.Join(instDir, filenames.CIDataISODir)
	env, err := os.ReadFile(filepath.Join(dir, "lima.env"))
	if err != nil {
		return err
	}
	old := networks.SlirpGateway
	if m := slirpGatewayEnv.FindSubmatch(env); m != nil && len(m[1]) > 0 {
		old = string(m[1])
	}
	// The host of a URL, after any userinfo; not a prefix of a longer address.
	url := regexp.MustCompile(`(?m)(://(?:[^/@\s"']*@)?)` + regexp.QuoteMeta(old) + `([^0-9.]|$)`)
	etcEnv, err := os.ReadFile(filepath.Join(dir, "etc_environment"))
	if err != nil {
		return err
	}
	if err := osutil.WriteFileBeneathDir(filepath.Join(dir, "etc_environment"), url.ReplaceAll(etcEnv, []byte("${1}"+gw+"${2}")), 0o700); err != nil {
		return err
	}
	return osutil.WriteFileBeneathDir(filepath.Join(dir, "lima.env"), slirpGatewayEnv.ReplaceAll(env, []byte("LIMA_CIDATA_SLIRP_GATEWAY="+gw)), 0o700)
}
