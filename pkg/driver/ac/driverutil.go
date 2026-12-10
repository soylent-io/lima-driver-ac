// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"errors"
	"fmt"
	"slices"

	"github.com/sirupsen/logrus"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/reflectutil"
)

var knownContainerYamlProperties = []string{
	"Arch",
	"Audio",
	"Containerd",
	"CopyToHost",
	"CPUs",
	"CPUType",
	"Disk",
	"DNS",
	"Env",
	"HostResolver",
	"Images",
	"Memory",
	"Message",
	"Mounts",
	"MountType",
	"Networks",
	"OS",
	"Param",
	"Plain",
	"PortForwards",
	"Probes",
	"PropagateProxyEnv",
	"Provision",
	"SSH",
	"TPM",
	"User",
	"VMOpts",
	"VMType",
}

// ValidateContainerDriverConfig validates the YAML config for container-based/rootfs-based drivers.
func ValidateContainerDriverConfig(cfg *limatype.LimaYAML, driverName string, allowedMountTypes []limatype.MountType) error {
	if cfg == nil {
		return errors.New("configuration is nil")
	}

	if cfg.MountType == nil && len(allowedMountTypes) > 0 {
		cfg.MountType = ptrOf(allowedMountTypes[0])
	}

	if cfg.MountType != nil {
		if !slices.Contains(allowedMountTypes, *cfg.MountType) {
			if len(allowedMountTypes) == 1 {
				return fmt.Errorf("field `mountType` must be %#q for %s driver, got %#q", allowedMountTypes[0], driverName, *cfg.MountType)
			}
			return fmt.Errorf("field `mountType` must be one of %v for %s driver, got %#q", allowedMountTypes, driverName, *cfg.MountType)
		}
	}

	if cfg.VMType != nil {
		if unknown := reflectutil.UnknownNonEmptyFields(cfg, knownContainerYamlProperties...); len(unknown) > 0 {
			logrus.Warnf("Ignoring: vmType %s: %+v", *cfg.VMType, unknown)
		}
	}

	if cfg.OS != nil && *cfg.OS != limatype.LINUX {
		return fmt.Errorf("guest OS %q is not supported for %s driver; only Linux guest OS is supported", *cfg.OS, driverName)
	}

	if cfg.Arch != nil && !limatype.IsNativeArch(*cfg.Arch) {
		return fmt.Errorf("unsupported arch: %#q", *cfg.Arch)
	}

	if cfg.TPM != nil && *cfg.TPM {
		return fmt.Errorf("field `tpm` is not supported on %s driver", driverName)
	}

	if cfg.Images != nil && cfg.Arch != nil {
		for i, image := range cfg.Images {
			if unknown := reflectutil.UnknownNonEmptyFields(image, "File", "Variant"); len(unknown) > 0 {
				logrus.Warnf("Ignoring: vmType %s: images[%d]: %+v", driverName, i, unknown)
			}
		}
		if _, err := ociRef(cfg.Images, *cfg.Arch); err != nil {
			return err
		}
	}

	if cfg.Mounts != nil {
		for i, mount := range cfg.Mounts {
			// SSHFS applies with reverse-sshfs; NineP is filled by Lima's defaults (9p is rejected).
			if unknown := reflectutil.UnknownNonEmptyFields(mount, "Location", "MountPoint", "Writable", "SSHFS", "NineP"); len(unknown) > 0 {
				logrus.Warnf("Ignoring: vmType %s: mounts[%d]: %+v", driverName, i, unknown)
			}
		}
	}

	if cfg.Networks != nil {
		for i, network := range cfg.Networks {
			if unknown := reflectutil.UnknownNonEmptyFields(network); len(unknown) > 0 {
				logrus.Warnf("Ignoring: vmType %s: networks[%d]: %+v", driverName, i, unknown)
			}
		}
	}

	if cfg.Audio.Device != nil {
		audioDevice := *cfg.Audio.Device
		if audioDevice != "" {
			logrus.Warnf("Ignoring: vmType %s: `audio.device`: %+v", driverName, audioDevice)
		}
	}

	return nil
}

// DetectInitSystem detects the init system (systemd or openrc) in a tarball rootfs.
