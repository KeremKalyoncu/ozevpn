package appwin

import "testing"

func TestCmdlineUsesProfile(t *testing.T) {
	profile := `c:\users\x\appdata\local\ozevpn\ui-profile`
	cases := []struct {
		cmd  string
		want bool
	}{
		{`"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe" --app=http://127.0.0.1:7777/ --user-data-dir=C:\Users\x\AppData\Local\OzeVPN\ui-profile --no-first-run`, true},
		{`msedge.exe --type=renderer "--user-data-dir=C:\Users\x\AppData\Local\OzeVPN\ui-profile" --lang=tr`, true},
		{`msedge.exe --user-data-dir="C:\Users\x\AppData\Local\OzeVPN\ui-profile\Default"`, true},
		{`msedge.exe --user-data-dir=C:\Users\x\AppData\Local\OzeVPN\ui-profile`, true},
		{`msedge.exe --user-data-dir=C:\Users\x\AppData\Local\OzeVPN\ui-profile2`, false},
		{`msedge.exe --profile-directory=Default`, false},
		{`msedge.exe https://example.com/?--user-data-dir=c:\users\x\appdata\local\ozevpn\ui-profileX`, false},
		{``, false},
	}
	for _, c := range cases {
		if got := cmdlineUsesProfile(c.cmd, profile); got != c.want {
			t.Errorf("cmdlineUsesProfile(%q) = %v, want %v", c.cmd, got, c.want)
		}
	}
	if cmdlineUsesProfile(`msedge.exe --user-data-dir=C:\x`, "") {
		t.Error("empty profile must never match")
	}
}

func TestLastPanelClosed(t *testing.T) {
	for _, c := range []struct {
		before, now int
		want        bool
	}{{0, 0, false}, {1, 1, false}, {2, 1, false}, {1, 0, true}, {2, 0, true}, {0, 1, false}} {
		if got := lastPanelClosed(c.before, c.now); got != c.want {
			t.Errorf("lastPanelClosed(%d, %d) = %v, want %v", c.before, c.now, got, c.want)
		}
	}
}
