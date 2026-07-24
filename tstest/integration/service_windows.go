// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build windows

package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"tailscale.com/tsconst/wintun"
	"tailscale.com/util/cibuild"
)

// runWindowsServiceTests allows installing the Tailscale service.
var runWindowsServiceTests = flag.Bool("run-windows-service-tests", cibuild.On(), "permit installing the Windows service for integration tests")

const serviceName = "Tailscale"

var serviceInstalled bool

var firstServiceStart = true

func stagingDir() string {
	return filepath.Join(os.TempDir(), "tailscale-test-service")
}

func sentinelPath() string {
	return filepath.Join(stagingDir(), "installed-by-tests")
}

// startWindowsServiceDaemon starts tailscaled as a Windows service.
func (n *TestNode) startWindowsServiceDaemon(wipeState bool) *Daemon {
	t := n.env.t
	t.Helper()

	if !*runWindowsServiceTests {
		t.Skip("Windows service tests disabled (--run-windows-service-tests=false)")
	}
	ensureServiceInstalled(t, n.env.daemon)

	n.stopService()
	if wipeState {
		n.cleanupServiceState()
	}
	n.writeServiceEnvFile()

	t.Cleanup(n.releaseServiceSlot)
	t.Cleanup(n.stopService)

	n.startService()
	if firstServiceStart {
		n.waitServiceReady(90 * time.Second)
		firstServiceStart = false
	} else {
		n.waitServiceReady(30 * time.Second)
	}
	return &Daemon{svc: n}
}

// ensureServiceInstalled installs the service from the staging dir on first use.
func ensureServiceInstalled(t testing.TB, daemon string) {
	t.Helper()
	if serviceInstalled {
		return
	}
	if serviceExists(t) {
		if _, err := os.Stat(sentinelPath()); err != nil {
			t.Fatal("existing Tailscale service found (not installed by these tests); run only on a disposable/CI machine")
		}
		t.Logf("adopting Tailscale service left by an earlier test process in this job")
		serviceInstalled = true
		firstServiceStart = false
		return
	}
	staged := stageServiceBinaries(t, daemon)
	if err := os.WriteFile(sentinelPath(), nil, 0o644); err != nil {
		t.Fatalf("writing sentinel: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, staged, "install-system-daemon").CombinedOutput(); err != nil {
		t.Fatalf("install-system-daemon: %v\n%s", err, out)
	}
	serviceInstalled = true
}

// stageServiceBinaries copies tailscaled and wintun.dll into the staging dir and returns the staged path.
func stageServiceBinaries(t testing.TB, daemon string) string {
	t.Helper()
	dir := stagingDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", dir, err)
	}
	src, err := os.ReadFile(daemon)
	if err != nil {
		t.Fatalf("reading %s: %v", daemon, err)
	}
	staged := filepath.Join(dir, "tailscaled.exe")
	if cur, err := os.ReadFile(staged); err != nil || !bytes.Equal(cur, src) {
		if err := os.WriteFile(staged, src, 0o755); err != nil {
			t.Fatalf("staging tailscaled: %v", err)
		}
	}
	stageWintun(t, dir)
	return staged
}

// uninstallServiceForTestMain removes the service after all tests, returning errors since TestMain has no testing.TB.
func uninstallServiceForTestMain() error {
	if !serviceInstalled {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	staged := filepath.Join(stagingDir(), "tailscaled.exe")
	if out, err := exec.CommandContext(ctx, staged, "uninstall-system-daemon").CombinedOutput(); err != nil {
		return fmt.Errorf("uninstall-system-daemon: %v: %s", err, out)
	}
	os.RemoveAll(serviceStateDir())
	os.Remove(sentinelPath())
	return nil
}

// startService starts the service and waits for the SCM to report it's running.
func (n *TestNode) startService() {
	t := n.env.t
	t.Helper()
	m := connectSCM(t)
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		t.Fatalf("open service %q: %v", serviceName, err)
	}
	defer s.Close()
	if err := s.Start(); err != nil {
		t.Fatalf("start service %q: %v", serviceName, err)
	}
	n.waitServiceState(s, svc.Running, 60*time.Second)
}

// stopService stops the service, reporting errors rather than failing since it also runs from t.Cleanup.
func (n *TestNode) stopService() {
	t := n.env.t
	t.Helper()
	m, err := mgr.Connect()
	if err != nil {
		t.Errorf("connect to service manager: %v", err)
		return
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return // not installed; nothing to stop
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		t.Errorf("query service %q: %v", serviceName, err)
		return
	}
	if st.State == svc.Stopped {
		return
	}
	if _, err := s.Control(svc.Stop); err != nil {
		t.Errorf("stop service %q: %v", serviceName, err)
		return
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		st, err := s.Query()
		if err != nil {
			t.Errorf("query service %q: %v", serviceName, err)
			return
		}
		if st.State == svc.Stopped {
			return
		}
		time.Sleep(time.Second)
	}
	t.Errorf("service %q did not stop within 60s", serviceName)
}

// writeServiceEnvFile writes the harness env where tailscaled reads it, since a service doesn't inherit ours.
func (n *TestNode) writeServiceEnvFile() {
	t := n.env.t
	t.Helper()
	dir := serviceStateDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("creating %s: %v", dir, err)
	}
	dst := filepath.Join(dir, "tailscaled-env.txt")
	body := strings.Join(n.daemonEnv("windows"), "\n") + "\n"
	if err := os.WriteFile(dst, []byte(body), 0o644); err != nil {
		t.Fatalf("writing %s: %v", dst, err)
	}
}

// cleanupServiceState removes the service's global state dir so the next node starts with a fresh identity.
func (n *TestNode) cleanupServiceState() {
	t := n.env.t
	t.Helper()
	dir := serviceStateDir()
	var err error
	for range 10 {
		if err = os.RemoveAll(dir); err == nil {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("removing %s: %v", dir, err)
}

func serviceStateDir() string {
	return filepath.Join(os.Getenv("ProgramData"), "Tailscale")
}

// waitServiceReady polls the LocalAPI until the backend leaves NoState after a service start.
func (n *TestNode) waitServiceReady(timeout time.Duration) {
	t := n.env.t
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		st, err := n.Status()
		if err == nil && st.BackendState != "" && st.BackendState != "NoState" {
			return
		}
		last = err
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("service LocalAPI not ready within %v (last err: %v)", timeout, last)
}

// waitServiceState polls s until it reaches want, failing the test on timeout.
func (n *TestNode) waitServiceState(s *mgr.Service, want svc.State, timeout time.Duration) {
	t := n.env.t
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st, err := s.Query()
		if err != nil {
			t.Fatalf("query service %q: %v", serviceName, err)
		}
		if st.State == want {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("service %q did not reach state %d within %v", serviceName, want, timeout)
}

// serviceExists reports whether the Tailscale service is currently installed.
func serviceExists(t testing.TB) bool {
	t.Helper()
	m := connectSCM(t)
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return false
	}
	s.Close()
	return true
}

// connectSCM connects to the Windows service manager, failing the test on error.
func connectSCM(t testing.TB) *mgr.Mgr {
	t.Helper()
	m, err := mgr.Connect()
	if err != nil {
		t.Fatalf("connect to service manager: %v", err)
	}
	return m
}

// stageWintun places a verified wintun.dll into dir.
func stageWintun(t testing.TB, dir string) {
	t.Helper()
	zipBytes := wintunZip(t)
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("opening wintun zip: %v", err)
	}
	member := wintun.DLLZipPath(runtime.GOARCH)
	f, err := zr.Open(member)
	if err != nil {
		t.Fatalf("wintun zip missing %q: %v", member, err)
	}
	defer f.Close()
	out, err := os.Create(filepath.Join(dir, "wintun.dll"))
	if err != nil {
		t.Fatalf("creating wintun.dll: %v", err)
	}
	if _, err := io.Copy(out, f); err != nil {
		out.Close()
		t.Fatalf("extracting wintun.dll: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("closing wintun.dll: %v", err)
	}
}

// wintunZip returns the pinned wintun zip, caching it on disk so retry processes skip the download.
func wintunZip(t testing.TB) []byte {
	t.Helper()
	cache := filepath.Join(os.TempDir(), "wintun-"+wintun.SHA256+".zip")
	if b, err := os.ReadFile(cache); err == nil {
		if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) == wintun.SHA256 {
			return b
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), "GET", wintun.URL, nil)
	if err != nil {
		t.Fatalf("wintun request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("downloading wintun: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("downloading %s: HTTP %s", wintun.URL, res.Status)
	}
	zipBytes, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("reading wintun zip: %v", err)
	}
	if sum := sha256.Sum256(zipBytes); hex.EncodeToString(sum[:]) != wintun.SHA256 {
		t.Fatalf("wintun zip sha256 = %s, want %s", hex.EncodeToString(sum[:]), wintun.SHA256)
	}
	if err := os.WriteFile(cache, zipBytes, 0o644); err != nil {
		t.Logf("caching wintun zip: %v", err)
	}
	return zipBytes
}
