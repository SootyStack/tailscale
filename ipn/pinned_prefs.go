// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package ipn

import (
	"slices"

	"tailscale.com/tailcfg"
)

// PinnedPrefs holds the user's locally-pinned favorites, grouped by category.
// Pins are per-device and are not synced across a user's devices. It's stored
// under the "pinned" namespaced-prefs namespace for the current profile.
type PinnedPrefs struct {
	Devices   []PinnedItem `json:",omitzero"`
	ExitNodes []PinnedItem `json:",omitzero"`
	Services  []PinnedItem `json:",omitzero"`
}

// PinnedItem identifies a single pinned item. Devices and exit nodes are
// identified by ID; services by Service. Exactly one is set, depending on the
// category the item belongs to.
type PinnedItem struct {
	ID      tailcfg.StableNodeID `json:",omitzero"`
	Service tailcfg.ServiceName  `json:",omitzero"`
}

// Key returns the item's identifier as a string, whichever kind is set. It's
// unique within a category and used for equality and display.
func (it PinnedItem) Key() string {
	if it.Service != "" {
		return string(it.Service)
	}
	return string(it.ID)
}

// Equals reports whether a and b hold the same pins in the same order.
// Order is significant: it's the user's display order, so reordering pins
// is a real change.
func (a PinnedPrefs) Equals(b PinnedPrefs) bool {
	return slices.Equal(a.Devices, b.Devices) &&
		slices.Equal(a.ExitNodes, b.ExitNodes) &&
		slices.Equal(a.Services, b.Services)
}

// PinnedPrefsRequest is the body POSTed to the LocalAPI endpoint /prefs/pinned. Only the
// categories whose Set field is true are replaced; the others are left untouched. This lets a
// client update one category without a read-modify-write race clobbering the rest.
type PinnedPrefsRequest struct {
	Pinned       PinnedPrefs
	DevicesSet   bool `json:",omitzero"`
	ExitNodesSet bool `json:",omitzero"`
	ServicesSet  bool `json:",omitzero"`
}
