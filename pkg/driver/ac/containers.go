// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

// container 1.7's `container list --all --format=json` entry, the fields the driver reads.
type containerNetwork struct {
	IPv4Address string `json:"ipv4Address"`
	IPv4Gateway string `json:"ipv4Gateway"`
}

type containerStatus struct {
	State    string             `json:"state"`
	Networks []containerNetwork `json:"networks"`
}

type containerEntry struct {
	ID     string          `json:"id"`
	Status containerStatus `json:"status"`
}

func parseContainers(b []byte) ([]containerEntry, error) {
	var list []containerEntry
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("failed to parse `container list` output: %w", err)
	}
	return list, nil
}

func findContainer(list []containerEntry, name string) (containerEntry, bool) {
	for _, c := range list {
		if c.ID == name {
			return c, true
		}
	}
	return containerEntry{}, false
}

// limaStatus maps a container's state to a Lima instance status.
func limaStatus(c containerEntry, found bool) string {
	if !found {
		return limatype.StatusUninitialized
	}
	switch c.Status.State {
	case "running":
		return limatype.StatusRunning
	case "stopped":
		return limatype.StatusStopped
	default:
		return limatype.StatusUnknown
	}
}

// withHostAgent reports a running container without a host agent as stopped: the VM
// lives in container's daemon, so it outlives a dead host agent (F-b0-orphan).
func withHostAgent(status string, hostAgentPID int) string {
	if status == limatype.StatusRunning && hostAgentPID == 0 {
		return limatype.StatusStopped
	}
	return status
}

// containerGateway is the gateway of the container's first network: the Mac's address on it.
func containerGateway(c containerEntry) string {
	for _, n := range c.Status.Networks {
		if gw, _, _ := strings.Cut(n.IPv4Gateway, "/"); gw != "" {
			return gw
		}
	}
	return ""
}

// containerAddress is the container's IPv4 address without its prefix length.
func containerAddress(c containerEntry) string {
	for _, n := range c.Status.Networks {
		if addr, _, _ := strings.Cut(n.IPv4Address, "/"); addr != "" {
			return addr
		}
	}
	return ""
}
