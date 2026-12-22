//go:build !windows

// Package appwin gives the control panel window its own Windows identity; it is a no-op on
// other platforms.
package appwin

import "time"

// AppID is OzeVPN's AppUserModelID (Windows only).
const AppID = "KeremKalyoncu.OzeVPN"

// Brander is a no-op outside Windows.
type Brander struct{}

// Start returns a no-op Brander.
func Start(string, func()) *Brander { return &Brander{} }

// Kick does nothing outside Windows.
func (*Brander) Kick() {}

// Stop does nothing outside Windows.
func (*Brander) Stop() {}

// ClosePanel does nothing outside Windows.
func ClosePanel(string) int { return 0 }

// FindPanels finds nothing outside Windows.
func FindPanels(string) []uintptr { return nil }

// FocusPanel reports no open panel outside Windows.
func FocusPanel(string) bool { return false }

// ClosePanelWindows does nothing outside Windows.
func ClosePanelWindows(string) int { return 0 }

// AllowForeground does nothing outside Windows.
func AllowForeground() {}

// WaitPanel reports no panel outside Windows.
func WaitPanel(string, time.Duration) bool { return false }
