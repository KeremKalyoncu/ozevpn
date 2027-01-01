package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"ozevpn/internal/applog"
	"ozevpn/internal/appwatch"
	"ozevpn/internal/appwin"
	"ozevpn/internal/catalog"
	"ozevpn/internal/config"
	"ozevpn/internal/embedded"
	"ozevpn/internal/engine"
	"ozevpn/internal/installer"
	"ozevpn/internal/killswitch"
	"ozevpn/internal/netinfo"
	"ozevpn/internal/panel"
	"ozevpn/internal/probe"
	"ozevpn/internal/procutil"
	"ozevpn/internal/server"
	"ozevpn/internal/tray"
	"ozevpn/internal/updater"
	"ozevpn/internal/warp"
	"ozevpn/internal/winapi"
)

var (
	buildCommit = "dev"
	buildDate   = "unknown"

	// panelWindows gives panel windows OzeVPN's own taskbar identity (nil until main starts it).
	panelWindows *appwin.Brander
)

// uiProfileDir is the dedicated browser profile the panel window runs on.
func uiProfileDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "OzeVPN", "ui-profile")
}

func resolveAppPaths() (baseDir, cfgPath string) {
	exeDir, err := os.Executable()
	if err != nil {
		exeDir = "."
	} else {
		exeDir = filepath.Dir(exeDir)
	}
	baseDir = exeDir
	// Only a dev build (go run / go build without ldflags) uses the source tree; a release exe
	// started from a folder that happens to hold go.mod must still use the per-user files.
	if _, err := os.Stat("go.mod"); err == nil && buildCommit == "dev" {
		baseDir, _ = os.Getwd()
		return baseDir, "ozevpn.json"
	}
	// Always keep per-user config & session token in %LOCALAPPDATA%\OzeVPN so dropping
	// OzeVPN.exe on Desktop/Downloads never clutters the folder and cross-folder launches
	// share the same session token without 401 mismatches.
	cfgPath = filepath.Join(filepath.Dir(installer.DefaultInstallPath()), "ozevpn.json")
	return baseDir, cfgPath
}

// startAppLog adds ozevpn.log to the default logger; records still go to stderr.
func startAppLog(dir string) {
	// Not slog.Default().Handler(): wrapping it deadlocks once log is routed into slog.
	h, err := applog.Open(dir, slog.NewTextHandler(os.Stderr, nil))
	if err != nil {
		slog.Warn("app_log_open_failed", "error", err)
		return
	}
	slog.SetDefault(slog.New(h))
	slog.Info("app_start", "version", server.AppVersion)
}

// startCatalogUpdates applies the cached signed service catalog and then checks for a newer one
// daily (opt-out: disable_update_check). Without a compiled-in public key it does nothing.
func startCatalogUpdates(store *config.Store, dir string) {
	pub, ok, err := catalog.PublicKey()
	if err != nil {
		slog.Warn("catalog_key_invalid", "error", err)
		return
	}
	if !ok {
		slog.Debug("catalog_updates_off", "reason", "no public key compiled in")
		return
	}
	// A new catalog (or a lost cache) may drop a service or a route someone had pinned; forget
	// those pins so the saved config still passes validation when the panel saves it next.
	prune := func() {
		cur := store.Get().ServiceRoutes
		if len(config.PruneServiceRoutes(cur)) == len(cur) {
			return // pruning only removes, so the same size means nothing changed
		}
		if err := store.Update(func(c *config.Config) {
			c.ServiceRoutes = config.PruneServiceRoutes(c.ServiceRoutes)
		}); err != nil {
			slog.Warn("catalog_prune_save_failed", "error", err)
		}
	}
	u := &catalog.Updater{Dir: dir, URL: catalog.DefaultURL, Pub: pub}
	if applied, err := u.LoadCache(); err != nil {
		slog.Warn("catalog_cache_rejected", "error", err)
	} else if applied {
		slog.Info("catalog_cache_loaded", "version", config.CatalogVersion())
	}
	prune()
	u.Start(context.Background(), func() bool { return store.Get().DisableUpdateCheck }, prune)
}

// watchAppLaunches tells, with a notification, which route a catalog app (Discord, Roblox, ...) takes
// when it is opened while connected. Clicking the notice opens the panel.
func watchAppLaunches(store *config.Store, eng *engine.Manager, notify func(title, text string) bool) {
	advisor := &appwatch.Advisor{
		Current: func() *url.URL {
			st := eng.Status()
			if !st.Running || st.ProxyPort <= 0 {
				return nil
			}
			return &url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(st.ProxyPort))}
		},
		Routes: eng.ProbeProxies,
		Config: store.Get,
		Test:   probe.TestDomainPaths,
		Notify: notify,
	}
	appwatch.New(appwatch.Options{
		Services: config.Services,
		Running:  appwatch.SessionRunning,
		Active: func() bool {
			return !store.Get().DisableAppNotify && strings.EqualFold(eng.Status().State, "connected")
		},
		OnOpen: func(svcs []config.Service) { go advisor.CheckOpen(context.Background(), svcs) },
		OnStart: func(svc config.Service) {
			go advisor.Check(context.Background(), svc)
			title, text, ok := appwatch.Notice(store.Get(), svc)
			if !ok {
				return
			}
			slog.Info("app_launch_notice", "service", svc.ID)
			if !notify(title, text) {
				slog.Warn("app_launch_notify_failed", "service", svc.ID)
			}
		},
	}).Run(context.Background())
}

func startSystemTray(store *config.Store, eng *engine.Manager, w *mainWindow, gracefulExit func()) *tray.Tray {
	return tray.Start(tray.Options{
		GetVisualState: func() (tray.VisualState, string) {
			st := eng.Status()
			switch strings.ToLower(st.State) {
			case "connected":
				return tray.StateConnected, "OzeVPN — Bağlı (Anadolu Vaşağı Aktif)"
			case "connecting":
				return tray.StateConnecting, "OzeVPN — Bağlanıyor (En Hızlı WARP Seçiliyor)..."
			default:
				return tray.StateDisconnected, "OzeVPN — Bağlı Değil"
			}
		},
		OnOpenPanel:         w.open,
		OnNotificationClick: w.openFromNotice,
		OnToggleConnect: func() {
			if eng.Status().Running {
				server.RecordDisconnect()
				slog.Info("audit_action", "action", "disconnect")
				eng.Stop()
			} else {
				_, _ = eng.Start(store.Get())
			}
		},
		OnEmergencyReset: func() {
			eng.EmergencyReset()
		},
		OnPowerResume: func() {
			slog.Info("power_resume")
			eng.OnPowerResume()
		},
		OnPowerSuspend: func() {
			slog.Info("power_suspend")
		},
		OnQuit: gracefulExit,
	})
}

func main() {
	if os.Getenv("GOMEMLIMIT") == "" {
		// Soft Go heap limit for the control-plane process; keeps idle RAM low without stalling GC.
		debug.SetMemoryLimit(32 << 20)
	}
	noBrowser := flag.Bool("no-browser", false, "Tarayıcıyı otomatik açma")
	noTray := flag.Bool("no-tray", false, "Sistem tepsisi (System Tray) ikonunu gizle")
	silent := flag.Bool("silent", false, "Sessiz arka plan modu (tarayıcı açmaz)")
	autoConnect := flag.Bool("autoconnect", false, "Başlangıçta otomatik bağlan")
	takeover := flag.Bool("takeover", false, "Mevcut örneğin portu bırakmasını bekle (Yönetici geçişi)")
	installAdminTask := flag.Bool("install-admin-task", false, "Tek seferlik Yönetici onayı ile UAC'siz başlangıç görevi (\\OzeVPN) kur")
	uninstallFlag := flag.Bool("uninstall", false, "OzeVPN başlangıç kaydını, kısayolu, proxy/kill-switch kurallarını ve yerel verileri temizle")
	addrFlag := flag.String("addr", "", "Dinleme adresi (varsayılan: 127.0.0.1:7777)")
	quitFlag := flag.Bool("quit", false, "Çalışan OzeVPN'i güvenli şekilde kapat ve çık (kurulum programı kullanır)")
	registerStartup := flag.Bool("register-startup", false, "Windows açılışında başlatma kaydını kur ve çık (kurulum programı kullanır)")
	unregisterStartup := flag.Bool("unregister-startup", false, "Windows açılışında başlatma kaydını kaldır ve çık (kurulum programı kullanır)")
	flag.Parse()

	installer.AppVersion = server.AppVersion
	baseDir, cfgPath := resolveAppPaths()
	tokenPath := filepath.Join(filepath.Dir(cfgPath), ".ozevpn_token")
	store, err := config.NewStore(cfgPath)
	if err != nil {
		log.Fatalf("Config yüklenemedi: %v", err)
	}
	cfg := store.Get()
	listenAddr := cfg.ListenAddr
	if *addrFlag != "" {
		listenAddr = *addrFlag
	}

	// One-shot commands for OzeVPN-Setup.exe and its uninstaller.
	switch {
	case *quitFlag:
		if err := quitRunningInstance(listenAddr, tokenPath, 25*time.Second); err != nil {
			log.Printf("Çalışan OzeVPN kapatılamadı: %v", err)
			os.Exit(1)
		}
		// sing-box/Tor left by a crashed instance would lock {app}\runtime during the upgrade.
		engine.KillRuntimeOrphans()
		closeStrayUIs()
		return
	case *uninstallFlag:
		// Let a running instance release the system proxy, kill switch and Tor itself first.
		if err := quitRunningInstance(listenAddr, tokenPath, 25*time.Second); err != nil {
			log.Printf("Çalışan OzeVPN kapatılamadı: %v", err)
		}
		engine.KillRuntimeOrphans()
		engine.RemoveRuntimeFirewallRules()
		tmpEng := engine.NewManager(baseDir, warp.NewClient())
		tmpEng.CleanupStaleOnBoot()
		tmpEng.EmergencyReset()
		// An open panel window keeps its browser profile under %LOCALAPPDATA%\OzeVPN locked.
		closeStrayUIs()
		if appwin.ClosePanel(uiProfileDir()) > 0 {
			time.Sleep(time.Second)
		}
		_ = installer.Uninstall(append(applog.Paths(filepath.Dir(cfgPath)), cfgPath, tokenPath)...)
		fmt.Println("OzeVPN tamamen temizlendi (başlangıç kaydı, kısayol, proxy, kill-switch ve yerel dosyalar kaldırıldı).")
		return
	case *registerStartup:
		prepareInstall(baseDir)
		if _, err := installer.EnableResident(); err != nil {
			log.Printf("Başlangıç kaydı kurulamadı: %v", err)
			os.Exit(1)
		}
		_ = store.Update(func(c *config.Config) {
			c.SetupCompleted = true
			c.InstallStyle = config.InstallResident
		})
		return
	case *unregisterStartup:
		prepareInstall(baseDir)
		_, _ = installer.DisableResident()
		return
	}

	// OzeVPN runs only as administrator. An unelevated start shows the running instance, starts
	// the elevated one through the launch task, or asks for UAC once (and exits if refused).
	if requireElevation() {
		runLauncher(launchOptions{
			cfgPath:     cfgPath,
			tokenPath:   tokenPath,
			addrFlag:    *addrFlag,
			noBrowser:   *noBrowser,
			silent:      *silent,
			autoConnect: *autoConnect,
			noTray:      *noTray,
			takeover:    *takeover,
		})
		return
	}

	// Single instance: the mutex, not the port, tells whether OzeVPN already runs (another program
	// may hold the port). A -takeover start (update, admin relaunch) takes it once the old exits.
	if *takeover {
		winapi.TryInstanceMutex(instanceMutexName, true)
		waitPortReleased(listenAddr)
	} else if !winapi.TryInstanceMutex(instanceMutexName, false) {
		showExistingInstance(cfgPath, tokenPath, *addrFlag, *noBrowser || *silent)
		return
	} else {
		addr, err := chooseListenAddr(store, listenAddr, *addrFlag != "")
		if errors.Is(err, errOtherInstance) {
			showExistingInstance(cfgPath, tokenPath, *addrFlag, *noBrowser || *silent)
			return
		}
		if err != nil {
			winapi.MessageBox("OzeVPN", "OzeVPN kontrol paneli başlatılamadı: "+err.Error())
			log.Fatalf("Dinleme adresi: %v", err)
		}
		listenAddr = addr
	}

	// Only the long-running instance opens the app log: a one-shot command or the launcher
	// would rotate the file under it.
	startAppLog(filepath.Dir(cfgPath))

	baseURL := "http://" + listenAddr // NOSONAR: loopback-only local control panel

	sessionToken := server.LoadOrCreateSessionToken(tokenPath, *takeover)
	if exe, err := os.Executable(); err == nil {
		go installer.SyncSetupVersion(exe, server.AppVersion)
		if !*takeover {
			// Leftovers of a finished (or rolled back) one-click update; in-use files are skipped.
			updater.CleanupLeftovers(exe)
		} else {
			// After a one-click update the previous instance keeps exe.old for a possible
			// rollback until its handoff window (75s) ends; tidy up once that is over.
			go func() {
				time.Sleep(3 * time.Minute)
				updater.CleanupLeftovers(exe)
			}()
		}
	}
	authURL := baseURL + "/auth?t=" + sessionToken

	// -install-admin-task runs EnableElevatedResident below, which ensures the launch task itself.
	if runtime.GOOS == "windows" && buildCommit != "dev" && winapi.IsElevated() && !*installAdminTask {
		// Keeps the no-prompt launch task pointing at this binary (first run, moved or updated exe).
		go func() {
			if err := installer.EnsureLaunchTask(); err != nil {
				slog.Warn("launch_task_ensure_failed", "error", err.Error())
			}
		}()
	}

	if *installAdminTask && engine.IsAdmin() {
		if _, iErr := installer.EnableElevatedResident(); iErr != nil {
			log.Printf("Otomatik Yönetici başlangıç görevi uyarısı: %v", iErr)
		} else {
			_ = store.Update(func(c *config.Config) {
				c.SetupCompleted = true
				c.InstallStyle = config.InstallResident
			})
			slog.Info("audit_action", "action", "install_elevated_task")
		}
	}

	// In standalone single-EXE builds, extract embedded sing-box + Tor runtime once into %LOCALAPPDATA%\OzeVPN\runtime
	if runtimeDir, err := embedded.EnsureRuntime(baseDir); err == nil && runtimeDir != "" {
		baseDir = runtimeDir
	} else if err != nil {
		log.Printf("Gömülü çalışma zamanı uyarısı: %v", err)
	}

	eng := engine.NewManager(baseDir, warp.NewClient())
	eng.CleanupStaleOnBoot()
	if !cfg.DisableStartupNetProbe {
		netinfo.Warmup()
	}

	srv := &http.Server{
		Addr:              listenAddr,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	var trayHandle *tray.Tray
	closeWindows := func() {}
	notify := func(string, string) bool { return false } // until the tray exists
	var exiting, handingOff atomic.Bool
	gracefulExit := func() {
		if !exiting.CompareAndSwap(false, true) {
			return
		}
		// First: main may return as soon as the listener closes.
		slog.Info("app_stop")
		// Remove system tray icon & close listener FIRST so -takeover binds immediately with 0 ghost icons
		if trayHandle != nil {
			trayHandle.Stop()
		}
		_ = srv.Close()
		server.RecordDisconnect()
		slog.Info("audit_action", "action", "disconnect")
		eng.Stop()
		// Do not leave a dead window on screen (it could only show "offline").
		closeWindows()
		appwin.ClosePanelWindows(uiProfileDir())
		os.Exit(0)
	}
	// One-click update handoff: start the verified new binary with -takeover, step aside while
	// keeping the WFP kill switch, and only exit once the new instance is healthy. Otherwise kill
	// it, restore the previous binary and relaunch that instead.
	onUpdateStaged := func(st *updater.Staged) {
		wasRunning := eng.Status().Running
		args := []string{"-takeover", "-no-browser"}
		if *noTray {
			args = append(args, "-no-tray")
		}
		if *addrFlag != "" {
			args = append(args, "-addr", *addrFlag)
		}
		if wasRunning {
			args = append(args, "-autoconnect")
		}
		cmd, err := updater.Launch(st.ExePath, args)
		if err != nil {
			slog.Error("update_launch_failed", "error", err.Error())
			if rbErr := st.Rollback(); rbErr != nil {
				slog.Error("update_rollback_failed", "error", rbErr.Error())
			}
			if trayHandle != nil {
				notify("OzeVPN güncellenemedi", "Yeni sürüm başlatılamadı; mevcut sürüm çalışmaya devam ediyor.")
			}
			return
		}
		// Keep main() from returning when ListenAndServe reports ErrServerClosed below: this
		// goroutine owns the process until it calls os.Exit after the watchdog.
		handingOff.Store(true)
		closeWindows() // they belong to this version
		if trayHandle != nil {
			trayHandle.Stop()
		}
		server.RecordDisconnect()
		ksHeld := eng.StopForHandoff()
		slog.Info("app_stop")
		_ = srv.Close()
		slog.Info("audit_action", "action", "update_handoff", "version", st.Version, "kill_switch_held", ksHeld)

		if err := waitForInstance(cmd, baseURL, sessionToken, st.Version, wasRunning, ksHeld); err != nil {
			slog.Error("update_handoff_failed", "version", st.Version, "error", err.Error())
			if rbErr := st.Rollback(); rbErr != nil {
				slog.Error("update_rollback_failed", "error", rbErr.Error())
			} else if prev, lErr := updater.Launch(st.ExePath, args); lErr != nil {
				slog.Error("update_relaunch_previous_failed", "error", lErr.Error())
			} else if wErr := waitForInstance(prev, baseURL, sessionToken, server.AppVersion, wasRunning, killswitch.IsActive()); wErr != nil {
				slog.Error("update_relaunch_previous_unhealthy", "error", wErr.Error())
			}
		}
		_ = killswitch.Disable()
		os.Exit(0)
	}
	srv.Handler = server.NewHandler(server.Options{
		Store:          store,
		Engine:         eng,
		SessionToken:   sessionToken,
		ListenAddr:     listenAddr,
		OnExit:         gracefulExit,
		Build:          server.BuildInfo{Commit: buildCommit, Date: buildDate},
		OnUpdateStaged: onUpdateStaged,
	})

	stillRunning := func() { hintStillRunning(store, notify) }
	mainWin, nativePanel := newMainWindow(store, listenAddr, authURL, sessionToken, stillRunning)
	window := newUIWindow(baseDir, filepath.Dir(cfgPath))
	window.onClosed, window.fallback = stillRunning, mainWin.openOlder
	mainWin.ui = window.open
	closeWindows = func() {
		window.close()
		nativePanel.Close()
	}
	if !*noTray {
		trayHandle = startSystemTray(store, eng, mainWin, gracefulExit)
		notices := panel.NewNotices(panel.NoticeOptions{
			OnClick:        mainWin.openFromNotice,
			Sound:          func() bool { return store.Get().NotifySound },
			MuteFullscreen: func() bool { return store.Get().NotifyMuteFullscreen },
		})
		notify = notifier(notices.Show, trayHandle.Notify)
		go watchAppLaunches(store, eng, notify)
	}
	// Runs in the long-lived instance, so it also brands windows that a second launch opened.
	panelWindows = appwin.Start(uiProfileDir(), stillRunning)

	// Before autoconnect, so the first connection already uses the last good signed catalog.
	startCatalogUpdates(store, filepath.Dir(cfgPath))

	// Daily GitHub latest-release check (opt-out: disable_update_check). On a new version the
	// tray shows a notification once; clicking it opens the panel, which shows the details.
	server.StartAutoUpdateCheck(context.Background(), store, func(latest, _ string) {
		if trayHandle != nil {
			mainWin.updateNews.Store(true)
			if !notify("OzeVPN "+latest+" yayımlandı",
				"Yeni sürüm hazır. Ayrıntılar ve kurulum için tıklayıp paneli aç.") {
				slog.Warn("update_notify_failed", "latest", latest)
			}
		}
	})

	if !*silent {
		fmt.Printf("\n  OzeVPN %s (Anadolu Vaşağı · sing-box + WARP WG + DoH) çalışıyor -> %s\n", server.AppVersion, baseURL)
		fmt.Println("  Kapatmak için CTRL+C tuşlarına bas.")
		fmt.Println()
	}

	if *autoConnect {
		go autoConnectWithRetry(eng, store)
	}

	if !*noBrowser && !*silent {
		go func() {
			time.Sleep(400 * time.Millisecond)
			mainWin.open()
		}()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		slog.Info("app_stop")
		if trayHandle != nil {
			trayHandle.Stop()
		}
		server.RecordDisconnect()
		slog.Info("audit_action", "action", "disconnect")
		eng.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Sunucu hatası: %v", err)
	}
	if handingOff.Load() || exiting.Load() {
		select {} // update handoff or graceful exit in progress; it exits the process itself
	}
}

// waitForInstance watches a just-launched instance through the shared loopback API. It returns
// nil once that instance reports wantVersion (and is connected again when it should be); on
// failure the process is killed so its port and WFP session are released.
func waitForInstance(cmd *exec.Cmd, baseURL, token, wantVersion string, needConnected, killSwitchHeld bool) error {
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	err := updater.WaitHandoff(context.Background(), updater.HandoffOptions{
		BaseURL:           baseURL,
		Token:             token,
		WantVersion:       wantVersion,
		NeedConnected:     needConnected,
		KillSwitchHeld:    killSwitchHeld,
		ReleaseKillSwitch: func() { _ = killswitch.Disable() },
		Exited:            exited,
	})
	if err != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
		}
	}
	return err
}

// quitRunningInstance asks the instance on listenAddr to shut down through its own exit path,
// which releases the system proxy, kill switch and Tor, and waits until the port is free.
// It succeeds right away when nothing is listening.
func quitRunningInstance(listenAddr, tokenPath string, timeout time.Duration) error {
	if !portOpen(listenAddr) {
		return nil
	}
	raw, err := os.ReadFile(tokenPath)
	if err != nil {
		return fmt.Errorf("oturum anahtarı okunamadı: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, "http://"+listenAddr+"/api/shutdown", nil) // NOSONAR: loopback-only
	if err != nil {
		return err
	}
	req.Header.Set("X-OzeVPN-Token", strings.TrimSpace(string(raw)))
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	var body struct {
		PID int `json:"pid"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("kapatma isteği reddedildi: HTTP %d", resp.StatusCode)
	}
	deadline := time.Now().Add(timeout)
	for portOpen(listenAddr) {
		if time.Now().After(deadline) {
			return fmt.Errorf("%s içinde kapanmadı", timeout)
		}
		time.Sleep(250 * time.Millisecond)
	}
	// The listener closes first; Tor, sing-box, the system proxy and the kill switch are released
	// after that. Wait for the process itself (versions before 6.2.4 send no pid: short grace).
	if body.PID > 0 && body.PID != os.Getpid() {
		if !waitProcessExit(body.PID, time.Until(deadline)) {
			return fmt.Errorf("%s içinde kapanmadı (pid %d)", timeout, body.PID)
		}
	} else {
		time.Sleep(3 * time.Second)
	}
	return nil
}

// waitProcessExit reports whether the process ended within timeout (true when it is already gone
// or cannot be opened).
func waitProcessExit(pid int, timeout time.Duration) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	done := make(chan struct{})
	go func() {
		_, _ = p.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func portOpen(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// openBrowser launches OzeVPN as a dedicated native-feeling desktop app window
// (no address bar, no tabs) via Edge or Chrome --app mode, falling back to default browser.
// OzeVPN itself runs elevated, but the window is started as the signed-in user without admin
// rights: a browser must never run as administrator.
func openBrowser(targetURL string) {
	if runtime.GOOS == "windows" {
		openPanelWindows(targetURL)
		return
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/open", targetURL).Start()
		return
	}
	_ = exec.Command("/usr/bin/xdg-open", targetURL).Start()
}

type browserCandidate struct {
	path string
	// userWritable marks a per-user install the signed-in user can replace: it is only ever
	// started unelevated.
	userWritable bool
}

func openPanelWindows(targetURL string) {
	elevated := winapi.IsElevated()
	start := func(bin string, args []string, userWritable bool) bool {
		if elevated {
			err := winapi.StartUnelevated(bin, args)
			if err == nil {
				return true
			}
			slog.Warn("panel_unelevated_launch_failed", "error", err.Error())
			if userWritable {
				return false
			}
		}
		cmd := exec.Command(bin, args...)
		return cmd.Start() == nil
	}

	pf := os.Getenv("ProgramFiles")
	pf86 := os.Getenv("ProgramFiles(x86)")
	candidates := []browserCandidate{
		{path: filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`)},
		{path: filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`)},
		{path: filepath.Join(pf, `Google\Chrome\Application\chrome.exe`)},
		{path: filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`)},
		{path: filepath.Join(os.Getenv("LOCALAPPDATA"), `Google\Chrome\Application\chrome.exe`), userWritable: true},
	}
	args := []string{
		"--app=" + targetURL,
		"--window-size=920,760",
		"--user-data-dir=" + uiProfileDir(),
		"--disable-extensions",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
		"--no-first-run",
		"--no-default-browser-check",
		// The panel is a single local page: no sync, translate, component
		// updates, crash bubble or background chatter from its private profile.
		"--disable-background-networking",
		"--disable-component-update",
		"--disable-sync",
		"--disable-default-apps",
		"--no-pings",
		"--hide-crash-restore-bubble",
		"--disable-features=Translate,MediaRouter,OptimizationHints,AutofillServerCommunication",
	}
	for _, c := range candidates {
		if pfx := filepath.VolumeName(c.path); pfx == "" {
			continue // an environment variable was empty
		}
		if _, err := os.Stat(c.path); err != nil {
			continue
		}
		if start(c.path, args, c.userWritable) {
			panelWindows.Kick()
			return
		}
	}
	_ = start(procutil.System32("rundll32.exe"), []string{"url.dll,FileProtocolHandler", targetURL}, false)
}

// autoConnectRetryWaits are the pauses before each extra autoconnect attempt. At Windows logon
// the network (or WARP/Tor) is often not ready for the first try.
var autoConnectRetryWaits = []time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute}

// autoConnectWithRetry connects at startup and retries a failed attempt a few times. It gives up
// as soon as anything else starts or stops the engine (e.g. the user pressed the power button).
func autoConnectWithRetry(eng *engine.Manager, store *config.Store) {
	time.Sleep(800 * time.Millisecond)
	for attempt := 0; ; attempt++ {
		_, err := eng.Start(store.Get())
		if err == nil {
			return
		}
		seq := eng.OpSeq()
		if attempt >= len(autoConnectRetryWaits) {
			slog.Warn("autoconnect_gave_up", "attempts", attempt+1, "error", err.Error())
			return
		}
		slog.Warn("autoconnect_failed", "attempt", attempt+1, "retry_in", autoConnectRetryWaits[attempt].String(), "error", err.Error())
		time.Sleep(autoConnectRetryWaits[attempt])
		if eng.OpSeq() != seq || eng.Status().Running {
			return
		}
	}
}
