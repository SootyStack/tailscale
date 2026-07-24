// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package selfcap defines the capabilities that can be granted to the self node.
package selfcap

import (
	"tailscale.com/tailcfg/nodecap"
)

const (
	FileSharing        nodecap.NodeCapability = "https://tailscale.com/cap/file-sharing"
	Admin              nodecap.NodeCapability = "https://tailscale.com/cap/is-admin"
	Owner              nodecap.NodeCapability = "https://tailscale.com/cap/is-owner"
	SSH                nodecap.NodeCapability = "https://tailscale.com/cap/ssh"                   // feature enabled/available
	SSHRuleIn          nodecap.NodeCapability = "https://tailscale.com/cap/ssh-rule-in"           // some SSH rule reach this node
	DataPlaneAuditLogs nodecap.NodeCapability = "https://tailscale.com/cap/data-plane-audit-logs" // feature enabled
	Debug              nodecap.NodeCapability = "https://tailscale.com/cap/debug"                 // exposes debug endpoints over the PeerAPI
	HTTPS              nodecap.NodeCapability = "https"

	// MacUIV2 makes the macOS GUI enable its v2 mode.
	MacUIV2 nodecap.NodeCapability = "https://tailscale.com/cap/mac-ui-v2"

	// ServicesInDesktopClients enables services list/menu/section in desktop clients.
	// If this capability is not present, desktop clients should not show services.
	ServicesInDesktopClients nodecap.NodeCapability = "https://tailscale.com/cap/services-in-desktop-clients"

	// BindToInterfaceByRoute changes how Darwin nodes create
	// sockets (in the net/netns package). See that package for more
	// details on the behaviour of this capability.
	BindToInterfaceByRoute nodecap.NodeCapability = "https://tailscale.com/cap/bind-to-interface-by-route"

	// DebugDisableAlternateDefaultRouteInterface changes how Darwin
	// nodes get the default interface. There is an optional hook (used by the
	// macOS and iOS clients) to override the default interface, this capability
	// disables that and uses the default behavior (of parsing the routing
	// table).
	DebugDisableAlternateDefaultRouteInterface nodecap.NodeCapability = "https://tailscale.com/cap/debug-disable-alternate-default-route-interface"

	// DebugDisableBindConnToInterface disables the automatic binding
	// of connections to the default network interface on Darwin nodes.
	DebugDisableBindConnToInterface nodecap.NodeCapability = "https://tailscale.com/cap/debug-disable-bind-conn-to-interface"

	// DebugDisableBindConnToInterface disables the automatic binding
	// of connections to the default network interface on Darwin nodes using network extensions
	DebugDisableBindConnToInterfaceAppleExt nodecap.NodeCapability = "https://tailscale.com/cap/debug-disable-bind-conn-to-interface-apple-ext"

	// TailnetLock indicates the node may initialize tailnet lock.
	TailnetLock nodecap.NodeCapability = "https://tailscale.com/cap/tailnet-lock"

	//// Funnel warning capabilities used for reporting errors to the user.

	// WarnFunnelNoInvite indicates whether Funnel is enabled for the tailnet.
	// This cap is no longer used 2023-08-09 onwards.
	WarnFunnelNoInvite nodecap.NodeCapability = "https://tailscale.com/cap/warn-funnel-no-invite"

	// WarnFunnelNoHTTPS indicates HTTPS has not been enabled for the tailnet.
	// This cap is no longer used 2023-08-09 onwards.
	WarnFunnelNoHTTPS nodecap.NodeCapability = "https://tailscale.com/cap/warn-funnel-no-https"

	//// Debug logging capabilities

	// DebugTSDNSResolution enables verbose debug logging for DNS
	// resolution for Tailscale-controlled domains (the control server, log
	// server, DERP servers, etc.)
	DebugTSDNSResolution nodecap.NodeCapability = "https://tailscale.com/cap/debug-ts-dns-resolution"

	// FunnelPorts specifies the ports that the Funnel is available on.
	// The ports are specified as a comma-separated list of port numbers or port
	// ranges (e.g. "80,443,8080-8090") in the ports query parameter.
	// e.g. https://tailscale.com/cap/funnel-ports?ports=80,443,8080-8090
	FunnelPorts nodecap.NodeCapability = "https://tailscale.com/cap/funnel-ports"
)
