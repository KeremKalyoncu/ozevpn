package panel

import "time"

// NoticeOptions configures the notification card at the bottom right of the screen.
type NoticeOptions struct {
	// OnClick runs when the card is clicked (not its close button).
	OnClick func()
	// Sound and MuteFullscreen read the user's settings; nil means on.
	Sound, MuteFullscreen func() bool

	// Set by tests only.
	theme      string
	lasts      time.Duration
	fullscreen func() bool
	play       func()
	hovered    func(hwnd uintptr) bool
}
