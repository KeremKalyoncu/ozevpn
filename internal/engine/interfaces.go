package engine

import (
	"ozevpn/internal/config"
	"ozevpn/internal/killswitch"
	"ozevpn/internal/warp"
)

// WarpController abstracts external Cloudflare WARP CLI control so Manager can be unit-tested without OS binaries.
type WarpController interface {
	Status() warp.StatusInfo
	BinaryDir() string
	ApplyAndConnect(cfg config.Config) ([]string, error)
	Disconnect() error
}

// KillSwitchController abstracts OS firewall / WFP kill-switch operations so Manager can be unit-tested fail-closed.
type KillSwitchController interface {
	Enable(opts killswitch.Options) error
	Disable() error
	IsActive() bool
	EngineMode() string
	DefaultWarpServiceExe() string
}

type systemKillSwitch struct{}

func (systemKillSwitch) Enable(opts killswitch.Options) error { return killswitch.Enable(opts) }
func (systemKillSwitch) Disable() error                       { return killswitch.Disable() }
func (systemKillSwitch) IsActive() bool                       { return killswitch.IsActive() }
func (systemKillSwitch) EngineMode() string                   { return killswitch.EngineMode() }
func (systemKillSwitch) DefaultWarpServiceExe() string        { return killswitch.DefaultWarpServiceExe() }

func (m *Manager) killSwitch() KillSwitchController {
	if m.ks == nil {
		return systemKillSwitch{}
	}
	return m.ks
}
