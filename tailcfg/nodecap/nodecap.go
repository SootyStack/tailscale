// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package nodecap defines the types of capabilities granted to tailnet nodes.
package nodecap

// NodeCapability represents a capability granted to the self node
// as listed in [tailscale.com/tailcfg/MapResponse.Node.Capabilities].
//
// It must be a URL like "https://tailscale.com/cap/file-sharing",
// or a well-known capability name like "funnel".
// The latter is only allowed for Tailscale-defined capabilities.
//
// Unlike [tailscale.com/tailcfg/peercap.PeerCapability],
// NodeCapability is not in context of a peer and is granted to the node itself.
//
// These are also referred to as "Node Attributes" in the ACL policy file.
//
// The [tailscale.com/tailcfg/selfcap] and [tailscale.com/tailcfg/nodeattr] packages
// define these constants.
type NodeCapability string

// NodeCapabilityPrefix is a prefix for [tailscale.com/tailcfg.NodeCapMap] keys
// that share a common namespace,
// where each entry represents a distinct named instance (e.g. one per service).
// The full key is formed by concatenating the prefix with the instance name.
type NodeCapabilityPrefix string

// ToAttribute returns the full [NodeCapability] key
// for the given value under this prefix,
// of the form prefix+value.
func (p NodeCapabilityPrefix) ToAttribute(value string) NodeCapability {
	return NodeCapability(string(p) + value)
}
