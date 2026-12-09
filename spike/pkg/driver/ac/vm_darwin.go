// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
	"github.com/lima-vm/lima/v2/pkg/textutil"
)

// createVM calls AC to create a VM.
func createVM(ctx context.Context, distroName string, cpus, memory int, initSystem string) error {
	imageName := distroName
	entrypoint := "/sbin/init"
	// /sbin/init is normally just a symlink to systemd
	// eventually we might want to look inside the image
	switch initSystem {
	case "systemd":
		entrypoint = "/lib/systemd/systemd"
	case "openrc":
		entrypoint = "/sbin/openrc-init"
	default:
		logrus.Infof("unknown init system, running only vminitd")
	}
	out, err := exec.CommandContext(ctx,
		"container",
		"create",
		"--name",
		distroName,
		"--cpus",
		fmt.Sprintf("%d", cpus),
		"--memory",
		fmt.Sprintf("%dM", memory),
		"--entrypoint",
		entrypoint,
		imageName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container create %s`: %w (out=%q)",
			distroName, err, out)
	}
	return nil
}

// createVMFromImage creates the container from an OCI image (spike, D-oci-images).
func createVMFromImage(ctx context.Context, instanceDir, distroName, imageRef string, cpus, memory int) error {
	args := []string{"create", "--name", distroName,
		"--cpus", fmt.Sprintf("%d", cpus),
		"--memory", fmt.Sprintf("%dM", memory),
		"--entrypoint", "/sbin/init"}
	args = append(args, machineFlags()...)
	args = append(args, kernelFlags()...)
	args = append(args, cidataFlags(instanceDir)...)
	args = append(args, imageRef)
	out, err := exec.CommandContext(ctx, "container", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container %s`: %w (out=%q)", strings.Join(args, " "), err, out)
	}
	return nil
}

// startVM calls AC to start a VM.
func startVM(ctx context.Context, distroName string) error {
	out, err := exec.CommandContext(ctx,
		"container",
		"start",
		distroName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container start %s`: %w (out=%q)",
			distroName, err, out)
	}
	return nil
}

// initVM calls AC to import a new VM specifically for Lima.
func initVM(ctx context.Context, instanceDir, distroName string) error {
	imageName := distroName
	baseDisk := filepath.Join(instanceDir, filenames.BaseDiskLegacy)
	logrus.Infof("Importing distro from %q to %q", baseDisk, imageName)
	out, err := exec.CommandContext(ctx,
		"container",
		"image",
		"import",
		baseDisk,
		imageName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container image import %s %s`: %w (out=%q)",
			baseDisk, imageName, err, out)
	}
	return nil
}

// stopVM calls AC to stop a running VM.
func stopVM(ctx context.Context, distroName string) error {
	out, err := exec.CommandContext(ctx,
		"container",
		"stop",
		distroName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container stop %s`: %w (out=%q)",
			distroName, err, out)
	}
	return nil
}

//go:embed lima-init.TEMPLATE
var limaBoot string

// copyDir copies a directory.
func copyDir(ctx context.Context, distroName, src, dst string) error {
	cmd := exec.CommandContext(ctx, "container", "exec", distroName, "mkdir", "-p", dst)
	if err := cmd.Run(); err != nil {
		if exiterr, ok := err.(*exec.ExitError); ok {
			logrus.Debugf("run stderr: %s", exiterr.Stderr)
		}
		return fmt.Errorf("failed to run %v: %w", cmd.Args, err)
	}
	logrus.Infof("Copying directory from %q to \"%s:%s\"", src, distroName, dst)
	tar1 := exec.CommandContext(ctx, "tar", "Cc", src, ".")
	tar2 := exec.CommandContext(ctx, "container", "exec", "-i", distroName, "tar", "Cx", dst)

	p, err := tar1.StdoutPipe()
	if err != nil {
		return err
	}
	tar2.Stdin = p
	if err := tar2.Start(); err != nil {
		return err
	}
	if err := tar1.Run(); err != nil {
		return err
	}
	if err := tar2.Wait(); err != nil {
		return err
	}
	return nil
}

// provisionVM starts Lima's boot process inside an already imported VM.
func provisionVM(ctx context.Context, instanceDir, instanceName, distroName string, errCh chan<- error) error {
	ciDataPath := filepath.Join(instanceDir, filenames.CIDataISODir)
	// can't mount the cidata, due to problems with virtiofs mounts
	if !cidataMounted() {
		if err := copyDir(ctx, distroName, ciDataPath, "/mnt/lima-cidata"); err != nil {
			return fmt.Errorf("failed to copy cidata directory: %w", err)
		}
	}
	m := map[string]string{
		"CIDataPath": "/mnt/lima-cidata",
	}
	limaBootB, err := textutil.ExecuteTemplate(limaBoot, m)
	if err != nil {
		return fmt.Errorf("failed to construct ac boot.sh script: %w", err)
	}
	go func() {
		cmd := exec.CommandContext(
			ctx,
			"container",
			"exec",
			"-i",
			distroName,
			"/bin/bash",
		)
		cmd.Stdin = bytes.NewReader(limaBootB)
		out, err := cmd.CombinedOutput()
		logrus.Debugf("%v: %q", cmd.Args, string(out))
		if err != nil {
			errCh <- fmt.Errorf(
				"error running command that executes boot.sh (%v): %w, "+
					"check /var/log/lima-init.log for more details (out=%q)", cmd.Args, err, string(out))
		}

		<-ctx.Done()
		logrus.Info("Context closed, stopping vm")
		if status, err := getAcStatus(context.Background(), instanceName); err == nil &&
			status == limatype.StatusRunning {
			_ = stopVM(context.Background(), distroName)
		}
	}()

	return err
}

// deleteVM calls AC to delete a VM.
func deleteVM(ctx context.Context, distroName string, removeImage bool) error {
	imageName := distroName
	logrus.Info("Deleting AC VM")
	out, err := exec.CommandContext(ctx,
		"container",
		"rm",
		"-f",
		distroName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container rm -f %s`: %w (out=%q)",
			distroName, err, out)
	}
	if !removeImage {
		return nil
	}
	out, err = exec.CommandContext(ctx,
		"container",
		"image",
		"rm",
		imageName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run `container image rm %s`: %w (out=%q)",
			distroName, err, out)
	}
	return nil
}

// Network and Container follow `container list --format=json` of container 1.7
// (F-b0-json-schema): status is an object, the address is status.networks[].ipv4Address.
type Network struct {
	IPv4Address string `json:"ipv4Address"`
	IPv4Gateway string `json:"ipv4Gateway"`
}

type Status struct {
	State    string    `json:"state"`
	Networks []Network `json:"networks,omitempty"`
}

type Container struct {
	ID     string         `json:"id"`
	Status Status         `json:"status"`
	Config map[string]any `json:"configuration"`
}

// listContainers returns all containers in the system.
//
// but currently there is _no_ way to filter in the list.
// so we need to loop through all of them in the client.
func listContainers(ctx context.Context) ([]Container, error) {
	out, err := exec.CommandContext(
		ctx,
		"container",
		"list",
		"--all",
		"--format=json",
	).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to run `container list --all --format=json`, err: %w (out=%q)", err, out)
	}

	var list []Container
	err = json.Unmarshal(out, &list)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal json output, err: %w (out=%q)", err, out)
	}
	return list, nil
}

func getAcStatus(ctx context.Context, instName string) (string, error) {
	distroName := "lima-" + instName
	list, err := listContainers(ctx)
	if err != nil {
		return "", err
	}

	instState := limatype.StatusUninitialized
	for _, c := range list {
		// container don't have real ID
		// (any --name replaces the UUID)
		if c.Config["id"] == distroName {
			switch c.Status.State {
			case "stopped":
				instState = limatype.StatusStopped
			case "running":
				instState = limatype.StatusRunning
			default:
				instState = limatype.StatusUnknown
			}
			break
		}
	}

	return instState, nil
}

func getSSHAddress(ctx context.Context, instName string) (string, error) {
	distroName := "lima-" + instName
	list, err := listContainers(ctx)
	if err != nil {
		return "", err
	}

	instAddress := ""
	for _, c := range list {
		// container don't have real ID
		// (any --name replaces the UUID)
		if c.Config["id"] == distroName {
			if len(c.Status.Networks) > 0 {
				instAddress, _, _ = strings.Cut(c.Status.Networks[0].IPv4Address, "/")
			}
			break
		}
	}

	return instAddress, nil
}
