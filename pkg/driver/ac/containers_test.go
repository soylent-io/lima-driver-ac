// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"os"
	"testing"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

// testdata/container-list-1.7.json is `container list --all --format=json` from
// container 1.7.1-multiarch.1, one running and one stopped container.
func TestParseContainers17(t *testing.T) {
	b, err := os.ReadFile("testdata/container-list-1.7.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := parseContainers(b)
	if err != nil {
		t.Fatal(err)
	}
	running, ok := findContainer(list, "lima-acspike")
	if !ok || limaStatus(running, ok) != limatype.StatusRunning {
		t.Fatalf("running: %+v %v", running, ok)
	}
	if gw := containerGateway(running); gw != "192.168.64.1" {
		t.Errorf("gateway = %q", gw)
	}
	if addr := containerAddress(running); addr != "192.168.64.27" {
		t.Fatalf("address: %q", addr)
	}
	stopped, ok := findContainer(list, "lima-fixture-stopped")
	if !ok || limaStatus(stopped, ok) != limatype.StatusStopped || containerAddress(stopped) != "" {
		t.Fatalf("stopped: %+v %v", stopped, ok)
	}
	missing, ok := findContainer(list, "lima-none")
	if ok || limaStatus(missing, ok) != limatype.StatusUninitialized {
		t.Fatal("missing container must be Uninitialized")
	}
}

func TestParseContainersRejectsOldShape(t *testing.T) {
	// The shape the imported driver expected: status as a string.
	if _, err := parseContainers([]byte(`[{"status":"running","configuration":{"id":"x"}}]`)); err == nil {
		t.Fatal("want an error for a string status")
	}
}

func TestWithHostAgent(t *testing.T) {
	cases := []struct {
		status string
		pid    int
		want   string
	}{
		{limatype.StatusRunning, 0, limatype.StatusStopped},
		{limatype.StatusRunning, 42, limatype.StatusRunning},
		{limatype.StatusStopped, 0, limatype.StatusStopped},
		{limatype.StatusUninitialized, 0, limatype.StatusUninitialized},
	}
	for _, c := range cases {
		if got := withHostAgent(c.status, c.pid); got != c.want {
			t.Errorf("withHostAgent(%s, %d) = %s, want %s", c.status, c.pid, got, c.want)
		}
	}
}
