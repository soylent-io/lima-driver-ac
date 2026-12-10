// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"io/fs"
	"strings"
	"testing"
)

func TestBootScripts(t *testing.T) {
	scripts, err := New().BootScripts(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"boot.essential.Linux/00-00-no-cloud-init-setup.sh",
		"boot.Linux/00-disable-networkd-wait-online.sh",
		"boot.Linux/05-ac-discard.sh",
		"boot.Linux/05-ac-modules-builtin.sh",
	} {
		if len(scripts[want]) == 0 {
			t.Errorf("missing or empty %s", want)
		}
	}
	// A cidata-override file must not also be a boot script (lima-vm/lima#5993).
	if err := fs.WalkDir(cidataOverrideFS, "cidata-override", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if name := strings.TrimPrefix(path, "cidata-override/"); scripts[name] != nil {
				t.Errorf("%s is both a boot script and a cidata override", name)
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for name, content := range scripts {
		if !strings.HasPrefix(name, "boot.") || strings.Count(name, "/") != 1 {
			t.Errorf("%s: Lima wants boot.<OS>/<script>", name)
		}
		if !strings.HasPrefix(string(content), "#!") {
			t.Errorf("%s: no shebang", name)
		}
	}
}
