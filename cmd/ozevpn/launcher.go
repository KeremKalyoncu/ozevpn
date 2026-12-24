package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/embedded"
	"ozevpn/internal/installer"
	"ozevpn/internal/server"
	"ozevpn/internal/winapi"
)

// instanceMutexName is held by the running OzeVPN instance for its whole lifetime. A second
// launch sees it and opens that instance's panel instead of starting another server.
const instanceMutexName = `Local\OzeVPN-Instance`

const defaultListenAddr = "127.0.0.1:7777"

// fallbackPortFirst..fallbackPortLast are tried when the configured port belongs to another
// program (7777 is also the default port of game servers such as Terraria).
const (
	fallbackPortFirst = 7778
	fallbackPortLast  = 7799
)

// requireElevation reports whether this launch has to go through the launcher: OzeVPN runs only
// elevated on Windows. Dev builds (go run) are exempt so the source tree stays easy to work on.
func requireElevation() bool {
	return runtime.GOOS == "windows" && buildCommit != "dev" && !winapi.IsElevated()
}

type launchOptions struct {
	cfgPath     string
	tokenPath   string
	addrFlag    string
	noBrowser   bool
	silent      bool
	autoConnect bool
	noTray      bool
	// takeover: started by an older, unelevated OzeVPN during a one-click update. That instance
	// watches this process and rolls the update back if it exits before the new one is healthy.
	takeover bool
}

// runLauncher is what an unelevated OzeVPN.exe does: show the running instance, or start the
// elevated one through the launch task (no prompt), or ask for UAC once. Declining UAC ends the
// program: OzeVPN does not run without administrator rights.
func runLauncher(o launchOptions) {
	wantPanel := !o.noBrowser && !o.silent

	if o.takeover {
		runTakeoverLauncher(o)
		return
	}

	// 1. An instance is already running (or starting): show it.
	if addr, ok := findInstance(o, 0); ok {
		afterInstanceUp(o, addr, wantPanel, o.autoConnect)
		return
	}
	if winapi.InstanceMutexExists(instanceMutexName) {
		if addr, ok := findInstance(o, 15*time.Second); ok {
			afterInstanceUp(o, addr, wantPanel, o.autoConnect)
			return
		}
	}

	exe, err := os.Executable()
	if err != nil {
		winapi.MessageBox("OzeVPN", "OzeVPN başlatılamadı: "+err.Error())
		os.Exit(1)
	}

	// 2. Launch task: starts the protected copy elevated without a UAC prompt. Its arguments are
	// fixed, so launches with -addr or -no-tray go through UAC instead.
	if o.addrFlag == "" && !o.noTray && installer.LaunchTaskTargets(server.AppVersion) {
		if err := installer.RunLaunchTask(); err != nil {
			slog.Warn("launch_task_failed", "error", err.Error())
		} else if addr, ok := findInstance(o, 30*time.Second); ok {
			afterInstanceUp(o, addr, wantPanel, o.autoConnect)
			return
		} else {
			slog.Warn("launch_task_no_instance")
		}
	}

	// 3. First run (or the task is missing / points elsewhere): ask for administrator rights once.
	// The elevated instance installs the launch task, so later launches need no prompt.
	args := []string{"-no-browser"}
	if o.autoConnect {
		args = append(args, "-autoconnect")
	}
	if o.silent {
		args = append(args, "-silent")
	}
	if o.noTray {
		args = append(args, "-no-tray")
	}
	if o.addrFlag != "" {
		args = append(args, "-addr", o.addrFlag)
	}
	if err := winapi.RunAsAdmin(exe, args); err != nil {
		if errors.Is(err, winapi.ErrCancelled) {
			winapi.MessageBox("OzeVPN — Yönetici izni gerekli",
				"OzeVPN tüm sistemi (oyunlar, uygulamalar, Kill Switch) koruyabilmek için yönetici izniyle çalışır.\n\n"+
					"İzin verilmediği için OzeVPN başlatılmadı. Tekrar açıp \"Evet\" dersen bu soru bir daha sorulmaz.")
		} else {
			winapi.MessageBox("OzeVPN", "OzeVPN yönetici olarak başlatılamadı: "+err.Error())
		}
		os.Exit(1)
	}
	if addr, ok := findInstance(o, 45*time.Second); ok {
		// -autoconnect was passed to the elevated instance itself.
		afterInstanceUp(o, addr, wantPanel, false)
	}
}

// afterInstanceUp opens the panel of the instance at addr and, when asked, connects it (only if
// it is not connected already: /api/connect restarts a running tunnel).
func afterInstanceUp(o launchOptions, addr string, wantPanel, connect bool) {
	if connect {
		if info, ok := probeInstance(addr); ok && !info.Running {
			if err := postAPI(addr, o.tokenPath, "/api/connect"); err != nil {
				slog.Warn("launcher_connect_failed", "error", err.Error())
			}
		}
	}
	if wantPanel {
		showInstancePanel(panelURL(addr, o.tokenPath))
	}
}

func panelURL(addr, tokenPath string) string {
	base := "http://" + addr // NOSONAR: loopback-only local control panel
	if raw, err := os.ReadFile(tokenPath); err == nil {
		if tok := strings.TrimSpace(string(raw)); len(tok) == 64 {
			return base + "/auth?t=" + tok
		}
	}
	return base
}

func postAPI(addr, tokenPath, path string) error {
	raw, err := os.ReadFile(tokenPath)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, "http://"+addr+path, nil) // NOSONAR: loopback-only
	if err != nil {
		return err
	}
	req.Header.Set("X-OzeVPN-Token", strings.TrimSpace(string(raw)))
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// configuredListenAddr reads listen_addr straight from the config file (the elevated instance
// may have moved to a fallback port after the launcher started).
func configuredListenAddr(cfgPath string) string {
	raw, err := os.ReadFile(cfgPath)
	if err == nil {
		var c struct {
			ListenAddr string `json:"listen_addr"`
		}
		if json.Unmarshal(raw, &c) == nil && strings.TrimSpace(c.ListenAddr) != "" {
			return strings.TrimSpace(c.ListenAddr)
		}
	}
	return defaultListenAddr
}

// findInstance waits up to timeout for an OzeVPN instance to answer on its configured address.
func findInstance(o launchOptions, timeout time.Duration) (string, bool) {
	deadline := time.Now().Add(timeout)
	for {
		addr := o.addrFlag
		if addr == "" {
			addr = configuredListenAddr(o.cfgPath)
		}
		if _, ok := probeInstance(addr); ok {
			return addr, true
		}
		if time.Now().After(deadline) {
			return "", false
		}
		time.Sleep(300 * time.Millisecond)
	}
}

type instanceInfo struct {
	OK      bool   `json:"ok"`
	App     string `json:"app"`
	Version string `json:"version"`
	Running bool   `json:"running"`
}

// probeInstance reports whether addr is served by OzeVPN, checked through its unauthenticated
// health endpoint, so the session token is never sent to another program on that port.
func probeInstance(addr string) (instanceInfo, bool) {
	var info instanceInfo
	resp, err := (&http.Client{Timeout: 1500 * time.Millisecond}).Get("http://" + addr + "/api/healthz") // NOSONAR: loopback-only
	if err != nil {
		return info, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return info, false
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&info) != nil {
		return info, false
	}
	// "app" is new in 6.3; earlier versions are recognised by their version string.
	isOze := info.App == "ozevpn" || (info.App == "" && strings.HasPrefix(info.Version, "v"))
	return info, info.OK && isOze
}

func canListen(addr string) bool {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// errOtherInstance means an OzeVPN without the instance mutex (before 6.3) already serves addr.
var errOtherInstance = errors.New("başka bir OzeVPN zaten çalışıyor")

// chooseListenAddr returns the address this instance should serve on. When the configured port
// belongs to another program it moves to a free fallback port and saves it, so the launcher,
// -quit and the uninstaller find it. An explicit -addr is never changed.
func chooseListenAddr(store *config.Store, addr string, explicit bool) (string, error) {
	if canListen(addr) {
		return addr, nil
	}
	if _, ok := probeInstance(addr); ok {
		return addr, errOtherInstance
	}
	if explicit {
		return addr, fmt.Errorf("%s başka bir program tarafından kullanılıyor", addr)
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		host = "127.0.0.1"
	}
	for p := fallbackPortFirst; p <= fallbackPortLast; p++ {
		cand := net.JoinHostPort(host, fmt.Sprint(p))
		if canListen(cand) {
			slog.Warn("listen_port_in_use", "configured", addr, "using", cand)
			_ = store.Update(func(c *config.Config) { c.ListenAddr = cand })
			return cand, nil
		}
	}
	return addr, fmt.Errorf("%s ve yedek portlar (%d-%d) kullanımda", addr, fallbackPortFirst, fallbackPortLast)
}

// showExistingInstance opens the panel of the instance that already runs (waiting briefly while
// it is still starting) instead of starting a second one.
func showExistingInstance(cfgPath, tokenPath, addrFlag string, quiet bool) {
	o := launchOptions{cfgPath: cfgPath, tokenPath: tokenPath, addrFlag: addrFlag}
	if addr, ok := findInstance(o, 15*time.Second); ok && !quiet {
		showInstancePanel(panelURL(addr, tokenPath))
	}
}

// waitPortReleased gives the instance being replaced (-takeover) up to 12 s to close its listener.
func waitPortReleased(addr string) {
	for i := 0; i < 48 && !canListen(addr); i++ {
		time.Sleep(250 * time.Millisecond)
	}
}

// prepareInstall runs from OzeVPN-Setup.exe (elevated): it extracts the embedded runtime into
// the protected {app}\runtime now, so the first launch has nothing to write under Program
// Files, and registers the no-prompt launch task.
func prepareInstall(baseDir string) {
	if _, err := embedded.EnsureRuntime(baseDir); err != nil {
		log.Printf("Gömülü çalışma zamanı hazırlanamadı: %v", err)
	}
	if err := installer.EnsureLaunchTask(); err != nil {
		log.Printf("Başlatma görevi kurulamadı: %v", err)
	}
}

// runTakeoverLauncher finishes a one-click update started by an unelevated pre-6.3 instance: it
// asks for administrator rights once and starts the new version elevated with -takeover (same
// session token, same port), then stays alive until the old instance has finished its handoff
// check and exited, because that check treats an early exit of this process as a failed update.
func runTakeoverLauncher(o launchOptions) {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	args := []string{"-takeover", "-no-browser"}
	if o.autoConnect {
		args = append(args, "-autoconnect")
	}
	if o.noTray {
		args = append(args, "-no-tray")
	}
	if o.addrFlag != "" {
		args = append(args, "-addr", o.addrFlag)
	}
	if err := winapi.RunAsAdmin(exe, args); err != nil {
		if errors.Is(err, winapi.ErrCancelled) {
			winapi.MessageBox("OzeVPN — Güncelleme",
				"Yeni OzeVPN sürümü yönetici izniyle çalışır. İzin verilmediği için güncelleme geri alındı; mevcut sürüm çalışmaya devam ediyor.")
		}
		os.Exit(1)
	}
	if _, ok := findInstance(o, 60*time.Second); !ok {
		os.Exit(1)
	}
	if ppid := winapi.ParentPID(); ppid != 0 {
		waitProcessExit(int(ppid), 90*time.Second)
	}
}
