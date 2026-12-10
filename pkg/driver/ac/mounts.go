// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
)

const (
	cidataMountPoint = "/mnt/lima-cidata"
	mountsRecord     = "ac-mounts.json"
)

// hostMount is one share passed to `container create --mount`.
type hostMount struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"readOnly"`
}

func (m hostMount) arg() string {
	s := "type=virtiofs,source=" + m.Source + ",target=" + m.Target
	if m.ReadOnly {
		s += ",readonly"
	}
	return s
}

// hostMounts are cidata plus, for mountType virtiofs, the instance's mounts in order.
// reverse-sshfs mounts are Lima's own, over SSH.
func hostMounts(cfg *limatype.LimaYAML, instanceDir string) []hostMount {
	ms := []hostMount{{Source: filepath.Join(instanceDir, filenames.CIDataISODir), Target: cidataMountPoint, ReadOnly: true}}
	if cfg.MountType == nil || *cfg.MountType != limatype.VIRTIOFS {
		return ms
	}
	for _, m := range cfg.Mounts {
		target := m.Location
		if m.MountPoint != nil && *m.MountPoint != "" {
			target = *m.MountPoint
		}
		ms = append(ms, hostMount{Source: m.Location, Target: target, ReadOnly: m.Writable == nil || !*m.Writable})
	}
	return ms
}

func mountArgs(ms []hostMount) []string {
	var args []string
	for _, m := range ms {
		args = append(args, "--mount", m.arg())
	}
	return args
}

// validateMounts rejects paths that `--mount` cannot express: its value is split on commas.
func validateMounts(cfg *limatype.LimaYAML) error {
	for i, m := range cfg.Mounts {
		for _, p := range []string{m.Location, deref(m.MountPoint)} {
			if strings.Contains(p, ",") {
				return fmt.Errorf("mounts[%d]: vmType %s cannot mount a path with a comma: %q", i, vmType, p)
			}
		}
	}
	return nil
}

// ensureMountSources creates missing host directories; a share needs a directory.
func ensureMountSources(ms []hostMount) error {
	for _, m := range ms[1:] { // ms[0] is cidata, which Lima creates
		if err := os.MkdirAll(m.Source, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func recordMounts(instanceDir string, ms []hostMount) error {
	b, err := json.MarshalIndent(ms, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(instanceDir, mountsRecord), append(b, '\n'), 0o644)
}

// mountsChanged reports whether ms differs from the mounts the container was created with.
// No record (an instance created before mounts were recorded) is not a change.
func mountsChanged(instanceDir string, ms []hostMount) (bool, error) {
	b, err := os.ReadFile(filepath.Join(instanceDir, mountsRecord))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	var old []hostMount
	if err := json.Unmarshal(b, &old); err != nil {
		return false, err
	}
	return !slices.Equal(old, ms), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
