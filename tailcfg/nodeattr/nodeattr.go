// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package nodeattr defines the node attributes that can be set on a node.
package nodeattr

import (
	"tailscale.com/tailcfg/nodecap"
)

const (
	// DisableAndroidBindToActiveNetwork disables binding sockets to the
	// currently active network on Android, which is enabled by default.
	// This allows the control plane to turn off the behavior if it causes
	// problems.
	DisableAndroidBindToActiveNetwork nodecap.NodeCapability = "disable-android-bind-to-active-network"

	// OnlyTCP443 specifies that the client should not attempt to generate
	// any outbound traffic that isn't TCP on port 443 (HTTPS). This is used for
	// clients in restricted environments where only HTTPS traffic is allowed
	// other types of traffic trips outbound firewall alarms. This thus implies
	// all traffic is over DERP.
	OnlyTCP443 nodecap.NodeCapability = "only-tcp-443"

	// Funnel grants the ability for a node to host ingress traffic.
	Funnel nodecap.NodeCapability = "funnel"
	// SSHAggregator grants the ability for a node to collect SSH sessions.
	SSHAggregator nodecap.NodeCapability = "ssh-aggregator"

	// DebugForceBackgroundSTUN forces a node to always do background
	// STUN queries regardless of inactivity.
	DebugForceBackgroundSTUN nodecap.NodeCapability = "debug-always-stun"

	// DebugDisableWGTrim disables the lazy WireGuard configuration,
	// always giving WireGuard the full netmap, even for idle peers.
	DebugDisableWGTrim nodecap.NodeCapability = "debug-no-wg-trim"

	// DisableSubnetsIfPAC controls whether subnet routers should be
	// disabled if WPAD is present on the network.
	DisableSubnetsIfPAC nodecap.NodeCapability = "debug-disable-subnets-if-pac"

	// DisableUPnP makes the client not perform a UPnP portmapping.
	// By default, we want to enable it to see if it works on more clients.
	//
	// If UPnP catastrophically fails for people, this should be set kill
	// new attempts at UPnP connections.
	DisableUPnP nodecap.NodeCapability = "debug-disable-upnp"

	// DisableDeltaUpdates makes the client not process updates via the
	// delta update mechanism and should instead treat all netmap changes as
	// "full" ones as tailscaled did in 1.48.x and earlier.
	DisableDeltaUpdates nodecap.NodeCapability = "disable-delta-updates"

	// RandomizeClientPort makes magicsock UDP bind to
	// :0 to get a random local port, ignoring any configured
	// fixed port.
	RandomizeClientPort nodecap.NodeCapability = "randomize-client-port"

	// SilentDisco makes the client suppress disco heartbeats to its
	// peers.
	SilentDisco nodecap.NodeCapability = "silent-disco"

	// OneCGNATEnable makes the client prefer one big CGNAT /10 route
	// rather than a /32 per peer. At most one of this or
	// [OneCGNATDisable] may be set; if neither are, it's automatic.
	OneCGNATEnable nodecap.NodeCapability = "one-cgnat?v=true"

	// OneCGNATDisable makes the client prefer a /32 route per peer
	// rather than one big /10 CGNAT route. At most one of this or
	// [OneCGNATEnable] may be set; if neither are, it's automatic.
	OneCGNATDisable nodecap.NodeCapability = "one-cgnat?v=false"

	// PeerMTUEnable makes the client do path MTU discovery to its
	// peers. If it isn't set, it defaults to the client default.
	PeerMTUEnable nodecap.NodeCapability = "peer-mtu-enable"

	// DNSForwarderDisableTCPRetries disables retrying truncated
	// DNS queries over TCP if the response is truncated.
	DNSForwarderDisableTCPRetries nodecap.NodeCapability = "dns-forwarder-disable-tcp-retries"

	// LinuxMustUseIPTables forces Linux clients to use iptables for
	// netfilter management.
	// This cannot be set simultaneously with [LinuxMustUseNfTables].
	LinuxMustUseIPTables nodecap.NodeCapability = "linux-netfilter?v=iptables"

	// LinuxMustUseNfTables forces Linux clients to use nftables for
	// netfilter management.
	// This cannot be set simultaneously with [LinuxMustUseIPTables].
	LinuxMustUseNfTables nodecap.NodeCapability = "linux-netfilter?v=nftables"

	// ProbeUDPLifetime makes the client probe UDP path lifetime at the
	// tail end of an active direct connection in magicsock.
	ProbeUDPLifetime nodecap.NodeCapability = "probe-udp-lifetime"

	// TaildriveShare enables sharing via Taildrive.
	TaildriveShare nodecap.NodeCapability = "drive:share"

	// TaildriveAccess enables accessing shares via Taildrive.
	TaildriveAccess nodecap.NodeCapability = "drive:access"

	// SuggestExitNode is applied to each exit node which the control plane has determined
	// is a recommended exit node.
	SuggestExitNode nodecap.NodeCapability = "suggest-exit-node"

	// DisableWebClient disables using the web client.
	DisableWebClient nodecap.NodeCapability = "disable-web-client"

	// LogExitFlows enables exit node destinations in network flow logs.
	LogExitFlows nodecap.NodeCapability = "log-exit-flows"

	// AutoExitNode permits the automatic exit nodes feature.
	AutoExitNode nodecap.NodeCapability = "auto-exit-node"

	// StoreAppCRoutes configures the node to store app connector routes persistently.
	StoreAppCRoutes nodecap.NodeCapability = "store-appc-routes"

	// SuggestExitNodeUI allows the currently suggested exit node to appear in the client GUI.
	SuggestExitNodeUI nodecap.NodeCapability = "suggest-exit-node-ui"

	// UserDialUseRoutes makes UserDial use either the peer dialer or the system dialer,
	// depending on the destination address and the configured routes. When present, it also makes
	// the DNS forwarder use UserDial instead of SystemDial when dialing resolvers.
	UserDialUseRoutes nodecap.NodeCapability = "user-dial-routes"

	// SSHBehaviorV1 forces SSH to use the V1 behavior (no su, run SFTP in-process)
	// Added 2024-05-29 in Tailscale version 1.68.
	SSHBehaviorV1 nodecap.NodeCapability = "ssh-behavior-v1"

	// SSHBehaviorV2 forces SSH to use the V2 behavior (use su, run SFTP in child process).
	// This overrides [SSHBehaviorV1] if set.
	// See forceV1Behavior in ssh/tailssh/incubator.go for distinction between
	// V1 and V2 behavior.
	// Added 2024-08-06 in Tailscale version 1.72.
	SSHBehaviorV2 nodecap.NodeCapability = "ssh-behavior-v2"

	// DisableSplitDNSWhenNoCustomResolvers indicates that the node's
	// DNS manager should not adopt a split DNS configuration even though the
	// Config of the resolver only contains routes that do not specify custom
	// resolver(s), hence all DNS queries can be safely sent to the upstream
	// DNS resolver and the node's DNS forwarder doesn't need to handle all
	// DNS traffic.
	// This is for now (2024-06-06) an iOS-specific battery life optimization,
	// and this node attribute allows us to disable the optimization remotely
	// if needed.
	DisableSplitDNSWhenNoCustomResolvers nodecap.NodeCapability = "disable-split-dns-when-no-custom-resolvers"

	// DisableLocalDNSOverrideViaNRPT indicates that the node's DNS manager should not
	// create a default (catch-all) Windows NRPT rule when "Override local DNS" is enabled.
	// Without this rule, Windows 8.1 and newer devices issue parallel DNS requests to DNS servers
	// associated with all network adapters, even when "Override local DNS" is enabled and/or
	// a Mullvad exit node is being used, resulting in DNS leaks.
	// We began creating this rule on 2024-06-14, and this node attribute
	// allows us to disable the new behavior remotely if needed.
	DisableLocalDNSOverrideViaNRPT nodecap.NodeCapability = "disable-local-dns-override-via-nrpt"

	// DisableMagicSockCryptoRouting disables the use of the
	// magicsock cryptorouting hook. See tailscale/corp#20732.
	//
	// Deprecated: [DisableMagicSockCryptoRouting] is deprecated as of
	// [tailscale.com/tailcfg.CapabilityVersion] 124,
	// CryptoRouting is now mandatory. See tailscale/corp#31083.
	DisableMagicSockCryptoRouting nodecap.NodeCapability = "disable-magicsock-crypto-routing"

	// DisableCaptivePortalDetection instructs the client to not perform captive portal detection
	// automatically when the network state changes.
	DisableCaptivePortalDetection nodecap.NodeCapability = "disable-captive-portal-detection"

	// DisableSkipStatusQueue is set when the node should disable skipping
	// of queued netmap.NetworkMap between the controlclient and LocalBackend.
	// See tailscale/tailscale#14768.
	DisableSkipStatusQueue nodecap.NodeCapability = "disable-skip-status-queue"

	// SSHEnvironmentVariables enables logic for handling environment variables sent
	// via SendEnv in the SSH server and applying them to the SSH session.
	SSHEnvironmentVariables nodecap.NodeCapability = "ssh-env-vars"

	// ServiceHost indicates the VIP Services for which the client is
	// approved to act as a service host, and which IP addresses are assigned
	// to those VIP Services. Any VIP Services that the client is not
	// advertising can be ignored.
	// Each value of this key in [NodeCapMap] is of type [ServiceIPMappings].
	// If multiple values of this key exist, they should be merged in sequence
	// (replace conflicting keys).
	ServiceHost nodecap.NodeCapability = "service-host"

	// MaxKeyDuration represents the MaxKeyDuration setting on the
	// tailnet. The value of this key in [NodeCapMap] will be only one entry of
	// type float64 representing the duration in seconds. This cap will be
	// omitted if the tailnet's MaxKeyDuration is the default.
	MaxKeyDuration nodecap.NodeCapability = "tailnet.maxKeyDuration"

	// NativeIPV4 contains the IPV4 address of the node in its
	// native tailnet. This is currently only sent to Hello, in its
	// peer node list.
	NativeIPV4 nodecap.NodeCapability = "native-ipv4"

	// DisableRelayServer prevents the node from acting as an underlay
	// UDP relay server. There are no expected values for this key; the key
	// only needs to be present in [NodeCapMap] to take effect.
	DisableRelayServer nodecap.NodeCapability = "disable-relay-server"

	// DisableRelayClient prevents the node from both allocating UDP
	// relay server endpoints itself, and from using endpoints allocated by
	// its peers. This attribute can be added to the node dynamically; if added
	// while the node is already running, the node will be unable to allocate
	// endpoints after it next updates its network map, and will be immediately
	// unable to use new paths via a UDP relay server. Setting this attribute
	// dynamically does not remove any existing paths, including paths that
	// traverse a UDP relay server. There are no expected values for this key
	// in [NodeCapMap]; the key only needs to be present in [NodeCapMap] to
	// take effect.
	DisableRelayClient nodecap.NodeCapability = "disable-relay-client"

	// MagicDNSPeerAAAA is a capability that tells the node's MagicDNS
	// server to answer AAAA queries about its peers. See tailscale/tailscale#1152.
	MagicDNSPeerAAAA nodecap.NodeCapability = "magicdns-aaaa"

	// DNSSubdomainResolve, when set on Self or a Peer node, indicates
	// that the subdomains of that node's MagicDNS name should resolve to the
	// same IP addresses as the node itself.
	// For example, if node "myserver.tailnet.ts.net" has this capability,
	// then "anything.myserver.tailnet.ts.net" will resolve to myserver's IPs.
	DNSSubdomainResolve nodecap.NodeCapability = "dns-subdomain-resolve"

	// TrafficSteering configures the node to use the traffic
	// steering subsystem for via routes. See tailscale/corp#29966.
	TrafficSteering nodecap.NodeCapability = "traffic-steering"

	// TailnetDisplayName is an optional alternate name for the tailnet
	// to be displayed to the user.
	// If empty or absent, a default is used.
	// If this value is present and set by a user this will only include letters,
	// numbers, apostrophe, spaces, and hyphens. This may not be true for the default.
	// Values can look like "foo.com" or "Foo's Test Tailnet - Staging".
	TailnetDisplayName nodecap.NodeCapability = "tailnet-display-name"

	// ClientSideReachability configures the node to determine
	// reachability itself when choosing connectors. When absent, the
	// default behavior is to trust the control plane when it claims that a
	// node is no longer online, but that is not a reliable signal.
	//
	// It is temporary and will be ignored once its behaviour becomes the default.
	ClientSideReachability nodecap.NodeCapability = "client-side-reachability"

	// ClientSideReachabilityRouteCheck configures the node to use
	// the routecheck subsystem to determine reachability when choosing
	// connectors. This relies on [ClientSideReachability] being set.
	// See tailscale/tailscale#17367.
	//
	// It is temporary and will be ignored once its behaviour becomes the default.
	ClientSideReachabilityRouteCheck nodecap.NodeCapability = "client-side-reachability-routecheck"

	// DefaultAutoUpdate advertises the default node auto-update setting
	// for this tailnet. The node is free to opt-in or out locally regardless of
	// this value. Once this has been set and stored in the client, future
	// changes from the control plane are ignored.
	//
	// The value of the key in [NodeCapMap] is a JSON boolean.
	DefaultAutoUpdate nodecap.NodeCapability = "default-auto-update"

	// DisableHostsFileUpdates indicates that the node's DNS manager should
	// not create hosts file entries when it normally would, such as when we're not
	// the primary resolver on Windows or when the host is domain-joined and its
	// primary domain takes precedence over MagicDNS. As of 2026-02-12, it is only
	// used on Windows.
	DisableHostsFileUpdates nodecap.NodeCapability = "disable-hosts-file-updates"

	// ForceRegisterMagicDNSIPv4Only forces the client to only register
	// its MagicDNS IPv4 address with systemd/etc, and not both its IPv4 and IPv6 addresses.
	// See https://github.com/tailscale/tailscale/issues/15404.
	// TODO(bradfitz): remove this a few releases after 2026-02-16.
	ForceRegisterMagicDNSIPv4Only nodecap.NodeCapability = "force-register-magicdns-ipv4-only"

	// CacheNetworkMaps instructs the node to persistently cache network
	// maps and use them to establish peer connectivity on start, if doing so is
	// supported by the client and storage is available. When this attribute is
	// absent (or removed), a node that supports netmap caching will ignore and
	// discard existing cached maps, and will not store any.
	CacheNetworkMaps nodecap.NodeCapability = "cache-network-maps"

	// DisableCacheNetworkMaps indicates that the node should not cache
	// network maps (as per [CacheNetworkMaps]) when it normally would.
	// This attribute exists to allow the policy document to override the default.
	// When set, it takes precedence over [CacheNetworkMaps].
	DisableCacheNetworkMaps nodecap.NodeCapability = "disable-cache-network-maps"

	// DisableLinuxCGNATDropRule tells Linux clients to not insert a
	// blanket firewall DROP rule for inbound traffic from the CGNAT IP range
	// that does not originate from the Tailscale network interface.
	// This enables access to off-tailnet endpoints within that IP range.
	DisableLinuxCGNATDropRule nodecap.NodeCapability = "disable-linux-cgnat-drop-rule"

	// EmitRuntimeMetrics enables emission of [runtime/metrics] as
	// [tailscale.com/util/clientmetric]'s.
	EmitRuntimeMetrics nodecap.NodeCapability = "emit-runtime-metrics"

	// DisableUDPGRO disables UDP GRO (UDP_GRO socket option on Linux)
	// on the magicsock UDP socket. It exists so control can mitigate kernel
	// regressions that cause throughput or correctness issues with UDP GRO on
	// specific OS/kernel versions, without requiring a client release. See
	// https://github.com/tailscale/tailscale/issues/19777 for example.
	// Currently only consulted on Linux; may apply to other platforms as they
	// gain UDP GRO support.
	DisableUDPGRO nodecap.NodeCapability = "disable-udp-gro"

	// DisableUDPGSO disables UDP GSO (UDP_SEGMENT socket option on
	// Linux) on the magicsock UDP socket. It exists so control can mitigate
	// kernel regressions that cause throughput or correctness issues with UDP
	// GSO on specific OS/kernel versions, without requiring a client release.
	// See https://github.com/tailscale/tailscale/issues/19777 for example.
	// Currently only consulted on Linux; may apply to other platforms as they
	// gain UDP GSO support.
	DisableUDPGSO nodecap.NodeCapability = "disable-udp-gso"

	// DisableTUNUDPGRO disables UDP GRO on the Tailscale TUN device.
	// It exists so control can mitigate kernel regressions that cause
	// throughput or correctness issues with TUN UDP GRO on specific OS/kernel
	// versions, without requiring a client release. See
	// https://github.com/tailscale/tailscale/issues/13041 for example.
	// Currently only consulted on Linux; may apply to other platforms as they
	// gain TUN UDP GRO support.
	DisableTUNUDPGRO nodecap.NodeCapability = "disable-tun-udp-gro"

	// DisableTUNTCPGRO disables TCP GRO on the Tailscale TUN device.
	// It exists so control can mitigate kernel regressions that cause
	// throughput or correctness issues with TUN TCP GRO on specific OS/kernel
	// versions, without requiring a client release. See
	// https://github.com/tailscale/tailscale/issues/13041 for example.
	// Currently only consulted on Linux; may apply to other platforms as they
	// gain TUN TCP GRO support.
	DisableTUNTCPGRO nodecap.NodeCapability = "disable-tun-tcp-gro"

	// NeverGSOEqualTail enables a sentinel-tail workaround in the
	// underlay UDP packet TX path on Linux. Applies to magicsock and peer relay
	// UDP sockets. The workaround avoids emitting UDP GSO batches whose
	// fragments are all equal in length, at a small payload and packet overhead
	// cost. It exists so control can mitigate kernel regressions that mangle
	// UDP headers or checksums for equal-length GSO batches, without requiring
	// a client release. See https://github.com/tailscale/tailscale/issues/19777.
	NeverGSOEqualTail nodecap.NodeCapability = "never-gso-equal-tail"
)

const (
	// ServicesPrefix is the prefix for per-service [NodeCapMap]
	// entries describing Services visible (accessible) to this node.
	// Each value under such a key is of type [ServiceDetails].
	// The suffix after the prefix is an opaque server-chosen identifier;
	// consumers must use [ServiceDetails.Name] as the canonical service name
	// rather than parsing it from the map key.
	ServicesPrefix nodecap.NodeCapabilityPrefix = "services/"
)
