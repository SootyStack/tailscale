// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package namespacedprefs

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"tailscale.com/ipn"
	"tailscale.com/ipn/store"
	"tailscale.com/ipn/store/mem"
	"tailscale.com/util/mak"
)

// namespacedPrefsStore reads and writes the prefs for one namespace under one profile, backed by
// its own file. T is the type of value stored under a key in the namespace.
type namespacedPrefsStore[T any] struct {
	inner ipn.StateStore
}

// storeFor returns a store for reading and writing namespace's prefs under the current profile. It
// returns [errNoCurrentProfile] when there's no current profile.
func storeFor[T any](e *extension, namespace string) (*namespacedPrefsStore[T], error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, err := e.stateStoreLocked(namespace)
	if err != nil {
		return nil, err
	}
	return &namespacedPrefsStore[T]{inner: st}, nil
}

// load reads and unmarshals the value stored under key. It reports ok=false when the key is absent,
// returning the zero value of T.
func (s *namespacedPrefsStore[T]) load(key string) (value T, ok bool, err error) {
	data, err := s.inner.ReadState(ipn.StateKey(key))
	if errors.Is(err, ipn.ErrStateNotExist) {
		return value, false, nil
	}
	if err != nil {
		return value, false, err
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, false, err
	}
	return value, true, nil
}

// save marshals value and writes it under key.
func (s *namespacedPrefsStore[T]) save(key string, value T) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.inner.WriteState(ipn.StateKey(key), data)
}

// stateStoreLocked returns the [ipn.StateStore] backing namespace for the current profile, creating
// it on first use and caching it. The caller must hold e.mu.
func (e *extension) stateStoreLocked(namespace string) (ipn.StateStore, error) {
	if e.curPID == "" {
		return nil, errNoCurrentProfile
	}
	cacheKey := string(e.curPID) + "/" + namespace
	if st, ok := e.stores[cacheKey]; ok {
		return st, nil
	}
	st, err := e.createStateStore(e.curPID, namespace)
	if err != nil {
		return nil, err
	}
	mak.Set(&e.stores, cacheKey, st)
	return st, nil
}

// createStateStore builds the [ipn.StateStore] for one namespace. It uses a file under
// TailscaleVarRoot()/namespaced-prefs/<id>/ when there's a writable storage path, or an in-memory
// store otherwise.
func (e *extension) createStateStore(pid ipn.ProfileID, namespace string) (ipn.StateStore, error) {
	varRoot := e.sb.TailscaleVarRoot()
	if varRoot == "" {
		// No writable storage path when it's either an ephemeral node or a non-file based
		// [ipn.StateStore] (e.g. Kubernetes), so keep the data in memory only. Namespaced prefs
		// are at the moment only used by the desktop clients, so it's fine to return an
		// in-memory store in these cases, rather than erroring out.
		//
		// TODO(waltzofpearls): Persist to the node's [ipn.StateStore] backend (e.g. the
		// Kubernetes Secret) instead of an in-memory store, so namespaced prefs survive
		// restarts for cases like Kubernetes.
		return new(mem.Store), nil
	}
	path := filepath.Join(varRoot, "namespaced-prefs", string(pid), namespace+".json")
	return store.NewFileStore(e.logf, path)
}
