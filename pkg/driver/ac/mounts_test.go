// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

func mountCfg(mountType limatype.MountType, mounts ...limatype.Mount) *limatype.LimaYAML {
	return &limatype.LimaYAML{MountType: &mountType, Mounts: mounts}
}

func TestHostMountsVirtiofs(t *testing.T) {
	cfg := mountCfg(limatype.VIRTIOFS,
		limatype.Mount{Location: "/Users/u"},
		limatype.Mount{Location: "/tmp/lima", MountPoint: ptrOf("/mnt/tmp"), Writable: ptrOf(true)},
	)
	ms := hostMounts(cfg, "/inst")
	want := []string{
		"--mount", "type=virtiofs,source=/inst/cidata,target=/mnt/lima-cidata,readonly",
		"--mount", "type=virtiofs,source=/Users/u,target=/Users/u,readonly",
		"--mount", "type=virtiofs,source=/tmp/lima,target=/mnt/tmp",
	}
	if got := mountArgs(ms); !slices.Equal(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestHostMountsReverseSSHFS(t *testing.T) {
	// reverse-sshfs is mounted by Lima over SSH: only cidata goes to container.
	ms := hostMounts(mountCfg(limatype.REVSSHFS, limatype.Mount{Location: "/Users/u"}), "/inst")
	if len(ms) != 1 || ms[0].Target != cidataMountPoint {
		t.Fatalf("got %+v", ms)
	}
}

func TestValidateMountsComma(t *testing.T) {
	if err := validateMounts(mountCfg(limatype.VIRTIOFS, limatype.Mount{Location: "/a,b"})); err == nil {
		t.Fatal("want an error for a comma in the location")
	}
	if err := validateMounts(mountCfg(limatype.VIRTIOFS, limatype.Mount{Location: "/a", MountPoint: ptrOf("/x,y")})); err == nil {
		t.Fatal("want an error for a comma in the mount point")
	}
	if err := validateMounts(mountCfg(limatype.VIRTIOFS, limatype.Mount{Location: "/a b"})); err != nil {
		t.Fatal(err)
	}
}

func TestMountsRecord(t *testing.T) {
	dir := t.TempDir()
	ms := hostMounts(mountCfg(limatype.VIRTIOFS, limatype.Mount{Location: "/Users/u"}), dir)
	if changed, err := mountsChanged(dir, ms); err != nil || changed {
		t.Fatalf("no record: changed=%v err=%v", changed, err)
	}
	if err := recordMounts(dir, ms); err != nil {
		t.Fatal(err)
	}
	if changed, err := mountsChanged(dir, ms); err != nil || changed {
		t.Fatalf("same: changed=%v err=%v", changed, err)
	}
	other := hostMounts(mountCfg(limatype.VIRTIOFS, limatype.Mount{Location: "/Users/u", Writable: ptrOf(true)}), dir)
	if changed, err := mountsChanged(dir, other); err != nil || !changed {
		t.Fatalf("writable changed: changed=%v err=%v", changed, err)
	}
}

func TestEnsureMountSources(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "a", "b")
	ms := []hostMount{{Source: filepath.Join(dir, "cidata")}, {Source: missing}}
	if err := ensureMountSources(ms); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(missing); err != nil || !fi.IsDir() {
		t.Fatalf("not created: %v", err)
	}
	if _, err := os.Stat(ms[0].Source); err == nil {
		t.Fatal("cidata is Lima's to create")
	}
}
