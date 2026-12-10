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

func TestSetCIDataHostAddress(t *testing.T) {
	instDir := t.TempDir()
	dir := filepath.Join(instDir, filenames.CIDataISODir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"lima.env":        "LIMA_CIDATA_NAME=x\nLIMA_CIDATA_SLIRP_GATEWAY=192.168.5.2\nLIMA_CIDATA_SLIRP_DNS=192.168.5.3\n",
		"etc_environment": "ftp_proxy=http://192.168.5.2:2121\nhttp_proxy=\"http://192.168.5.2/\"\nhttps_proxy=http://192.168.5.2\nHTTP_PROXY=http://u:p@192.168.5.2:3128\nno=http://192.168.5.20:1\n",
	}
	for f, c := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := setCIDataHostAddress(instDir, "192.168.64.1"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"lima.env":        "LIMA_CIDATA_NAME=x\nLIMA_CIDATA_SLIRP_GATEWAY=192.168.64.1\nLIMA_CIDATA_SLIRP_DNS=192.168.5.3\n",
		"etc_environment": "ftp_proxy=http://192.168.64.1:2121\nhttp_proxy=\"http://192.168.64.1/\"\nhttps_proxy=http://192.168.64.1\nHTTP_PROXY=http://u:p@192.168.64.1:3128\nno=http://192.168.5.20:1\n",
	}
	for f, w := range want {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != w {
			t.Errorf("%s:\ngot  %q\nwant %q", f, b, w)
		}
	}
}

func TestSetCIDataHostAddressUsernet(t *testing.T) {
	instDir := t.TempDir()
	dir := filepath.Join(instDir, filenames.CIDataISODir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for f, c := range map[string]string{
		"lima.env":        "LIMA_CIDATA_SLIRP_GATEWAY=192.168.104.2\n",
		"etc_environment": "http_proxy=http://192.168.104.2:3128\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := setCIDataHostAddress(instDir, "192.168.64.1"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "etc_environment"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "http_proxy=http://192.168.64.1:3128\n"; string(b) != want {
		t.Errorf("got %q, want %q", b, want)
	}
}
