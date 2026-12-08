package installer

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerPathsAndEscapePS(t *testing.T) {
	p := DefaultInstallPath()
	if !strings.HasSuffix(strings.ToLower(p), filepath.Join("ozevpn", "ozevpn.exe")) {
		t.Fatalf("unexpected default install path: %q", p)
	}
	if got := escapePS("C:\\User's\\App"); got != "C:\\User''s\\App" {
		t.Fatalf("escapePS failed: %q", got)
	}
	st := GetStatus()
	if st.InstallPath == "" || st.ElevatedInstallPath == "" {
		t.Fatal("expected non-empty InstallPath and ElevatedInstallPath in GetStatus")
	}
	ep := ElevatedInstallPath()
	if !strings.HasSuffix(strings.ToLower(ep), filepath.Join("ozevpn", "ozevpn.exe")) {
		t.Fatalf("unexpected elevated install path: %q", ep)
	}
	if !parseTaskQueryOutput("TaskName: \\OzeVPN\r\nStatus: Ready\r\n") {
		t.Fatal("expected parseTaskQueryOutput to match \\OzeVPN")
	}
	if parseTaskQueryOutput("ERROR: The system cannot find the file specified.") {
		t.Fatal("expected parseTaskQueryOutput to reject error output")
	}
}

func TestCopyFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.bin")
	dst := filepath.Join(dir, "dst.bin")
	if err := os.WriteFile(src, []byte("ozevpn-payload"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copyFile failed: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "ozevpn-payload" {
		t.Fatalf("copyFile content mismatch: %q err=%v", string(got), err)
	}
}

func TestTaskXMLIsWellFormedAndEscaped(t *testing.T) {
	exe := `C:\Program Files\Oze & VPN\OzeVPN.exe`
	for _, logon := range []bool{true, false} {
		doc := taskXML(exe, "-silent -autoconnect", "S-1-5-21-1-2-3-1001", logon)
		// encoding/xml cannot switch to UTF-16 itself; the text is ASCII-compatible here.
		doc = strings.Replace(doc, `encoding="UTF-16"`, `encoding="UTF-8"`, 1)
		var task struct {
			Triggers *struct {
				Logon struct {
					UserID string `xml:"UserId"`
				} `xml:"LogonTrigger"`
			} `xml:"Triggers"`
			RunLevel string `xml:"Principals>Principal>RunLevel"`
			Command  string `xml:"Actions>Exec>Command"`
			Args     string `xml:"Actions>Exec>Arguments"`
			Priority int    `xml:"Settings>Priority"`
		}
		if err := xml.Unmarshal([]byte(doc), &task); err != nil {
			t.Fatalf("task XML does not parse (logon=%v): %v\n%s", logon, err, doc)
		}
		if task.Command != exe || task.Args != "-silent -autoconnect" {
			t.Fatalf("command/args round-trip failed: %q %q", task.Command, task.Args)
		}
		if task.RunLevel != "HighestAvailable" || task.Priority != 4 {
			t.Fatalf("run level %q priority %d", task.RunLevel, task.Priority)
		}
		if logon != (task.Triggers != nil) {
			t.Fatalf("logon=%v but triggers present=%v", logon, task.Triggers != nil)
		}
	}
}

func TestUTF16LEHasBOM(t *testing.T) {
	b := utf16LE("Aş")
	if len(b) != 6 || b[0] != 0xFF || b[1] != 0xFE || b[2] != 'A' || b[3] != 0 || b[4] != 0x5F || b[5] != 0x01 {
		t.Fatalf("unexpected encoding: % x", b)
	}
}

func TestLaunchMarkerRoundTrip(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if v, p := readLaunchMarker(); v != "" || p != "" {
		t.Fatalf("expected empty marker, got %q %q", v, p)
	}
	writeLaunchMarker("v6.3.0", `C:\Program Files\OzeVPN\OzeVPN.exe`)
	v, p := readLaunchMarker()
	if v != "v6.3.0" || p != `C:\Program Files\OzeVPN\OzeVPN.exe` {
		t.Fatalf("round trip: %q %q", v, p)
	}
	// A newer launcher must not use the task of an older install (it installs itself via UAC).
	if LaunchTaskTargets("v6.4.0") {
		t.Fatal("newer version must not start an older installed copy")
	}
}
