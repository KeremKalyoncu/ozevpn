package appwin

import "strings"

// cmdlineUsesProfile reports whether a browser command line runs on the given (lower-cased)
// profile directory, e.g. --user-data-dir="C:\Users\x\AppData\Local\OzeVPN\ui-profile".
func cmdlineUsesProfile(cmdline, profile string) bool {
	if profile == "" {
		return false
	}
	lower := strings.ToLower(cmdline)
	i := strings.Index(lower, "--user-data-dir=")
	if i < 0 {
		return false
	}
	val := strings.TrimLeft(lower[i+len("--user-data-dir="):], `"`)
	if !strings.HasPrefix(val, profile) {
		return false
	}
	// The profile must end there, so "...\ui-profile2" does not match "...\ui-profile".
	rest := val[len(profile):]
	return rest == "" || strings.ContainsAny(rest[:1], `"\/ `)
}

// lastPanelClosed reports whether the panel windows seen before are now all gone. A hidden or
// minimized window still exists, so it does not count as closed.
func lastPanelClosed(before, now int) bool { return before > 0 && now == 0 }
