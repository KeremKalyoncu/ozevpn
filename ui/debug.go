//go:build uidebug

package main

import "os"

// Test builds only: lets the end-to-end script drive the real window.
func init() {
	if port := os.Getenv("OZEVPN_UI_DEBUG_PORT"); port != "" {
		browserArgs = []string{"--remote-debugging-port=" + port}
	}
}
