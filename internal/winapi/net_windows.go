//go:build windows

package winapi

import (
	"encoding/binary"
	"net"
	"slices"
	"strings"
	"syscall"
	"unsafe"
)

var (
	iphlpapi                 = systemDLL("iphlpapi.dll")
	procGetAdaptersAddresses = iphlpapi.NewProc("GetAdaptersAddresses")
	procSendARP              = iphlpapi.NewProc("SendARP")
)

const (
	gaaFlagSkipAnycast      = 0x2
	gaaFlagSkipMulticast    = 0x4
	gaaFlagIncludeGateways  = 0x80
	ifOperStatusUp          = 1
	ifTypeSoftwareLoopback  = 24
	errBufferOverflow       = 111
	afUnspec                = 0
	tunnelInterfaceNameHint = "ozevpn"
)

type socketAddress struct {
	Sockaddr       *syscall.RawSockaddrAny
	SockaddrLength int32
}

// ipAdapterAddrEntry is the shared head of IP_ADAPTER_DNS_SERVER_ADDRESS and
// IP_ADAPTER_GATEWAY_ADDRESS: Length, Reserved, Next, Address.
type ipAdapterAddrEntry struct {
	Length   uint32
	Reserved uint32
	Next     *ipAdapterAddrEntry
	Address  socketAddress
}

// ipAdapterUnicast is the head of IP_ADAPTER_UNICAST_ADDRESS_LH (Length,
// Flags, Next, Address); the remaining fields are not read.
type ipAdapterUnicast struct {
	Length  uint32
	Flags   uint32
	Next    *ipAdapterUnicast
	Address socketAddress
}

// ipAdapterAddresses mirrors IP_ADAPTER_ADDRESSES_LH up to Ipv4Metric. It is
// only read through pointers into the buffer Windows fills, never allocated,
// so the fields past Ipv4Metric can be left out.
type ipAdapterAddresses struct {
	Length                 uint32
	IfIndex                uint32
	Next                   *ipAdapterAddresses
	AdapterName            *byte
	FirstUnicastAddress    *ipAdapterUnicast
	FirstAnycastAddress    uintptr
	FirstMulticastAddress  uintptr
	FirstDnsServerAddress  *ipAdapterAddrEntry
	DnsSuffix              *uint16
	Description            *uint16
	FriendlyName           *uint16
	PhysicalAddress        [8]byte
	PhysicalAddressLength  uint32
	Flags                  uint32
	Mtu                    uint32
	IfType                 uint32
	OperStatus             uint32
	Ipv6IfIndex            uint32
	ZoneIndices            [16]uint32
	FirstPrefix            uintptr
	TransmitLinkSpeed      uint64
	ReceiveLinkSpeed       uint64
	FirstWinsServerAddress uintptr
	// IP_ADAPTER_GATEWAY_ADDRESS_LH has the same layout as the DNS server entry.
	FirstGatewayAddress *ipAdapterAddrEntry
	Ipv4Metric          uint32
}

// Network describes the adapter that carries the IPv4 default route.
type Network struct {
	Interface  string
	Gateway    string
	DNS        []string
	IPv6       bool
	GatewayMAC string
}

func sockaddrIP(sa socketAddress) net.IP {
	if sa.Sockaddr == nil {
		return nil
	}
	switch sa.Sockaddr.Addr.Family {
	case syscall.AF_INET:
		p := (*syscall.RawSockaddrInet4)(unsafe.Pointer(sa.Sockaddr))
		return net.IPv4(p.Addr[0], p.Addr[1], p.Addr[2], p.Addr[3])
	case syscall.AF_INET6:
		p := (*syscall.RawSockaddrInet6)(unsafe.Pointer(sa.Sockaddr))
		ip := make(net.IP, net.IPv6len)
		copy(ip, p.Addr[:])
		return ip
	}
	return nil
}

func adapterList() ([]byte, error) {
	size := uint32(15000)
	for i := 0; i < 4; i++ {
		buf := make([]byte, size)
		r, _, _ := procGetAdaptersAddresses.Call(afUnspec,
			gaaFlagSkipAnycast|gaaFlagSkipMulticast|gaaFlagIncludeGateways, 0,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
		switch r {
		case 0:
			return buf, nil
		case errBufferOverflow:
			continue
		default:
			return nil, syscall.Errno(r)
		}
	}
	return nil, syscall.Errno(errBufferOverflow)
}

// defaultAdapter finds the up adapter with an IPv4 gateway and the lowest IPv4 metric,
// skipping loopback and OzeVPN's own TUN adapter. The returned pointer points into the
// buffer Windows filled, which it keeps alive; it is nil without a default route.
func defaultAdapter() (*ipAdapterAddresses, net.IP, error) {
	buf, err := adapterList()
	if err != nil {
		return nil, nil, err
	}
	var best *ipAdapterAddresses
	var bestGW net.IP
	for a := (*ipAdapterAddresses)(unsafe.Pointer(&buf[0])); a != nil; a = a.Next {
		if a.OperStatus != ifOperStatusUp || a.IfType == ifTypeSoftwareLoopback {
			continue
		}
		name := wideString(a.FriendlyName)
		if strings.Contains(strings.ToLower(name), tunnelInterfaceNameHint) {
			continue
		}
		var gw net.IP
		for g := a.FirstGatewayAddress; g != nil; g = g.Next {
			if ip := sockaddrIP(g.Address).To4(); ip != nil && !ip.IsUnspecified() {
				gw = ip
				break
			}
		}
		if gw == nil {
			continue
		}
		if best == nil || a.Ipv4Metric < best.Ipv4Metric {
			best, bestGW = a, gw
		}
	}
	return best, bestGW, nil
}

// DefaultRoute returns the IPv4 default gateway and an id of the whole route (adapter, gateway
// and own IPv4 addresses); both are "" without one. Unlike DefaultNetwork it sends nothing
// (no ARP lookup), so it is cheap enough to poll.
func DefaultRoute() (gateway, id string, err error) {
	best, gw, err := defaultAdapter()
	if err != nil || best == nil {
		return "", "", err
	}
	var own []string
	for u := best.FirstUnicastAddress; u != nil; u = u.Next {
		if ip := sockaddrIP(u.Address).To4(); ip != nil {
			own = append(own, ip.String())
		}
	}
	slices.Sort(own)
	return gw.String(), wideString(best.FriendlyName) + "|" + gw.String() + "|" + strings.Join(own, ","), nil
}

// DefaultNetwork describes the default adapter. It replaces a Get-NetIPConfiguration
// PowerShell call (about 2 s) with one API call.
func DefaultNetwork() (Network, bool) {
	best, bestGW, err := defaultAdapter()
	if err != nil || best == nil {
		return Network{}, false
	}
	n := Network{
		Interface: wideString(best.FriendlyName),
		Gateway:   bestGW.String(),
	}
	for d := best.FirstDnsServerAddress; d != nil; d = d.Next {
		if ip := sockaddrIP(d.Address); ip != nil && !slices.Contains(n.DNS, ip.String()) {
			n.DNS = append(n.DNS, ip.String())
		}
	}
	for u := best.FirstUnicastAddress; u != nil; u = u.Next {
		if ip := sockaddrIP(u.Address); ip != nil && ip.To4() == nil &&
			!ip.IsLinkLocalUnicast() && !ip.IsLoopback() {
			n.IPv6 = true
			break
		}
	}
	n.GatewayMAC = arpLookup(bestGW)
	return n, true
}

// wideString reads a NUL-terminated UTF-16 string owned by Windows.
func wideString(p *uint16) string {
	if p == nil {
		return ""
	}
	var u []uint16
	for ptr := unsafe.Pointer(p); len(u) < 1024; ptr = unsafe.Add(ptr, 2) {
		c := *(*uint16)(ptr)
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return syscall.UTF16ToString(u)
}

// arpLookup returns the gateway's MAC as aa-bb-cc-dd-ee-ff; the gateway is
// almost always in the ARP cache, so this rarely sends a packet.
func arpLookup(ip net.IP) string {
	v4 := ip.To4()
	if v4 == nil {
		return ""
	}
	dest := binary.LittleEndian.Uint32(v4) // IPAddr is in network byte order
	var mac [8]byte
	l := uint32(len(mac))
	if r, _, _ := procSendARP.Call(uintptr(dest), 0, uintptr(unsafe.Pointer(&mac[0])),
		uintptr(unsafe.Pointer(&l))); r != 0 || l < 6 {
		return ""
	}
	return net.HardwareAddr(mac[:6]).String()
}
