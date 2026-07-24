// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !windows

package integration

import (
	"errors"
	"os"
	"os/exec"
)

// Non-Windows stubs for the peer-process helpers since the harness only calls these on Windows.

func setNewProcessGroup(_ *exec.Cmd) {}

func gracefulStop(_ *os.Process) error {
	return errors.New("gracefulStop is only supported on Windows")
}
