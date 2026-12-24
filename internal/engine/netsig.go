package engine

import (
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"ozevpn/internal/winapi"
)

// netSignature is what the watchdog compares to notice a network change. It is comparable.
type netSignature struct {
	addrs   string // "interface=prefix" entries, sorted
	gateway string // IPv4 default gateway, "" without one
	ipv6    bool   // a routable IPv6 prefix exists
	route   string // adapter, gateway and own addresses of the IPv4 default route, "" without one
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
	gateway, route, err := winapi.DefaultRoute()
	if err != nil {
		return netSignature{}, false
	}
	sig := networkSignature(list, gateway)
	sig.route = route
	return sig, true
}

const (
	netSettle = time.Second
	// WireGuard replaces a stale session by itself after 15 s, so restarting more often than
	// that on a flapping network would only add interruptions.
	netRestartMinGap = 15 * time.Second
)

// routeWatch decides when sing-box must restart because the PC moved to another network. WARP
// ignores the running WireGuard session once its source address or port changes. Only the
// default route counts: a virtual adapter coming or going must not cut a call.
type routeWatch struct {
	used      string // route the running sing-box was started on
	lost      bool   // there was no route since then
	settling  string // new route seen once, not yet confirmed
	restarted time.Time
}

// due is called with every reading. again asks for the next one after netSettle, because an
// adapter that just came up may still be getting its address.
func (w *routeWatch) due(route string, now time.Time) (restart, again bool) {
	switch {
	case route == "":
		w.lost, w.settling = true, ""
		return false, false
	case route == w.used && !w.lost:
		w.settling = ""
		return false, false
	case route != w.settling:
		w.settling = route
		return false, true
	}
	w.startedOn(route)
	if now.Sub(w.restarted) < netRestartMinGap {
		return false, false
	}
	w.restarted = now
	return true, false
}

func (w *routeWatch) startedOn(route string) {
	w.used, w.lost, w.settling = route, route == "", ""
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
