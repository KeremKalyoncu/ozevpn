//go:build !windows

package tray

type VisualState int

const (
	StateDisconnected VisualState = iota
	StateConnecting
	StateConnected
)

type Options struct {
	GetState            func() (connected bool, tooltip string)
	GetVisualState      func() (state VisualState, tooltip string)
	OnOpenPanel         func()
	OnToggleConnect     func()
	OnEmergencyReset    func()
	OnPowerResume       func()
	OnPowerSuspend      func()
	OnQuit              func()
	OnNotificationClick func()
}

type Tray struct{}

func Start(opts Options) *Tray { return &Tray{} }

// AskOpenPanel is false outside Windows.
func AskOpenPanel() bool { return false }

func (t *Tray) Stop()                          {}
func (t *Tray) Notify(title, text string) bool { return false }
