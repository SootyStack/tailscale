// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package namespacedprefs

import (
	"errors"

	"tailscale.com/ipn"
)

// pinnedPrefsNamespace is the /prefs/{namespace} namespace for locally-pinned favorites.
const pinnedPrefsNamespace = "pinned"

// pinnedPrefsKey is the single key under which the entire [ipn.PinnedPrefs] value is stored.
const pinnedPrefsKey = "pinned"

// pinnedPrefs returns the saved pinned favorites for the current profile. It returns a zero
// [ipn.PinnedPrefs] when nothing has been saved yet, or when there's no current profile (a logged
// out node simply has no pins).
func (e *extension) pinnedPrefs() (ipn.PinnedPrefs, error) {
	str, err := storeFor[ipn.PinnedPrefs](e, pinnedPrefsNamespace)
	if errors.Is(err, errNoCurrentProfile) {
		return ipn.PinnedPrefs{}, nil
	}
	if err != nil {
		return ipn.PinnedPrefs{}, err
	}
	prefs, ok, err := str.load(pinnedPrefsKey)
	if err != nil {
		return ipn.PinnedPrefs{}, err
	}
	if !ok {
		return ipn.PinnedPrefs{}, nil
	}
	return prefs, nil
}

// setPinnedPrefs replaces the pinned lists named in req for the current profile, leaving the
// unnamed categories untouched, and returns the full updated [ipn.PinnedPrefs]. Only categories
// with the corresponding Set field true in req are replaced.
func (e *extension) setPinnedPrefs(req ipn.PinnedPrefsRequest) (ipn.PinnedPrefs, error) {
	// Only let one write run at a time so concurrent writes don't lose each other's updates.
	e.writeMu.Lock()
	defer e.writeMu.Unlock()

	str, err := storeFor[ipn.PinnedPrefs](e, pinnedPrefsNamespace)
	if err != nil {
		return ipn.PinnedPrefs{}, err
	}
	prefs, _, err := str.load(pinnedPrefsKey)
	if err != nil {
		return ipn.PinnedPrefs{}, err
	}

	if req.DevicesSet {
		prefs.Devices = req.Pinned.Devices
	}
	if req.ExitNodesSet {
		prefs.ExitNodes = req.Pinned.ExitNodes
	}
	if req.ServicesSet {
		prefs.Services = req.Pinned.Services
	}

	if err := str.save(pinnedPrefsKey, prefs); err != nil {
		return ipn.PinnedPrefs{}, err
	}
	return prefs, nil
}
