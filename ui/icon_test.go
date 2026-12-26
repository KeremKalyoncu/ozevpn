package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

// Windows takes the window and taskbar icon from the program's icon resource (Wails looks for
// it first). Without it a single large picture is shrunk roughly and looks blurred.
func TestProgramCarriesTheIconInEverySize(t *testing.T) {
	syso, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	ico, err := os.ReadFile("icon.ico")
	if err != nil {
		t.Fatal(err)
	}
	have := map[int]bool{}
	for i := range int(binary.LittleEndian.Uint16(ico[4:])) {
		entry := ico[6+16*i:]
		size := int(entry[0])
		if size == 0 {
			size = 256
		}
		have[size] = true
		length, at := binary.LittleEndian.Uint32(entry[8:]), binary.LittleEndian.Uint32(entry[12:])
		if !bytes.Contains(syso, ico[at:at+length]) {
			t.Errorf("the %d px picture is not in the resource: regenerate it (see main.go)", size)
		}
	}
	// 100 %, 125 %, 150 %, 200 % and 250 % of the small and large system sizes, and Explorer's.
	for _, size := range []int{16, 20, 24, 32, 40, 48, 64, 256} {
		if !have[size] {
			t.Errorf("icon.ico has no %d px picture", size)
		}
	}
}
