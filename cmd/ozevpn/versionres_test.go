package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"ozevpn/internal/server"
)

// The .syso is generated from assets/ozevpn.rc with windres and committed; a
// release that bumps only the .rc ships an exe whose Properties show the old
// version (v6.3.0 went out as 6.2.5.0). Both must follow server.AppVersion.

func wantVersion(t *testing.T) (dotted, short string, nums [4]uint16) {
	t.Helper()
	v := strings.TrimPrefix(server.AppVersion, "v")
	if _, err := fmt.Sscanf(v, "%d.%d.%d", &nums[0], &nums[1], &nums[2]); err != nil {
		t.Fatalf("AppVersion %q: %v", server.AppVersion, err)
	}
	return v + ".0", fmt.Sprintf("v%d.%d", nums[0], nums[1]), nums
}

func TestVersionResourceRCMatchesAppVersion(t *testing.T) {
	dotted, short, nums := wantVersion(t)
	rc, err := os.ReadFile("../../assets/ozevpn.rc")
	if err != nil {
		t.Fatal(err)
	}
	commas := fmt.Sprintf("%d,%d,%d,%d", nums[0], nums[1], nums[2], nums[3])
	for _, key := range []string{"FILEVERSION", "PRODUCTVERSION"} {
		m := regexp.MustCompile(`(?m)^` + key + `\s+(\S+)`).FindSubmatch(rc)
		if m == nil || string(m[1]) != commas {
			t.Errorf("ozevpn.rc %s = %q, want %s", key, m, commas)
		}
	}
	for _, key := range []string{"FileVersion", "ProductVersion"} {
		if !regexp.MustCompile(`"` + key + `",\s+"` + regexp.QuoteMeta(dotted) + `"`).Match(rc) {
			t.Errorf("ozevpn.rc %s is not %q", key, dotted)
		}
	}
	if !regexp.MustCompile(`"FileDescription",\s+"OzeVPN ` + regexp.QuoteMeta(short) + ` `).Match(rc) {
		t.Errorf("ozevpn.rc FileDescription does not start with OzeVPN %s", short)
	}
}

func TestVersionResourceSysoMatchesAppVersion(t *testing.T) {
	dotted, short, nums := wantVersion(t)
	syso, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}

	// VS_FIXEDFILEINFO: signature, struct version, then FileVersionMS/LS and
	// ProductVersionMS/LS (major<<16|minor, patch<<16|build).
	i := bytes.Index(syso, []byte{0xBD, 0x04, 0xEF, 0xFE})
	if i < 0 || i+24 > len(syso) {
		t.Fatal("VS_FIXEDFILEINFO not found")
	}
	ms := uint32(nums[0])<<16 | uint32(nums[1])
	ls := uint32(nums[2])<<16 | uint32(nums[3])
	for j, name := range []string{"FileVersionMS", "FileVersionLS", "ProductVersionMS", "ProductVersionLS"} {
		want := ms
		if j%2 == 1 {
			want = ls
		}
		if got := binary.LittleEndian.Uint32(syso[i+8+4*j:]); got != want {
			t.Errorf("%s = %#08x, want %#08x", name, got, want)
		}
	}

	for _, key := range []string{"FileVersion", "ProductVersion"} {
		if got := sysoString(syso, key); got != dotted {
			t.Errorf("syso %s = %q, want %q", key, got, dotted)
		}
	}
	if got := sysoString(syso, "FileDescription"); !strings.HasPrefix(got, "OzeVPN "+short+" ") {
		t.Errorf("syso FileDescription = %q, want prefix OzeVPN %s", got, short)
	}
}

// sysoString returns the value of a StringFileInfo entry: the UTF-16 key, its
// NUL, zero padding to a 4-byte boundary, then the NUL-terminated UTF-16
// value. The padding is skipped as NUL chars since every value is non-empty.
func sysoString(b []byte, key string) string {
	k := utf16le(key + "\x00")
	i := bytes.Index(b, k)
	if i < 0 {
		return ""
	}
	i += len(k)
	var u []uint16
	for ; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 && len(u) == 0 {
			continue
		}
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

func utf16le(s string) []byte {
	var out []byte
	for _, c := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, c)
	}
	return out
}
