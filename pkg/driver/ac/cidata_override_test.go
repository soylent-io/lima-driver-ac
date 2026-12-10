// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
)

func TestOverrideCIData(t *testing.T) {
	instDir := t.TempDir()
	script := filepath.Join(instDir, filenames.CIDataISODir, "boot.Linux", "00-check-rtc-and-wait-ntp.sh")
	if err := os.MkdirAll(filepath.Dir(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte(strings.Repeat("# Lima's longer script\n", 100)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := overrideCIData(instDir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "Lima's longer script") || !strings.HasSuffix(string(b), "exit 0\n") {
		t.Fatalf("not replaced:\n%s", b)
	}
}
