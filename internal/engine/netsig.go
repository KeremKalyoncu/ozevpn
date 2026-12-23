package engine

import (
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"

	"ozevpn/internal/winapi"
)

// netSignature is what the watchdog compares to notice a network change. It is comparable.
type netSignature struct {
	addrs   string // "interface=prefix" entries, sorted
	gateway string // IPv4 default gateway, "" without one
	ipv6    bool   // a routable IPv6 prefix exists
}

type netIface struct {
	name  string
	addrs []netip.Prefix
}

func networkSignature(ifaces []netIface, gateway string) netSignature {
	sig := netSignature{gateway: gateway}
	var parts []string
	for _, ifc := range ifaces {
		if strings.Contains(strings.ToLower(ifc.name), "ozevpn") {
			continue
		}
		for _, p := range ifc.addrs {
			addr := p.Addr().Unmap()
			if addr.Is6() {
				if addr.IsLinkLocalUnicast() {
					continue
				}
				// Temporary addresses rotate inside their /64; that is not a network change.
				p = netip.PrefixFrom(addr, 64).Masked()
				sig.ipv6 = sig.ipv6 || addr.IsGlobalUnicast() && !addr.IsPrivate()
			}
			parts = append(parts, ifc.name+"="+p.String())
		}
	}
	slices.Sort(parts)
	sig.addrs = strings.Join(slices.Compact(parts), ";")
	return sig
}

// online is judged by the route, not by addresses: virtual adapters keep theirs when the
// cable or Wi-Fi goes away.
func (s netSignature) online() bool { return s.gateway != "" || s.ipv6 }

// netChange names what differs between two signatures, "" when nothing does.
func netChange(old, cur netSignature) string {
	switch {
	case old == cur:
		return ""
	case old.online() && !cur.online():
		return "offline"
	case !old.online() && cur.online():
		return "online"
	case old.gateway != cur.gateway:
		return "gateway"
	default:
		return "address"
	}
}

// currentNetSignature reads the up, non-loopback adapters; ok is false when they cannot be listed.
func currentNetSignature() (netSignature, bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return netSignature{}, false
	}
	var list []netIface
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		entry := netIface{name: ifc.Name}
		for _, a := range addrs {
			if p, err := netip.ParsePrefix(a.String()); err == nil {
				entry.addrs = append(entry.addrs, p)
			}
		}
		list = append(list, entry)
	}
	return networkSignature(list, winapi.DefaultGateway()), true
}

// noteNetworkLocked stores sig and records a change; it reports whether there was one.
func (m *Manager) noteNetworkLocked(sig netSignature) bool {
	kind := netChange(m.lastNetSig, sig)
	if kind == "" {
		return false
	}
	m.lastNetSig = sig
	slog.Info("net_change", "kind", kind)
	return true
}
