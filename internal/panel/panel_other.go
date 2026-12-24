//go:build !windows

package panel

import "errors"

// Options configures the window (Windows only).
type Options struct {
	URL, Token string
	Version    string
	OnAdvanced func()
	OnClosed   func()
}

// Panel is a no-op outside Windows.
type Panel struct{}

// New returns a Panel that cannot be shown.
func New(Options) *Panel { return &Panel{} }

// Show always fails, so the caller opens the web panel.
func (*Panel) Show() error { return errors.New("the native panel needs Windows") }

// Close does nothing outside Windows.
func (*Panel) Close() {}
