// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package namespacedprefs

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"tailscale.com/ipn"
	"tailscale.com/tsd"
	"tailscale.com/tstest"
	"tailscale.com/tstime"
	"tailscale.com/types/logger"
)

// fakeBackend is a minimal [ipnext.SafeBackend] for tests. Only Clock and TailscaleVarRoot are
// used by the extension; Sys is never called.
type fakeBackend struct {
	clock   tstime.Clock
	varRoot string
}

func (f *fakeBackend) Sys() *tsd.System         { return nil }
func (f *fakeBackend) Clock() tstime.Clock      { return f.clock }
func (f *fakeBackend) TailscaleVarRoot() string { return f.varRoot }

// newTestExtension returns an extension backed by a temp var root and a fixed test clock, with
// its current profile set to pid.
func newTestExtension(t *testing.T, pid ipn.ProfileID) *extension {
	t.Helper()
	e := &extension{
		logf: logger.Discard,
		sb: &fakeBackend{
			clock:   tstest.NewClock(tstest.ClockOpts{Start: time.Now()}),
			varRoot: t.TempDir(),
		},
		curPID: pid,
	}
	return e
}

type testNamespacedPref struct {
	Name  string
	Value string
}

func TestNamespacedPrefsStoreLoadSave(t *testing.T) {
	tests := []struct {
		name    string
		seed    map[string]testNamespacedPref // entries saved before the load
		loadKey string
		wantOK  bool
		want    testNamespacedPref
	}{
		{
			name:    "present_key_returns_value",
			seed:    map[string]testNamespacedPref{"a": {Name: "a", Value: "1"}},
			loadKey: "a",
			wantOK:  true,
			want:    testNamespacedPref{Name: "a", Value: "1"},
		},
		{
			name:    "absent_key_returns_zero",
			seed:    map[string]testNamespacedPref{"a": {Name: "a", Value: "1"}},
			loadKey: "missing",
			wantOK:  false,
			want:    testNamespacedPref{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestExtension(t, "pid")
			str, err := storeFor[testNamespacedPref](e, "test-ns")
			if err != nil {
				t.Fatal(err)
			}
			for k, v := range tt.seed {
				if err := str.save(k, v); err != nil {
					t.Fatal(err)
				}
			}
			got, ok, err := str.load(tt.loadKey)
			if err != nil {
				t.Fatal(err)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("value (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNamespacedPrefsStoreBehaviors(t *testing.T) {
	t.Run("overwrite_replaces_value", func(t *testing.T) {
		e := newTestExtension(t, "pid")
		str, err := storeFor[testNamespacedPref](e, "test-ns")
		if err != nil {
			t.Fatal(err)
		}
		if err := str.save("k", testNamespacedPref{Value: "first"}); err != nil {
			t.Fatal(err)
		}
		if err := str.save("k", testNamespacedPref{Value: "second"}); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := str.load("k"); got.Value != "second" {
			t.Errorf("after overwrite, got %q, want second", got.Value)
		}
	})

	t.Run("namespaces_isolated", func(t *testing.T) {
		e := newTestExtension(t, "pid")
		nsA, err := storeFor[testNamespacedPref](e, "ns-a")
		if err != nil {
			t.Fatal(err)
		}
		nsB, err := storeFor[testNamespacedPref](e, "ns-b")
		if err != nil {
			t.Fatal(err)
		}
		if err := nsA.save("k", testNamespacedPref{Value: "a"}); err != nil {
			t.Fatal(err)
		}
		if err := nsB.save("k", testNamespacedPref{Value: "b"}); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := nsA.load("k"); got.Value != "a" {
			t.Errorf("ns-a[k] = %q, want a", got.Value)
		}
		if got, _, _ := nsB.load("k"); got.Value != "b" {
			t.Errorf("ns-b[k] = %q, want b", got.Value)
		}
	})

	t.Run("no_var_root_uses_memory", func(t *testing.T) {
		e := newTestExtension(t, "pid")
		e.sb.(*fakeBackend).varRoot = "" // force the in-memory fallback
		e.stores = nil                   // drop any cached store from setup

		str, err := storeFor[testNamespacedPref](e, "test-ns")
		if err != nil {
			t.Fatal(err)
		}
		if err := str.save("k", testNamespacedPref{Value: "v"}); err != nil {
			t.Fatal(err)
		}
		if got, ok, _ := str.load("k"); !ok || got.Value != "v" {
			t.Errorf("in-memory load = %q, ok=%v; want v, true", got.Value, ok)
		}
	})

	t.Run("no_current_profile_errors", func(t *testing.T) {
		e := newTestExtension(t, "") // no current profile
		if _, err := storeFor[testNamespacedPref](e, "test-ns"); err != errNoCurrentProfile {
			t.Errorf("want errNoCurrentProfile, got %v", err)
		}
	})
}
