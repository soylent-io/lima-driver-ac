// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

func TestConfigureFillsDefaults(t *testing.T) {
	inst := &limatype.Instance{Config: &limatype.LimaYAML{}}
	if _, err := New().Configure(t.Context(), inst); err != nil {
		t.Fatal(err)
	}
	if inst.Config.VMType == nil || *inst.Config.VMType != vmType {
		t.Errorf("vmType = %v, want %q", inst.Config.VMType, vmType)
	}
	if inst.Config.MountType == nil || *inst.Config.MountType != limatype.VIRTIOFS {
		t.Errorf("mountType = %v, want %q", inst.Config.MountType, limatype.VIRTIOFS)
	}

	rs := limatype.REVSSHFS
	inst = &limatype.Instance{Config: &limatype.LimaYAML{MountType: &rs}}
	if _, err := New().Configure(t.Context(), inst); err != nil {
		t.Fatal(err)
	}
	if *inst.Config.MountType != limatype.REVSSHFS {
		t.Errorf("mountType = %q, want %q kept", *inst.Config.MountType, limatype.REVSSHFS)
	}
}
