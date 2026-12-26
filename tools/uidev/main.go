// Command uidev is a fake core for working on the interface: the real control plane with an engine
// that only pretends (see fake.go). It never touches the network settings, sing-box or a running OzeVPN.
package main

import (
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/server"
)

type fakeEngine struct {
	mu    sync.Mutex
	state string
	since time.Time
	delay time.Duration
	err   string
	worst bool
}

func (f *fakeEngine) setError(text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = text
	if text != "" {
		f.state = "Disconnected"
	}
}

func (f *fakeEngine) Status() engine.EngineState {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := engine.EngineState{State: f.state, Running: f.state == "Connected", IsAdmin: true, SingBoxReady: true, LastError: f.err}
	if st.Running {
		st.UptimeSec = int64(time.Since(f.since).Seconds())
		if f.worst { // weeks of uptime and terabytes of traffic
			st.UptimeSec, st.UpBytesPerSec, st.DownBytesPerSec = 3_000_000, 119_000_000, 119_000_000
			st.TotalUpBytes, st.TotalDownBytes = 1<<43, 1<<44
			st.LANShareAddr = "[fd12:3456:789a:bcde:f012:3456:789a:bcde]:10808"
		}
	}
	return st
}

func (f *fakeEngine) setWorst(worst bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.worst = worst
}

func (f *fakeEngine) set(state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state, f.since = state, time.Now()
}

func (f *fakeEngine) Start(config.Config) ([]string, error) {
	f.set("Connecting")
	time.Sleep(f.delay)
	f.set("Connected")
	return nil, nil
}
func (f *fakeEngine) Stop()                                       { f.set("Disconnected") }
func (f *fakeEngine) EmergencyReset()                             { f.set("Disconnected") }
func (f *fakeEngine) ReloadRouting(config.Config) (string, error) { return "ok", nil }
func (f *fakeEngine) RotateTorIdentity() (string, error)          { return "ok", nil }
func (f *fakeEngine) TorGeoFiles() (string, string)               { return "", "" }
func (f *fakeEngine) ProbeProxies() map[config.Route]*url.URL     { return nil }
func (f *fakeEngine) OpSeq() uint64                               { return 0 }
func (f *fakeEngine) StopForHandoff() bool                        { return false }

func main() {
	dir := flag.String("dir", "", "veri klasörü (ozevpn.json ve oturum anahtarı buraya yazılır)")
	addr := flag.String("addr", "127.0.0.1:7799", "dinlenecek yerel adres")
	noAuth := flag.Bool("noauth", false, "anahtarsız (sayfayı düz tarayıcıda denemek için)")
	connected := flag.Bool("connected", false, "bağlı durumda başla")
	flag.Parse()
	if *dir == "" {
		log.Fatal("-dir gerekli")
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		log.Fatal(err)
	}
	store, err := config.NewStore(filepath.Join(*dir, "ozevpn.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := store.Update(func(c *config.Config) { c.ListenAddr = *addr }); err != nil {
		log.Fatal(err)
	}
	token := ""
	if !*noAuth {
		token = server.GenerateSessionToken()
		if err := os.WriteFile(filepath.Join(*dir, ".ozevpn_token"), []byte(token), 0o600); err != nil {
			log.Fatal(err)
		}
	}
	eng := &fakeEngine{state: "Disconnected", delay: 4 * time.Second}
	if *connected {
		eng.set("Connected")
	}
	fake := &fakes{store: store, eng: eng, calls: map[string]int{}}
	srv := &http.Server{
		Addr:              *addr,
		ReadHeaderTimeout: 10 * time.Second,
		Handler:           fake.wrap(server.NewHandler(server.Options{Store: store, Engine: eng, SessionToken: token, ListenAddr: *addr})),
	}
	log.Printf("sahte çekirdek: http://%s/app/main.html", *addr)
	log.Fatal(srv.ListenAndServe())
}
