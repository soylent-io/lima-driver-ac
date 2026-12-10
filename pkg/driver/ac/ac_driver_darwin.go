// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"context"
	"embed"
	"fmt"
	"net"
	"runtime"

	"github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"

	"github.com/lima-vm/lima/v2/pkg/driver"
	"github.com/lima-vm/lima/v2/pkg/limatype"
)

const Enabled = true

const vmType = "ac"

type LimaAcDriver struct {
	Instance *limatype.Instance

	SSHLocalPort int
	vSockPort    int
	virtioPort   string
}

var _ driver.Driver = (*LimaAcDriver)(nil)

// hostGOARCH is the Mac's arch, which the guest kernel must match: arm64 also for an amd64
// driver under Rosetta.
func hostGOARCH() string {
	if t, err := unix.SysctlUint32("sysctl.proc_translated"); err == nil && t == 1 {
		return "arm64"
	}
	return runtime.GOARCH
}

func New() *LimaAcDriver {
	return &LimaAcDriver{
		vSockPort:  0,
		virtioPort: "",
	}
}

func (l *LimaAcDriver) Configure(_ context.Context, inst *limatype.Instance) (*driver.ConfiguredDriver, error) {
	if inst.Config != nil {
		fillConfig(inst.Config)
	}
	l.Instance = inst
	l.SSHLocalPort = inst.SSHLocalPort

	return &driver.ConfiguredDriver{
		Driver: l,
	}, nil
}

// fillConfig sets the driver's defaults; Lima returns them to limactl with Configure's reply.
func fillConfig(cfg *limatype.LimaYAML) {
	if cfg.VMType == nil {
		cfg.VMType = ptrOf[limatype.VMType](vmType)
	}
	if cfg.MountType == nil {
		cfg.MountType = ptrOf(limatype.VIRTIOFS)
	}
}

// Validate also runs in `limactl start`'s own process, so its warnings reach the user
// (the driver's later logs go to driver.stderr.log only).
func (l *LimaAcDriver) Validate(ctx context.Context) error {
	if err := validateConfig(l.Instance.Config); err != nil {
		return err
	}
	l.warnIfMountsChanged()
	return nil
}

func validateConfig(cfg *limatype.LimaYAML) error {
	if err := ValidateContainerDriverConfig(cfg, vmType, []limatype.MountType{limatype.VIRTIOFS, limatype.REVSSHFS}); err != nil {
		return err
	}
	if err := validateMounts(cfg); err != nil {
		return err
	}
	return validateOpts(cfg)
}

//go:embed boot.essential.Linux/*.sh boot.Linux/*.sh
var bootScriptsFS embed.FS

// bootStages are Lima's boot-script directories; boot.essential.Linux runs first.
var bootStages = []string{"boot.essential.Linux", "boot.Linux"}

// BootScripts returns the driver's boot scripts as <stage>/<name>.
func (l *LimaAcDriver) BootScripts(_ context.Context) (map[string][]byte, error) {
	scripts := make(map[string][]byte)
	for _, stage := range bootStages {
		entries, err := bootScriptsFS.ReadDir(stage)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := stage + "/" + entry.Name()
			content, err := bootScriptsFS.ReadFile(name)
			if err != nil {
				return nil, err
			}
			scripts[name] = content
		}
	}
	return scripts, nil
}

func (l *LimaAcDriver) InspectStatus(ctx context.Context, inst *limatype.Instance) string {
	status, err := getAcStatus(ctx, inst.Name)
	if err != nil {
		inst.Status = limatype.StatusBroken
		inst.Errors = append(inst.Errors, err)
	} else {
		inst.Status = withHostAgent(status, inst.HostAgentPID)
	}

	inst.SSHLocalPort = 22

	if inst.Status == limatype.StatusRunning {
		sshAddr, err := getSSHAddress(ctx, inst.Name)
		if err == nil {
			inst.SSHAddress = sshAddr
		} else {
			inst.Errors = append(inst.Errors, err)
		}
	}

	return inst.Status
}

func (l *LimaAcDriver) Delete(ctx context.Context) error {
	distroName := "lima-" + l.Instance.Name
	status, err := getAcStatus(ctx, l.Instance.Name)
	if err != nil {
		return err
	}
	switch status {
	case limatype.StatusRunning, limatype.StatusStopped, limatype.StatusBroken, limatype.StatusInstalling:
		return deleteVM(ctx, distroName)
	}

	logrus.Info("AC VM is not running or does not exist, skipping deletion")
	return nil
}

func (l *LimaAcDriver) Start(ctx context.Context) (chan error, error) {
	logrus.Infof("Starting AC VM")
	status, err := getAcStatus(ctx, l.Instance.Name)
	if err != nil {
		return nil, err
	}

	distroName := "lima-" + l.Instance.Name

	switch status {
	case limatype.StatusUninitialized:
		ref, err := ociRef(l.Instance.Config.Images, *l.Instance.Config.Arch)
		if err != nil {
			return nil, err
		}
		opts, err := parseOpts(l.Instance.Config)
		if err != nil {
			return nil, err
		}
		if opts.Kernel, err = resolveKernel(ctx, opts.Kernel, hostGOARCH()); err != nil {
			return nil, err
		}
		mounts := hostMounts(l.Instance.Config, l.Instance.Dir)
		if err := ensureMountSources(mounts); err != nil {
			return nil, err
		}
		memory := int(l.Instance.Memory >> 20) // MiB
		if err := createVM(ctx, createArgs(distroName, ref, l.Instance.CPUs, memory, opts, mounts)); err != nil {
			return nil, err
		}
		if err := recordMounts(l.Instance.Dir, mounts); err != nil {
			return nil, err
		}
	case limatype.StatusRunning:
		// Left running without a host agent (F-b0-orphan): restart for a clean boot.sh.
		logrus.Info("AC VM is running without a host agent, restarting it")
		if err := stopVM(ctx, distroName); err != nil {
			return nil, err
		}
	}

	errCh := make(chan error)

	if err := overrideCIData(l.Instance.Dir); err != nil {
		return nil, err
	}
	if err := startVM(ctx, distroName); err != nil {
		return nil, err
	}
	gw, err := getGateway(ctx, l.Instance.Name)
	if err == nil {
		err = setCIDataHostAddress(l.Instance.Dir, gw)
	}
	if err != nil {
		// Do not leave it running without boot.sh.
		_ = stopVM(context.Background(), distroName)
		return nil, err
	}

	if err := provisionVM(
		ctx,
		l.Instance.Dir,
		l.Instance.Name,
		distroName,
		errCh,
	); err != nil {
		return nil, err
	}

	return errCh, err
}

// warnIfMountsChanged: mounts are fixed when the container is created (ac-mounts M3).
func (l *LimaAcDriver) warnIfMountsChanged() {
	changed, err := mountsChanged(l.Instance.Dir, hostMounts(l.Instance.Config, l.Instance.Dir))
	if err != nil {
		logrus.WithError(err).Warn("Could not compare the instance's mounts")
	} else if changed {
		logrus.Warnf("mounts changed since instance %q was created; they apply after `limactl delete %s` and `limactl start`", l.Instance.Name, l.Instance.Name)
	}
}

func (l *LimaAcDriver) canRunGUI() bool {
	return false
}

func (l *LimaAcDriver) RunGUI(_ context.Context) error {
	return fmt.Errorf("RunGUI is not supported for the given driver '%s' and display '%s'", "ac", *l.Instance.Config.Video.Display)
}

func (l *LimaAcDriver) Stop(ctx context.Context) error {
	logrus.Info("Shutting down AC VM")
	distroName := "lima-" + l.Instance.Name
	return stopVM(ctx, distroName)
}

// GuestAgentConn returns the guest agent connection, or nil (if forwarded by ssh).
func (l *LimaAcDriver) GuestAgentConn(_ context.Context) (net.Conn, string, error) {
	// "unix": the host agent's SSH forward owns ga.sock; any other type makes Lima's
	// external-driver server bind its own proxy there (F-b0-ga-sock).
	return nil, "unix", nil
}

func (l *LimaAcDriver) Info(_ context.Context) driver.Info {
	var info driver.Info
	info.Name = "ac"
	if l.Instance != nil {
		info.InstanceDir = l.Instance.Dir
	}
	info.VirtioPort = l.virtioPort
	info.VsockPort = l.vSockPort

	info.Features = driver.DriverFeatures{
		DynamicSSHAddress: true,
		StaticSSHPort:     true,
		NoCloudInit:       true,
		CanRunGUI:         l.canRunGUI(),
	}
	return info
}

// SSHAddress is the container's address; "127.0.0.1" would be the Mac (F-b0-ssh-loopback).
func (l *LimaAcDriver) SSHAddress(ctx context.Context) (string, error) {
	return getSSHAddress(ctx, l.Instance.Name)
}

// Create stops Lima from downloading images[]: the image is an OCI reference (B2).
func (l *LimaAcDriver) Create(_ context.Context) error {
	ref, err := ociRef(l.Instance.Config.Images, *l.Instance.Config.Arch)
	if err != nil {
		return err
	}
	return writeImagePlaceholder(l.Instance.Dir, ref)
}

func (l *LimaAcDriver) CreateDisk(_ context.Context) error {
	return nil
}

func (l *LimaAcDriver) ChangeDisplayPassword(_ context.Context, _ string) error {
	return nil
}

func (l *LimaAcDriver) DisplayConnection(_ context.Context) (string, error) {
	return "", nil
}

func (l *LimaAcDriver) CreateSnapshot(_ context.Context, _ string) error {
	return errUnimplemented
}

func (l *LimaAcDriver) ApplySnapshot(_ context.Context, _ string) error {
	return errUnimplemented
}

func (l *LimaAcDriver) DeleteSnapshot(_ context.Context, _ string) error {
	return errUnimplemented
}

func (l *LimaAcDriver) ListSnapshots(_ context.Context) ([]driver.Snapshot, error) {
	return nil, errUnimplemented
}

func (l *LimaAcDriver) ForwardGuestAgent(_ context.Context) bool {
	// If driver is not providing, use host agent
	return l.vSockPort == 0 && l.virtioPort == ""
}

func (l *LimaAcDriver) AdditionalSetupForSSH(_ context.Context) error {
	return nil
}
