package engine

import (
	"net/netip"
	"testing"
	"time"
)

func iface(name string, cidrs ...string) netIface {
	i := netIface{name: name}
	for _, c := range cidrs {
		i.addrs = append(i.addrs, netip.MustParsePrefix(c))
	}
	return i
}

func TestNetworkSignature(t *testing.T) {
	const gw = "192.168.1.1"
	base := []netIface{iface("Wi-Fi", "fe80::1/64", "192.168.1.20/24", "2001:db8:1:2::aaaa/64")}
	cases := []struct {
		name   string
		ifaces []netIface
		gw     string
		want   string
	}{
		{"same", base, gw, ""},
		{"later IPv4 changes", []netIface{iface("Wi-Fi", "fe80::1/64", "10.0.0.5/24", "2001:db8:1:2::aaaa/64")}, gw, "address"},
		{"gateway only", base, "192.168.1.254", "gateway"},
		{"reordered", []netIface{iface("Wi-Fi", "2001:db8:1:2::aaaa/64", "192.168.1.20/24", "fe80::1/64")}, gw, ""},
		{"temporary IPv6 rotation", []netIface{iface("Wi-Fi", "fe80::1/64", "192.168.1.20/24",
			"2001:db8:1:2::bbbb/128", "2001:db8:1:2::cccc/64")}, gw, ""},
		{"link-local IPv6 ignored", []netIface{iface("Wi-Fi", "fe80::2/64", "192.168.1.20/24", "2001:db8:1:2::aaaa/64")}, gw, ""},
		{"new IPv6 network", []netIface{iface("Wi-Fi", "192.168.1.20/24", "2001:db8:9:9::aaaa/64")}, gw, "address"},
		{"own tunnel ignored", append([]netIface{iface("ozevpn0", "172.19.0.1/30")}, base...), gw, ""},
		{"offline, virtual adapter stays", []netIface{iface("vEthernet", "172.20.0.1/20")}, "", "offline"},
	}
	before := networkSignature(base, gw)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			after := networkSignature(c.ifaces, c.gw)
			if got := netChange(before, after); got != c.want {
				t.Fatalf("netChange = %q, want %q", got, c.want)
			}
		})
	}
}

// The watchdog used to ignore every change while either side was empty, so a start without a
// network stayed unnoticed.
func TestNetworkComingBackAfterOfflineStart(t *testing.T) {
	up := networkSignature([]netIface{iface("Wi-Fi", "192.168.1.20/24")}, "192.168.1.1")
	m := &Manager{}
	if !m.noteNetworkLocked(up) || m.lastNetSig != up {
		t.Fatal("coming online from an empty signature must be a change")
	}
	if got := netChange(netSignature{}, up); got != "online" {
		t.Fatalf("netChange = %q, want online", got)
	}
	if got := netChange(up, netSignature{}); got != "offline" {
		t.Fatalf("netChange = %q, want offline", got)
	}
}

func TestSleepGap(t *testing.T) {
	armed := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if _, ok := sleepGap(armed, armed.Add(34*time.Second), 5*time.Second); ok {
		t.Fatal("29 s late must not count")
	}
	gap, ok := sleepGap(armed, armed.Add(10*time.Minute), 5*time.Second)
	if !ok || gap != 10*time.Minute-5*time.Second {
		t.Fatalf("gap = %v, %v", gap, ok)
	}
}
