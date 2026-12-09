// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

func TestParseOpts(t *testing.T) {
	cfg := &limatype.LimaYAML{}
	if o, err := parseOpts(cfg); err != nil || o.Kernel != "" {
		t.Fatalf("empty: %+v %v", o, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	cfg.VMOpts = limatype.VMOpts{vmType: map[string]any{"kernel": "~/k/vmlinuz"}}
	o, err := parseOpts(cfg)
	if err != nil || o.Kernel != filepath.Join(home, "k/vmlinuz") {
		t.Fatalf("kernel: %+v %v", o, err)
	}
}

func TestValidateOptsMissingKernel(t *testing.T) {
	cfg := &limatype.LimaYAML{VMOpts: limatype.VMOpts{vmType: map[string]any{"kernel": "/nonexistent/vmlinuz"}}}
	if err := validateOpts(cfg); err == nil {
		t.Fatal("want an error for a missing kernel")
	}
	k := filepath.Join(t.TempDir(), "vmlinuz")
	if err := os.WriteFile(k, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg.VMOpts[vmType] = map[string]any{"kernel": k}
	if err := validateOpts(cfg); err != nil {
		t.Fatal(err)
	}
}
