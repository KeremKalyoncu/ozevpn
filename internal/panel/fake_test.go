package panel

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/probe"
	"ozevpn/internal/server"
)

// fakeTunnel connects after a second without touching the network.
type fakeTunnel struct {
	mu        sync.Mutex
	state     string
	connected time.Time
	startErr  error
	reloads   int
}

func (f *fakeTunnel) set(state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state, f.connected = state, time.Now()
}

func (f *fakeTunnel) Status() engine.EngineState {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := engine.EngineState{State: f.state, IsAdmin: true, SingBoxReady: true}
	if f.state == "Connected" {
		up := int64(time.Since(f.connected).Seconds())
		st.Running, st.UptimeSec = true, up
		st.DownBytesPerSec, st.UpBytesPerSec = 1_200_000+up%7*350_000, 90_000+up%5*40_000
	}
	return st
}

func (f *fakeTunnel) Start(config.Config) ([]string, error) {
	f.set("Connecting")
	time.Sleep(time.Second)
	if f.startErr != nil {
		f.set("Disconnected")
		return nil, f.startErr
	}
	f.set("Connected")
	return nil, nil
}
func (f *fakeTunnel) Stop()           { f.set("Disconnected") }
func (f *fakeTunnel) EmergencyReset() { f.Stop() }
func (f *fakeTunnel) ReloadRouting(config.Config) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloads++
	return "", nil
}
func (f *fakeTunnel) RotateTorIdentity() (string, error)      { return "", nil }
func (f *fakeTunnel) TorGeoFiles() (string, string)           { return "", "" }
func (f *fakeTunnel) ProbeProxies() map[config.Route]*url.URL { return nil }
func (f *fakeTunnel) OpSeq() uint64                           { return 0 }
func (f *fakeTunnel) StopForHandoff() bool                    { return false }

type fakeStore struct {
	mu  sync.Mutex
	cfg config.Config
}

func (s *fakeStore) Get() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *fakeStore) Update(fn func(*config.Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	return nil
}

const fakeToken = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// fakeAPI is the real API handler, session token included, over the stand-in tunnel; only the
// endpoint that would reach the internet is replaced.
func fakeAPI(addr string, tunnel *fakeTunnel, store *fakeStore) http.Handler {
	api := server.NewHandler(server.Options{Store: store, Engine: tunnel, ListenAddr: addr, SessionToken: fakeToken})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/probe" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(probe.Report{Targets: []probe.TargetResult{{Name: "Cloudflare", Reachable: true, LatencyMS: 31}}})
			return
		}
		api.ServeHTTP(w, r)
	})
}
