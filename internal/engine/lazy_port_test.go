package engine

import "testing"

// Start() builds the sing-box config right after preparing the exits, so tor-eu has to point at the
// lazy proxy by then: at the sleeping Tor's own port every Europe connection is refused.
func TestLazyTorPortIsUsedAsSoonAsProxyStarts(t *testing.T) {
	m := &Manager{torPort: defaultTorPort}
	if !m.startLazyTorLocked("tor.exe", false, func(string) {}) {
		t.Fatal("lazy proxy did not start")
	}
	defer m.lazyTor.close()
	if got := m.activeTorOutboundPort(); got != m.lazyTor.port {
		t.Fatalf("outbound port = %d, want the lazy proxy's %d", got, m.lazyTor.port)
	}
}
