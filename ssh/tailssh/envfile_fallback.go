// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !linux || android

package tailssh

import "os"

// anonEnvFile returns an unlinked temp file; see forwardedEnvFile.
func anonEnvFile() (*os.File, error) {
	return anonTempFile()
}
