//go:build !windows

// Package appwin gives the control panel window its own Windows identity; it is a no-op on
// other platforms.
package appwin

// AppID is OzeVPN's AppUserModelID (Windows only).
const AppID = "KeremKalyoncu.OzeVPN"

// Brander is a no-op outside Windows.
type Brander struct{}

// Start returns a no-op Brander.
func Start(string) *Brander { return &Brander{} }

// Kick does nothing outside Windows.
func (*Brander) Kick() {}

// Stop does nothing outside Windows.
func (*Brander) Stop() {}

// ClosePanel does nothing outside Windows.
func ClosePanel(string) int { return 0 }
