package server

import (
	"net/url"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
)

// ConfigStore is the consumer-side interface for configuration persistence used by the HTTP control plane.
type ConfigStore interface {
	Get() config.Config
	Update(fn func(*config.Config)) error
}

// TunnelEngine is the consumer-side interface for tunnel lifecycle and status operations used by the HTTP control plane.
type TunnelEngine interface {
	Status() engine.EngineState
	Start(cfg config.Config) ([]string, error)
	Stop()
	EmergencyReset()
	ReloadRouting(cfg config.Config) (string, error)
	RotateTorIdentity() (string, error)
	TorGeoFiles() (consensus, geoip string)
	ProbeProxies() map[config.Route]*url.URL
	OpSeq() uint64
	StopForHandoff() (killSwitchHeld bool)
}
