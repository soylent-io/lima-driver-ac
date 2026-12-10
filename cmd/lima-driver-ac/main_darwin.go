// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/lima-vm/lima/v2/pkg/driver/external/server"
	"github.com/soylent-io/lima-driver-ac/pkg/driver/ac"
)

// version is set with -ldflags "-X main.version=...".
var version string

func getVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}

// To be used as an external driver for Lima.
func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Println("lima-driver-ac", getVersion())
		return
	}
	server.Serve(context.Background(), ac.New())
}
