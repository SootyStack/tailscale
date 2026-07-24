// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build linux && !android

package tailssh

import (
	"os"

	"golang.org/x/sys/unix"
)

// anonEnvFile returns an anonymous in-memory file (memfd_create), so the
// forwarded environment never touches any filesystem. It falls back to an
// unlinked temp file on kernels or seccomp profiles without memfd_create.
func anonEnvFile() (*os.File, error) {
	if fd, err := unix.MemfdCreate("tailscale-ssh-env", 0); err == nil {
		return os.NewFile(uintptr(fd), "tailscale-ssh-env"), nil
	}
	return anonTempFile()
}
