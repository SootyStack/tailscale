// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package vmtest_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"tailscale.com/tailcfg"
	"tailscale.com/tstest"
	"tailscale.com/tstest/natlab/vmtest"
	"tailscale.com/tstest/natlab/vnet"
	"tailscale.com/types/dnstype"
)

// TestDNSExtraRecordsSearchDomains verifies that control-plane DNS config
// makes it all the way into an Ubuntu guest's OS resolver: an ExtraRecords
// entry ("extratest.record" → 1.2.3.4) resolves via libc (getent), and the
// "record" search domain lets the bare name "extratest" resolve too. That
// requires tailscaled to have plumbed MagicDNS routes and search domains
// into systemd-resolved.
func TestDNSExtraRecordsSearchDomains(t *testing.T) {
	env := vmtest.New(t, vmtest.ControlDNS("tailnet.test", &tailcfg.DNSConfig{
		Proxied: true,
		Domains: []string{"record"},
		Routes:  map[string][]*dnstype.Resolver{"record": nil},
		ExtraRecords: []tailcfg.DNSRecord{
			{Name: "extratest.record", Type: "A", Value: "1.2.3.4"},
		},
	}))
	node := env.AddNode("node",
		env.AddNetwork("2.1.1.1", "192.168.1.1/24", vnet.EasyNAT),
		vmtest.OS(vmtest.Ubuntu2404))
	env.Start()

	for _, name := range []string{"extratest.record", "extratest"} {
		// Retry for a bit: tailscaled applies the DNS config to
		// systemd-resolved asynchronously after coming up.
		if err := tstest.WaitFor(30*time.Second, func() error {
			out, err := env.SSHExec(node, "getent hosts "+name)
			if err != nil {
				return fmt.Errorf("getent hosts %s: %v (%s)", name, err, strings.TrimSpace(out))
			}
			if !strings.Contains(out, "1.2.3.4") {
				return fmt.Errorf("getent hosts %s = %q, want it to contain 1.2.3.4", name, strings.TrimSpace(out))
			}
			return nil
		}); err != nil {
			out, _ := env.SSHExec(node, "resolvectl status; cat /etc/resolv.conf")
			t.Fatalf("%v\nresolver state:\n%s", err, out)
		}
	}
}

func TestSplitDNS(t *testing.T) {
	testSplitDNS(t, vmtest.DNSDefault, "systemd-resolved")
}

func TestSplitDNSDirect(t *testing.T) {
	testSplitDNS(t, vmtest.DNSDirect, "direct")
}

// testSplitDNS checks that a Tailscale node sends DNS queries to the right
// place. "Split DNS" means the tailnet can say "queries for domain X go to
// resolver Y", instead of every query going to the machine's default DNS
// server. Control sends that policy as DNSConfig.Routes: a map of domain
// suffix to the resolver(s) for it.
//
// A route's resolver list can also be empty, which means something different:
// don't forward those queries anywhere, let tailscaled's own resolver
// (100.100.100.100, "quad-100") answer them from what it knows -- the tailnet's
// MagicDNS names and any extra records control sent.
//
// So there are four ways a lookup can be resolved, and this test covers all
// four. Each is one row of the checks table below:
//
//  1. forwarded: a domain routed to a specific resolver goes to that resolver.
//  2. local: a domain routed with an empty resolver list is answered by
//     quad-100 from an extra record control sent.
//  3. magicdns: a peer's tailnet name is answered by quad-100 from the netmap.
//  4. default: a domain with no route at all still goes to the machine's normal
//     DNS server, i.e. Tailscale doesn't hijack unrelated lookups.
//
// The test runs twice, once per Linux DNS backend, because the two implement
// case 1 differently: systemd-resolved can do split DNS itself, while the
// "direct" backend can't, so tailscaled points the OS at quad-100 and does the
// per-domain forwarding internally (see net/dns/manager.go). dnsMode picks the
// backend; wantBackend is asserted so a pass can't come from the wrong one.
func testSplitDNS(t *testing.T, dnsMode vmtest.DNSMode, wantBackend string) {
	t.Helper()

	// ---- Setup: the DNS policy we'll hand to the node, and what each case
	// ---- should resolve to.

	// Case 1 (forwarded). vnet runs a second DNS server that is the *only*
	// thing serving fwdName. If the node resolves fwdName correctly, the query
	// must have been forwarded to that server -- nothing else could have
	// answered it. That's what makes this a real test of split DNS.
	fwdDomain := vnet.SplitDNSDomain()
	fwdName, fwdIP := vnet.SplitDNSName()
	fwdResolver := vnet.FakeSplitDNSIPv4()

	// Case 2 (local). A route with no resolvers, plus an extra record for a name
	// in it. localIP is arbitrary; nothing connects to it.
	const localDomain = "local.example"
	const localName = "host." + localDomain
	const localIP = "100.99.99.99"

	// Case 3 (magicdns). The peer's node name becomes its guest hostname, and
	// control appends the tailnet's MagicDNS domain, so its name is predictable.
	const magicDNSDomain = "tailnet.test"
	const peerNodeName = "peer"
	const wantPeerName = peerNodeName + "." + magicDNSDomain

	// Case 4 (default) uses a name only vnet's *default* DNS server serves; see
	// the checks table.

	env := vmtest.New(t,
		vmtest.SameTailnetUser(), // so the peer is visible and its MagicDNS name resolves
		vmtest.ControlDNS(magicDNSDomain, &tailcfg.DNSConfig{
			Proxied: true, // turn on MagicDNS (needed for case 3)
			// Search domains, so the bare name "host" also resolves as
			// host.local.example.
			Domains: []string{localDomain},
			Routes: map[string][]*dnstype.Resolver{
				fwdDomain:   {{Addr: fwdResolver.String()}}, // case 1: forward here
				localDomain: nil,                            // case 2: answer locally
			},
			ExtraRecords: []tailcfg.DNSRecord{
				{Name: localName, Type: "A", Value: localIP}, // case 2's answer
			},
		}))

	// Two nodes: client is the one we run lookups on; peer exists only so there's
	// a tailnet name to look up (case 3). Nothing runs on peer.
	lan := env.AddNetwork("2.1.1.1", "192.168.1.1/24", vnet.EasyNAT)
	client := env.AddNode("client", lan,
		vmtest.OS(vmtest.Ubuntu2404),
		vmtest.WithDNSMode(dnsMode))
	peer := env.AddNode(peerNodeName, lan,
		vmtest.OS(vmtest.Ubuntu2404))

	env.Start()

	// Last bit of setup: read the peer's tailnet name and IP, which are case 3's
	// lookup and expected answer. We check the name matches what control should
	// have assigned rather than just using whatever it reports, so that if
	// MagicDNS naming changes, this fails loudly instead of quietly resolving
	// some other name and still passing.
	peerSt := env.Status(peer)
	peerName := strings.TrimSuffix(peerSt.Self.DNSName, ".")
	if peerName != wantPeerName {
		t.Fatalf("peer DNSName = %q, want %q", peerName, wantPeerName)
	}
	var peerIP string // IPv4, since the lookups below ask for A records only
	for _, a := range peerSt.Self.TailscaleIPs {
		if a.Is4() {
			peerIP = a.String()
			break
		}
	}
	if peerIP == "" {
		t.Fatalf("peer has no IPv4 TailscaleIP in status (got %v)", peerSt.Self.TailscaleIPs)
	}

	// ---- Checks start here.

	// First, confirm the client picked the DNS backend this run is meant to
	// exercise, so the lookups below can't pass via the other backend.
	env.AssertDNSBackend(client, wantBackend)

	// Then resolve each name on the client and confirm the answer, which tells us
	// the query went where it should have.
	//
	// We use "getent ahostsv4" (A records only) rather than "getent hosts":
	// dualstack-web.example.com has both A and AAAA, and "hosts" can return
	// either family.
	checks := []struct {
		name string // what to look up on the client
		want string // the answer proving it was resolved by the right thing
		what string // which of the four cases this is, for failure messages
	}{
		// Only vnet's second DNS server serves this name, so getting the right
		// answer proves the query was forwarded there.
		{fwdName, fwdIP.String(), "1. forwarded: routed domain went to its designated resolver"},
		// Served by quad-100 from control's extra record, not forwarded anywhere.
		{localName, localIP, "2. local: empty-resolver route answered by quad-100"},
		// Same answer, but looked up as a bare name to check the search domain.
		{"host", localIP, "2. local: bare name completed by the " + localDomain + " search domain"},
		// quad-100 answers tailnet names from the netmap.
		{peerName, peerIP, "3. magicdns: peer's tailnet name resolved to its tailnet IP"},
		// No route covers this, so it must still reach the normal DNS server
		// (here vnet's default one, standing in for the internet).
		{"dualstack-web.example.com", "5.0.0.100", "4. default: unrouted name still resolved normally"},
	}

	for _, c := range checks {
		// Retry: tailscaled applies DNS config to the OS resolver
		// asynchronously after coming up.
		if err := tstest.WaitFor(30*time.Second, func() error {
			out, err := env.SSHExec(client, "getent ahostsv4 "+c.name)
			if err != nil {
				return fmt.Errorf("getent ahostsv4 %s (%s): %v (%s)", c.name, c.what, err, strings.TrimSpace(out))
			}
			if !strings.Contains(out, c.want) {
				return fmt.Errorf("getent ahostsv4 %s (%s) = %q, want it to contain %s", c.name, c.what, strings.TrimSpace(out), c.want)
			}
			return nil
		}); err != nil {
			out, _ := env.SSHExec(client, "resolvectl status; cat /etc/resolv.conf")
			t.Fatalf("%v\nclient resolver state:\n%s", err, out)
		}
	}
}
