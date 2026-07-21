// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package ipnlocal

import (
	"errors"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn"
)

// serviceClientPrefsNamespace is the /prefs/{namespace} namespace for desktop service launch prefs.
const serviceClientPrefsNamespace = "service-clients"

// serviceClientPrefsKey is the single key under which the entire [ipn.ServiceClientPrefs] map is stored.
const serviceClientPrefsKey = "service-client-prefs"

// ErrInvalidServiceClientPref is returned by [LocalBackend.SetServiceClientPref] for a request that
// fails validation, such as a missing key. Handlers map it to a 400, unlike backend failures.
var ErrInvalidServiceClientPref = errors.New("service client pref key is required")

// ServiceClientPrefs returns the saved service client prefs for the current profile. It returns an
// empty, non-nil map when nothing has been saved yet, or when there's no current profile (a logged
// out node simply has no service client prefs).
func (b *LocalBackend) ServiceClientPrefs() (ipn.ServiceClientPrefs, error) {
	str, err := newNamespacedPrefsStore[ipn.ServiceClientPrefs](b, serviceClientPrefsNamespace)
	if errors.Is(err, errNoCurrentProfile) {
		return ipn.ServiceClientPrefs{}, nil
	}
	if err != nil {
		return nil, err
	}
	prefs, ok, err := str.load(serviceClientPrefsKey)
	if err != nil {
		return nil, err
	}
	if !ok || prefs == nil {
		return ipn.ServiceClientPrefs{}, nil
	}
	return prefs, nil
}

// SetServiceClientPref merges the non-empty fields from [apitype.ServiceClientPrefRequest] into the
// saved pref for its key, stamps [ipn.ServiceClientPref.LastUsed] with the current time, and returns
// the full updated service client prefs for the current profile.
func (b *LocalBackend) SetServiceClientPref(req apitype.ServiceClientPrefRequest) (ipn.ServiceClientPrefs, error) {
	if req.Key == "" {
		return nil, ErrInvalidServiceClientPref
	}

	// Only let one write run at a time so concurrent writes don't lose each other's updates.
	b.serviceClientPrefsWriteMu.Lock()
	defer b.serviceClientPrefsWriteMu.Unlock()

	str, err := newNamespacedPrefsStore[ipn.ServiceClientPrefs](b, serviceClientPrefsNamespace)
	if err != nil {
		return nil, err
	}
	prefs, ok, err := str.load(serviceClientPrefsKey)
	if err != nil {
		return nil, err
	}
	if !ok || prefs == nil {
		prefs = ipn.ServiceClientPrefs{}
	}

	pref := prefs[req.Key]
	if req.Client != "" {
		pref.Client = req.Client
	}
	if req.Username != "" {
		pref.Username = req.Username
	}
	if req.DatabaseName != "" {
		pref.DatabaseName = req.DatabaseName
	}
	pref.LastUsed = b.clock.Now()
	prefs[req.Key] = pref

	if err := str.save(serviceClientPrefsKey, prefs); err != nil {
		return nil, err
	}
	return prefs, nil
}
