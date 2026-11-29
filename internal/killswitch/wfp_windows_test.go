//go:build windows

package killswitch

import (
	"testing"
	"unsafe"
)

func TestWFPStructSizesAMD64(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("amd64 ABI size check only")
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"winGUID", unsafe.Sizeof(winGUID{}), 16},
		{"fwpmDisplayData0", unsafe.Sizeof(fwpmDisplayData0{}), 16},
		{"fwpByteBlob", unsafe.Sizeof(fwpByteBlob{}), 16},
		{"fwpV4AddrAndMask", unsafe.Sizeof(fwpV4AddrAndMask{}), 8},
		{"fwpV6AddrAndMask", unsafe.Sizeof(fwpV6AddrAndMask{}), 20},
		{"fwpValue0", unsafe.Sizeof(fwpValue0{}), 16},
		{"fwpmFilterCondition0", unsafe.Sizeof(fwpmFilterCondition0{}), 40},
		{"fwpmAction0", unsafe.Sizeof(fwpmAction0{}), 20},
		{"fwpmSession0", unsafe.Sizeof(fwpmSession0{}), 72},
		{"fwpmSubLayer0", unsafe.Sizeof(fwpmSubLayer0{}), 72},
		{"fwpmFilter0", unsafe.Sizeof(fwpmFilter0{}), 192},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("struct %s size = %d, want %d (Windows amd64 WFP ABI)", c.name, c.got, c.want)
		}
	}
}

func TestParseCIDRsForWFP(t *testing.T) {
	m4, ok := parseIPv4CIDR("172.19.0.0/30")
	if !ok {
		t.Fatal("expected valid IPv4 CIDR")
	}
	if m4.Addr != 0xAC130000 || m4.Mask != 0xFFFFFFFC {
		t.Fatalf("unexpected IPv4 mask: addr=0x%08x mask=0x%08x", m4.Addr, m4.Mask)
	}
	m6, ok := parseIPv6CIDR("fdfe:dcba:9876::/126")
	if !ok {
		t.Fatal("expected valid IPv6 CIDR")
	}
	if m6.PrefixLength != 126 || m6.Addr[0] != 0xfd || m6.Addr[1] != 0xfe {
		t.Fatalf("unexpected IPv6 mask: prefix=%d head=%x%x", m6.PrefixLength, m6.Addr[0], m6.Addr[1])
	}
	if _, ok := parseIPv4CIDR("fdfe:dcba:9876::/126"); ok {
		t.Error("IPv6 CIDR must not parse as IPv4")
	}
	if _, ok := parseIPv6CIDR("10.0.0.0/8"); ok {
		t.Error("IPv4 CIDR must not parse as IPv6")
	}
}
