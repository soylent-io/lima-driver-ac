// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/localpathutil"
)

// acOpts is vmOpts.ac in lima.yaml.
type acOpts struct {
	// Kernel is a guest kernel for `container create --kernel`: unset for this
	// repository's guest kernel, "container" for container's default kernel. Lima forwards
	// guest ports only on a kernel with CONFIG_INET_DIAG (F-b0-inet-diag).
	Kernel string `yaml:"kernel,omitempty" json:"kernel,omitempty"`
}

func parseOpts(cfg *limatype.LimaYAML) (acOpts, error) {
	var o acOpts
	if v := cfg.VMOpts[vmType]; v != nil {
		// The value is the decoded YAML (maps and scalars); a JSON round-trip types it.
		b, err := json.Marshal(v)
		if err != nil {
			return o, fmt.Errorf("vmOpts.ac: %w", err)
		}
		if err := json.Unmarshal(b, &o); err != nil {
			return o, fmt.Errorf("vmOpts.ac: %w", err)
		}
	}
	if o.kernelIsPath() {
		k, err := localpathutil.Expand(o.Kernel)
		if err != nil {
			return o, fmt.Errorf("vmOpts.ac.kernel: %w", err)
		}
		o.Kernel = k
	}
	return o, nil
}

func validateOpts(cfg *limatype.LimaYAML) error {
	o, err := parseOpts(cfg)
	if err != nil {
		return err
	}
	if o.kernelIsPath() {
		if _, err := os.Stat(o.Kernel); err != nil {
			return fmt.Errorf("vmOpts.ac.kernel: %w", err)
		}
	}
	return nil
}

// kernelIsPath reports whether Kernel names a file, not the driver's or container's kernel.
func (o acOpts) kernelIsPath() bool { return o.Kernel != "" && o.Kernel != kernelFromContainer }
