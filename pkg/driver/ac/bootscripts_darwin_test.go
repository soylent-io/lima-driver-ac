// SPDX-License-Identifier: Apache-2.0

package ac

import (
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
		"boot.Linux/00-check-rtc-and-wait-ntp.sh",
		"boot.Linux/00-disable-networkd-wait-online.sh",
		"boot.Linux/05-ac-discard.sh",
		"boot.Linux/05-ac-modules-builtin.sh",
		"boot.Linux/06-zz-ac-host-address.sh",
	} {
		if len(scripts[want]) == 0 {
			t.Errorf("missing or empty %s", want)
		}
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
