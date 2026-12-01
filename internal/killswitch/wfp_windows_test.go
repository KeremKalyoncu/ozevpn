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
		{"fwpmFilter0", unsafe.Sizeof(fwpmFilter0{}), 200},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("struct %s size = %d, want %d (Windows amd64 WFP ABI)", c.name, c.got, c.want)
		}
	}
	offsets := []struct {
		name      string
		got, want uintptr
	}{
		{"fwpmFilter0.Action", unsafe.Offsetof(fwpmFilter0{}.Action), 128},
		{"fwpmFilter0.ProviderContextKey", unsafe.Offsetof(fwpmFilter0{}.ProviderContextKey), 152},
		{"fwpmFilter0.Reserved", unsafe.Offsetof(fwpmFilter0{}.Reserved), 168},
		{"fwpmFilter0.FilterId", unsafe.Offsetof(fwpmFilter0{}.FilterId), 176},
		{"fwpmFilter0.EffectiveWeight", unsafe.Offsetof(fwpmFilter0{}.EffectiveWeight), 184},
	}
	for _, o := range offsets {
		if o.got != o.want {
			t.Errorf("field %s offset = %d, want %d (Windows amd64 WFP ABI)", o.name, o.got, o.want)
		}
	}
}

// TestWFPEnumValuesMatchSDK pins FWP_DATA_TYPE / FWP_MATCH_TYPE values from fwptypes.h.
// A wrong data type makes FwpmFilterAdd0 fail with RPC_X_BAD_STUB_DATA (0x6f7) or match the wrong data.
func TestWFPEnumValuesMatchSDK(t *testing.T) {
	checks := []struct {
		name      string
		got, want uint32
	}{
		{"FWP_UINT8", fwpUint8, 1},
		{"FWP_UINT16", fwpUint16, 2},
		{"FWP_UINT32", fwpUint32, 3},
		{"FWP_UINT64", fwpUint64, 4},
		{"FWP_BYTE_BLOB_TYPE", fwpByteBlobType, 12},
		{"FWP_V4_ADDR_MASK", fwpV4AddrMask, 0x100},
		{"FWP_V6_ADDR_MASK", fwpV6AddrMask, 0x101},
		{"FWP_MATCH_EQUAL", fwpMatchEqual, 0},
		{"FWP_MATCH_FLAGS_ALL_SET", fwpMatchFlagsAllSet, 6},
		{"FWP_ACTION_BLOCK", fwpActionBlock, 0x1001},
		{"FWP_ACTION_PERMIT", fwpActionPermit, 0x1002},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = 0x%x, want 0x%x (fwptypes.h)", c.name, c.got, c.want)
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
