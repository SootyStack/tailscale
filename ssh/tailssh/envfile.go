// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package tailssh

import "os"

// anonTempFile returns a fresh 0600 temp file that is unlinked before the payload is written,
// so the payload is reachable only via this fd and is freed on last close. Only the owner (or
// root) can open the file, before or after the unlink; other users get EACCES.
func anonTempFile() (*os.File, error) {
	f, err := os.CreateTemp("", "tailscale-ssh-env-*")
	if err != nil {
		return nil, err
	} else if err := os.Remove(f.Name()); err != nil { // remove is a critical security control
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
