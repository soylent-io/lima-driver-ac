// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package ac

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os/exec"
	"strings"

	"github.com/sirupsen/logrus"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/textutil"
)

// createVM runs `container` with the arguments from createArgs.
func createVM(ctx context.Context, args []string) error {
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

// provisionVM starts Lima's boot process inside an already imported VM.
func provisionVM(ctx context.Context, instanceDir, instanceName, distroName string, errCh chan<- error) error {
	// cidata is mounted read-only at cidataMountPoint when the container is created.
	m := map[string]string{
		"CIDataPath": cidataMountPoint,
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
func deleteVM(ctx context.Context, distroName string) error {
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
	return nil
}

// listContainers returns every container, running or not (`list` alone hides stopped ones).
func listContainers(ctx context.Context) ([]containerEntry, error) {
	out, err := exec.CommandContext(ctx, "container", "list", "--all", "--format=json").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run `container list --all --format=json`: %w", err)
	}
	return parseContainers(out)
}

func getAcStatus(ctx context.Context, instName string) (string, error) {
	list, err := listContainers(ctx)
	if err != nil {
		return "", err
	}
	c, found := findContainer(list, "lima-"+instName)
	return limaStatus(c, found), nil
}

// getGateway is the Mac's address on the container's network.
func getGateway(ctx context.Context, instName string) (string, error) {
	list, err := listContainers(ctx)
	if err != nil {
		return "", err
	}
	c, found := findContainer(list, "lima-"+instName)
	if !found {
		return "", fmt.Errorf("container lima-%s not found", instName)
	}
	gw := containerGateway(c)
	if gw == "" {
		return "", fmt.Errorf("container lima-%s has no gateway", instName)
	}
	return gw, nil
}

// getSSHAddress is the container's own address; it changes on every start (F-b0-ip-changes).
func getSSHAddress(ctx context.Context, instName string) (string, error) {
	list, err := listContainers(ctx)
	if err != nil {
		return "", err
	}
	c, found := findContainer(list, "lima-"+instName)
	if !found {
		return "", fmt.Errorf("container lima-%s not found", instName)
	}
	addr := containerAddress(c)
	if addr == "" {
		return "", fmt.Errorf("container lima-%s has no address", instName)
	}
	return addr, nil
}
