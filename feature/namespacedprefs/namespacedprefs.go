// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package namespacedprefs stores prefs separately from the main [ipn.Prefs], grouped by namespace.
// Each namespace's prefs are kept in their own file, and one file per login profile.
package namespacedprefs

import (
	"errors"
	"sync"

	"tailscale.com/feature"
	"tailscale.com/ipn"
	"tailscale.com/ipn/ipnext"
	"tailscale.com/types/logger"
)

const featureName = "namespacedprefs"

// errNoCurrentProfile is returned when a namespaced prefs operation is attempted without a current
// login profile.
var errNoCurrentProfile = errors.New("no current profile")

func init() {
	feature.Register(featureName)
	ipnext.RegisterExtension(featureName, newExtension)
}

// newExtension is the [ipnext.NewExtensionFn] for this feature.
func newExtension(logf logger.Logf, sb ipnext.SafeBackend) (ipnext.Extension, error) {
	return &extension{
		logf: logger.WithPrefix(logf, featureName+": "),
		sb:   sb,
	}, nil
}

// extension holds the per-profile namespaced prefs stores for one [ipnlocal.LocalBackend].
type extension struct {
	logf logger.Logf
	sb   ipnext.SafeBackend
	host ipnext.Host // from Init

	// mu guards stores and curPID.
	mu     sync.Mutex
	stores map[string]ipn.StateStore // keyed "<profileID>/<namespace>"
	curPID ipn.ProfileID

	// writeMu ensures only one read-modify-write of a namespace (e.g.
	// [extension.setServiceClientPref] or [extension.setPinnedPrefs]) runs at a time so
	// concurrent writes don't lose each other's updates.
	writeMu sync.Mutex
}

// Name implements [ipnext.Extension].
func (e *extension) Name() string { return featureName }

// Init implements [ipnext.Extension]. It subscribes to profile changes and populates the cache for
// the current profile.
func (e *extension) Init(h ipnext.Host) error {
	e.host = h
	h.Hooks().ProfileStateChange.Add(e.onChangeProfile)
	profile, prefs := h.Profiles().CurrentProfileState()
	e.onChangeProfile(profile, prefs, false)
	return nil
}

// Shutdown implements [ipnext.Extension].
func (e *extension) Shutdown() error { return nil }

// onChangeProfile updates the cache when the current profile changes. On a switch it drops the old
// profile's cached stores and builds the store for the new one, so its saved prefs come back into
// memory and a later profile that reuses an ID can't read stale data.
func (e *extension) onChangeProfile(profile ipn.LoginProfileView, _ ipn.PrefsView, sameNode bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	pid := profile.ID()
	if pid == "" {
		clear(e.stores)
		e.curPID = ""
		return
	}
	if sameNode && e.curPID == pid {
		return
	}
	clear(e.stores)
	e.curPID = pid
	// Build the store for the profile we switched to.
	if _, err := e.stateStoreLocked(serviceClientPrefsNamespace); err != nil {
		e.logf("building %s store for profile %q: %v", serviceClientPrefsNamespace, pid, err)
	}
}
