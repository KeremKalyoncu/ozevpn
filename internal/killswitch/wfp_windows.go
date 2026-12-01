//go:build windows

package killswitch

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"runtime"
	"syscall"
	"unsafe"
)

// Native Windows Filtering Platform (WFP) fail-closed Kill Switch via fwpuclnt.dll.
//
// Unlike netsh advfirewall's default "blockoutbound" policy (which can be bypassed by
// pre-existing explicit Windows Firewall Allow rules), a dedicated WFP SubLayer at
// maximum weight (0xFFFF) with FWP_ACTION_BLOCK evaluates independently and overrides
// all pre-existing Allow rules in FWPM_SUBLAYER_UNIVERSAL.
//
// Using FWPM_SESSION_FLAG_DYNAMIC guarantees the Windows Base Filtering Engine (BFE)
// automatically removes the sublayer and all filters if the process exits or crashes,
// preventing permanent network lockouts without modifying user firewall profiles.

const (
	rpcCAuthnWinNT         = 10
	fwpmSessionFlagDynamic = 0x00000001
	fwpActionBlock         = 0x00001001
	fwpActionPermit        = 0x00001002
	fwpUint8               = 1
	fwpUint16              = 2
	fwpUint32              = 3
	fwpUint64              = 4
	// FWP_DATA_TYPE (fwptypes.h): 11=BYTE_ARRAY16, 12=BYTE_BLOB, 13=SID, 14=SECURITY_DESCRIPTOR,
	// FWP_SINGLE_DATA_TYPE_MAX=0xff, then V4_ADDR_MASK=0x100, V6_ADDR_MASK=0x101.
	fwpByteBlobType = 12
	fwpV4AddrMask   = 0x100
	fwpV6AddrMask   = 0x101
	// FWP_MATCH_TYPE: EQUAL=0 ... RANGE=5, FLAGS_ALL_SET=6, FLAGS_ANY_SET=7.
	fwpMatchEqual            = 0
	fwpMatchFlagsAllSet      = 6
	fwpConditionFlagLoopback = 0x00000001
	ipProtoUDP               = 17
)

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type fwpmDisplayData0 struct {
	Name        *uint16
	Description *uint16
}

type fwpByteBlob struct {
	Size uint32
	_    [4]byte
	Data *byte
}

type fwpV4AddrAndMask struct {
	Addr uint32
	Mask uint32
}

type fwpV6AddrAndMask struct {
	Addr         [16]byte
	PrefixLength uint8
	_            [3]byte
}

type fwpValue0 struct {
	Type  uint32
	_     [4]byte
	Value uint64
}

type fwpmFilterCondition0 struct {
	FieldKey       winGUID
	MatchType      uint32
	_              [4]byte
	ConditionValue fwpValue0
}

type fwpmAction0 struct {
	Type       uint32
	FilterType winGUID
}

type fwpmSession0 struct {
	SessionKey           winGUID
	DisplayData          fwpmDisplayData0
	Flags                uint32
	TxnWaitTimeoutInMSec uint32
	ProcessId            uint32
	_                    [4]byte
	Sid                  uintptr
	Username             *uint16
	KernelMode           uint32
	_                    [4]byte
}

type fwpmSubLayer0 struct {
	SubLayerKey  winGUID
	DisplayData  fwpmDisplayData0
	Flags        uint32
	_            [4]byte
	ProviderKey  *winGUID
	ProviderData fwpByteBlob
	Weight       uint16
	_            [6]byte
}

type fwpmFilter0 struct {
	FilterKey           winGUID
	DisplayData         fwpmDisplayData0
	Flags               uint32
	_                   [4]byte
	ProviderKey         *winGUID
	ProviderData        fwpByteBlob
	LayerKey            winGUID
	SubLayerKey         winGUID
	Weight              fwpValue0
	NumFilterConditions uint32
	_                   [4]byte
	FilterCondition     *fwpmFilterCondition0
	Action              fwpmAction0
	_                   [4]byte
	ProviderContextKey  winGUID // union { UINT64 rawContext; GUID providerContextKey } is 16 bytes
	Reserved            *winGUID
	FilterId            uint64
	EffectiveWeight     fwpValue0
}

var (
	// OzeVPN WFP SubLayer GUID prefix. Each dynamic session gets its own random tail (see
	// newSessionSubLayerGUID) so that, during an in-place update, the outgoing and incoming
	// instances can both hold a fail-closed session at once: a fixed key would make the second
	// FwpmSubLayerAdd0 fail with FWP_E_ALREADY_EXISTS and push it onto the netsh fallback.
	ozeSubLayerGUID = winGUID{0x7f4b2c91, 0x8e12, 0x4d3a, [8]byte{0x9a, 0x4c, 0x62, 0x0e, 0x77, 0x62, 0x00, 0x01}}
	// activeSubLayerGUID is the key of the sublayer owned by this process's current session.
	activeSubLayerGUID = ozeSubLayerGUID

	// Official Windows SDK WFP Layer & Condition GUIDs
	fwpmLayerALEAuthConnectV4    = winGUID{0xc38d57d1, 0x05a7, 0x4c33, [8]byte{0x90, 0x4f, 0x7f, 0xbc, 0xee, 0xe6, 0x0e, 0x82}}
	fwpmLayerALEAuthConnectV6    = winGUID{0x4a72393b, 0x319f, 0x44bc, [8]byte{0x84, 0xc3, 0xba, 0x54, 0xdc, 0xb3, 0xb6, 0xb4}}
	fwpmConditionFlags           = winGUID{0x632ce23b, 0x5167, 0x435c, [8]byte{0x86, 0xd7, 0xe9, 0x03, 0x68, 0x4a, 0xa8, 0x0c}}
	fwpmConditionIPLocalAddress  = winGUID{0xd9ee00de, 0xc1ef, 0x4617, [8]byte{0xbf, 0xe3, 0xff, 0xd8, 0xf5, 0xa0, 0x89, 0x57}}
	fwpmConditionIPRemoteAddress = winGUID{0xb235ae9a, 0x1d64, 0x49b8, [8]byte{0xa4, 0x4c, 0x5f, 0xf3, 0xd9, 0x09, 0x50, 0x45}}
	fwpmConditionIPProtocol      = winGUID{0x3971ef2b, 0x623e, 0x4f9a, [8]byte{0x8c, 0xb1, 0x6e, 0x79, 0xb8, 0x06, 0xb9, 0xa7}}
	fwpmConditionIPLocalPort     = winGUID{0x0c1ba1af, 0x5765, 0x453f, [8]byte{0xaf, 0x22, 0xa8, 0xf7, 0x91, 0xac, 0x77, 0x5b}}
	fwpmConditionALEAppID        = winGUID{0xd78e1e87, 0x8644, 0x4ea5, [8]byte{0x94, 0x37, 0xd8, 0x09, 0xec, 0xef, 0xc9, 0x71}}

	fwpuclntDLL               = syscall.NewLazyDLL("fwpuclnt.dll")
	procFwpmEngineOpen0       = fwpuclntDLL.NewProc("FwpmEngineOpen0")
	procFwpmEngineClose0      = fwpuclntDLL.NewProc("FwpmEngineClose0")
	procFwpmTransactionBegin  = fwpuclntDLL.NewProc("FwpmTransactionBegin0")
	procFwpmTransactionCommit = fwpuclntDLL.NewProc("FwpmTransactionCommit0")
	procFwpmTransactionAbort  = fwpuclntDLL.NewProc("FwpmTransactionAbort0")
	procFwpmSubLayerAdd0      = fwpuclntDLL.NewProc("FwpmSubLayerAdd0")
	procFwpmFilterAdd0        = fwpuclntDLL.NewProc("FwpmFilterAdd0")
	procFwpmGetAppIdFromFile  = fwpuclntDLL.NewProc("FwpmGetAppIdFromFileName0")
	procFwpmFreeMemory0       = fwpuclntDLL.NewProc("FwpmFreeMemory0")

	wfpEngineHandle uintptr
)

func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func parseIPv4CIDR(cidr string) (fwpV4AddrAndMask, bool) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil || ip == nil {
		return fwpV4AddrAndMask{}, false
	}
	v4 := ip.To4()
	if v4 == nil || len(ipNet.Mask) != 4 {
		return fwpV4AddrAndMask{}, false
	}
	return fwpV4AddrAndMask{
		Addr: binary.BigEndian.Uint32(v4),
		Mask: binary.BigEndian.Uint32(ipNet.Mask),
	}, true
}

func parseIPv6CIDR(cidr string) (fwpV6AddrAndMask, bool) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil || ip == nil || ip.To4() != nil {
		return fwpV6AddrAndMask{}, false
	}
	v6 := ip.To16()
	if v6 == nil {
		return fwpV6AddrAndMask{}, false
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 128 {
		return fwpV6AddrAndMask{}, false
	}
	var out fwpV6AddrAndMask
	copy(out.Addr[:], v6)
	out.PrefixLength = uint8(ones)
	return out, true
}

// newSessionSubLayerGUID keeps the OzeVPN prefix (Data1-Data3) and randomizes Data4.
func newSessionSubLayerGUID() winGUID {
	g := ozeSubLayerGUID
	if _, err := rand.Read(g.Data4[:]); err != nil {
		return ozeSubLayerGUID
	}
	return g
}

func enableNativeWFPLocked(opts Options) error {
	disableNativeWFPLocked()
	activeSubLayerGUID = newSessionSubLayerGUID()

	sess := fwpmSession0{
		DisplayData: fwpmDisplayData0{
			Name:        utf16Ptr("OzeVPN Fail-Closed Kill Switch Session"),
			Description: utf16Ptr("Dynamic WFP session isolating outbound traffic to OzeVPN tunnel"),
		},
		Flags: fwpmSessionFlagDynamic,
	}
	var handle uintptr
	r1, _, _ := procFwpmEngineOpen0.Call(
		0,
		uintptr(rpcCAuthnWinNT),
		0,
		uintptr(unsafe.Pointer(&sess)),
		uintptr(unsafe.Pointer(&handle)),
	)
	if r1 != 0 || handle == 0 {
		return fmt.Errorf("FwpmEngineOpen0 failed: 0x%x", r1)
	}

	r1, _, _ = procFwpmTransactionBegin.Call(handle, 0)
	if r1 != 0 {
		_, _, _ = procFwpmEngineClose0.Call(handle)
		return fmt.Errorf("FwpmTransactionBegin0 failed: 0x%x", r1)
	}

	commitOK := false
	defer func() {
		if !commitOK {
			_, _, _ = procFwpmTransactionAbort.Call(handle)
			_, _, _ = procFwpmEngineClose0.Call(handle)
		}
	}()

	subLayer := fwpmSubLayer0{
		SubLayerKey: activeSubLayerGUID,
		DisplayData: fwpmDisplayData0{
			Name:        utf16Ptr("OzeVPN Kill Switch SubLayer"),
			Description: utf16Ptr("High-weight fail-closed sublayer overriding pre-existing Allow rules"),
		},
		Weight: 0xFFFF,
	}
	r1, _, _ = procFwpmSubLayerAdd0.Call(handle, uintptr(unsafe.Pointer(&subLayer)), 0)
	if r1 != 0 {
		return fmt.Errorf("FwpmSubLayerAdd0 failed: 0x%x", r1)
	}

	// 1. Permit loopback on IPv4 & IPv6
	loopCond := []fwpmFilterCondition0{{
		FieldKey:  fwpmConditionFlags,
		MatchType: fwpMatchFlagsAllSet,
		ConditionValue: fwpValue0{
			Type:  fwpUint32,
			Value: fwpConditionFlagLoopback,
		},
	}}
	if err := addWFPFilter(handle, "OzeVPN-WFP-Permit-Loopback-v4", fwpmLayerALEAuthConnectV4, fwpActionPermit, 10, loopCond); err != nil {
		return err
	}
	if err := addWFPFilter(handle, "OzeVPN-WFP-Permit-Loopback-v6", fwpmLayerALEAuthConnectV6, fwpActionPermit, 10, loopCond); err != nil {
		return err
	}

	// 2. Permit DHCPv4 (UDP 68) and DHCPv6 (UDP 546) so physical link lease never drops
	if err := addWFPFilter(handle, "OzeVPN-WFP-Permit-DHCP-v4", fwpmLayerALEAuthConnectV4, fwpActionPermit, 10, []fwpmFilterCondition0{
		{FieldKey: fwpmConditionIPProtocol, MatchType: fwpMatchEqual, ConditionValue: fwpValue0{Type: fwpUint8, Value: ipProtoUDP}},
		{FieldKey: fwpmConditionIPLocalPort, MatchType: fwpMatchEqual, ConditionValue: fwpValue0{Type: fwpUint16, Value: 68}},
	}); err != nil {
		return err
	}
	if err := addWFPFilter(handle, "OzeVPN-WFP-Permit-DHCP-v6", fwpmLayerALEAuthConnectV6, fwpActionPermit, 10, []fwpmFilterCondition0{
		{FieldKey: fwpmConditionIPProtocol, MatchType: fwpMatchEqual, ConditionValue: fwpValue0{Type: fwpUint8, Value: ipProtoUDP}},
		{FieldKey: fwpmConditionIPLocalPort, MatchType: fwpMatchEqual, ConditionValue: fwpValue0{Type: fwpUint16, Value: 546}},
	}); err != nil {
		return err
	}

	// 3. Permit TUN subnets + optional LAN ranges from deterministic BuildRules
	rules := BuildRules(opts)
	var appBlobs []uintptr
	defer func() {
		for _, b := range appBlobs {
			tmp := b
			_, _, _ = procFwpmFreeMemory0.Call(uintptr(unsafe.Pointer(&tmp)))
		}
	}()

	for _, r := range rules {
		if r.LocalIP != "" {
			if m4, ok := parseIPv4CIDR(r.LocalIP); ok {
				cond := []fwpmFilterCondition0{{
					FieldKey:       fwpmConditionIPLocalAddress,
					MatchType:      fwpMatchEqual,
					ConditionValue: fwpValue0{Type: fwpV4AddrMask, Value: uint64(uintptr(unsafe.Pointer(&m4)))},
				}}
				err := addWFPFilter(handle, "WFP-"+r.Name, fwpmLayerALEAuthConnectV4, fwpActionPermit, 10, cond)
				runtime.KeepAlive(&m4)
				if err != nil {
					return err
				}
			} else if m6, ok := parseIPv6CIDR(r.LocalIP); ok {
				cond := []fwpmFilterCondition0{{
					FieldKey:       fwpmConditionIPLocalAddress,
					MatchType:      fwpMatchEqual,
					ConditionValue: fwpValue0{Type: fwpV6AddrMask, Value: uint64(uintptr(unsafe.Pointer(&m6)))},
				}}
				err := addWFPFilter(handle, "WFP-"+r.Name, fwpmLayerALEAuthConnectV6, fwpActionPermit, 10, cond)
				runtime.KeepAlive(&m6)
				if err != nil {
					return err
				}
			}
		}
		if r.RemoteIP != "" && r.RemoteIP != "127.0.0.0/8" && r.RemoteIP != "::1/128" {
			if m4, ok := parseIPv4CIDR(r.RemoteIP); ok {
				cond := []fwpmFilterCondition0{{
					FieldKey:       fwpmConditionIPRemoteAddress,
					MatchType:      fwpMatchEqual,
					ConditionValue: fwpValue0{Type: fwpV4AddrMask, Value: uint64(uintptr(unsafe.Pointer(&m4)))},
				}}
				err := addWFPFilter(handle, "WFP-"+r.Name, fwpmLayerALEAuthConnectV4, fwpActionPermit, 10, cond)
				runtime.KeepAlive(&m4)
				if err != nil {
					return err
				}
			} else if m6, ok := parseIPv6CIDR(r.RemoteIP); ok {
				cond := []fwpmFilterCondition0{{
					FieldKey:       fwpmConditionIPRemoteAddress,
					MatchType:      fwpMatchEqual,
					ConditionValue: fwpValue0{Type: fwpV6AddrMask, Value: uint64(uintptr(unsafe.Pointer(&m6)))},
				}}
				err := addWFPFilter(handle, "WFP-"+r.Name, fwpmLayerALEAuthConnectV6, fwpActionPermit, 10, cond)
				runtime.KeepAlive(&m6)
				if err != nil {
					return err
				}
			}
		}
		if r.Program != "" {
			var blobPtr uintptr
			progPtr := utf16Ptr(r.Program)
			ret, _, _ := procFwpmGetAppIdFromFile.Call(uintptr(unsafe.Pointer(progPtr)), uintptr(unsafe.Pointer(&blobPtr)))
			runtime.KeepAlive(progPtr)
			if ret != 0 || blobPtr == 0 {
				continue
			}
			appBlobs = append(appBlobs, blobPtr)
			cond := []fwpmFilterCondition0{{
				FieldKey:       fwpmConditionALEAppID,
				MatchType:      fwpMatchEqual,
				ConditionValue: fwpValue0{Type: fwpByteBlobType, Value: uint64(blobPtr)},
			}}
			if err := addWFPFilter(handle, "WFP-"+r.Name+"-v4", fwpmLayerALEAuthConnectV4, fwpActionPermit, 10, cond); err != nil {
				return err
			}
			if err := addWFPFilter(handle, "WFP-"+r.Name+"-v6", fwpmLayerALEAuthConnectV6, fwpActionPermit, 10, cond); err != nil {
				return err
			}
		}
	}

	// 4. Fail-closed catch-all BLOCK rules at weight 1 on BOTH IPv4 and IPv6.
	// Because these live in our dedicated sublayer (0xFFFF), they override any pre-existing
	// Windows Firewall Allow rules outside OzeVPN's allowlist.
	if err := addWFPFilter(handle, "OzeVPN-WFP-Block-All-v4", fwpmLayerALEAuthConnectV4, fwpActionBlock, 1, nil); err != nil {
		return err
	}
	if err := addWFPFilter(handle, "OzeVPN-WFP-Block-All-v6", fwpmLayerALEAuthConnectV6, fwpActionBlock, 1, nil); err != nil {
		return err
	}

	r1, _, _ = procFwpmTransactionCommit.Call(handle)
	if r1 != 0 {
		return fmt.Errorf("FwpmTransactionCommit0 failed: 0x%x", r1)
	}
	commitOK = true
	wfpEngineHandle = handle
	return nil
}

func addWFPFilter(handle uintptr, name string, layer winGUID, action uint32, weight uint64, conds []fwpmFilterCondition0) error {
	w := weight
	namePtr := utf16Ptr(name)
	f := fwpmFilter0{
		DisplayData: fwpmDisplayData0{
			Name: namePtr,
		},
		LayerKey:    layer,
		SubLayerKey: activeSubLayerGUID,
		Weight: fwpValue0{
			Type:  fwpUint64,
			Value: uint64(uintptr(unsafe.Pointer(&w))),
		},
		Action: fwpmAction0{
			Type: action,
		},
	}
	if len(conds) > 0 {
		f.NumFilterConditions = uint32(len(conds))
		f.FilterCondition = &conds[0]
	}
	var id uint64
	r1, _, _ := procFwpmFilterAdd0.Call(handle, uintptr(unsafe.Pointer(&f)), 0, uintptr(unsafe.Pointer(&id)))
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(&w)
	runtime.KeepAlive(conds)
	runtime.KeepAlive(&f)
	if r1 != 0 {
		return fmt.Errorf("FwpmFilterAdd0(%s) failed: 0x%x", name, r1)
	}
	return nil
}

func disableNativeWFPLocked() {
	if wfpEngineHandle != 0 {
		_, _, _ = procFwpmEngineClose0.Call(wfpEngineHandle)
		wfpEngineHandle = 0
	}
}

func isNativeWFPActiveLocked() bool {
	return wfpEngineHandle != 0
}
