package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"ozevpn/assets"
	"ozevpn/internal/appwatch"
	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/installer"
	"ozevpn/internal/netinfo"
	"ozevpn/internal/pac"
	"ozevpn/internal/probe"
	"ozevpn/internal/routerexport"
	"ozevpn/internal/updater"
	"ozevpn/web"
)

// BuildInfo carries release provenance injected via -ldflags in cmd/ozevpn.
type BuildInfo struct {
	Commit string
	Date   string
}

// Options configures the local HTTP control-plane handler.
type Options struct {
	Store        ConfigStore
	Engine       TunnelEngine
	SessionToken string
	ListenAddr   string
	OnExit       func()
	Build        BuildInfo
	// OnUpdateStaged takes over after /api/update/apply swapped in a verified binary. It starts
	// the new instance and exits on success; it returns only if the update was rolled back.
	OnUpdateStaged func(*updater.Staged)
}

type apiServer struct {
	store          ConfigStore
	eng            TunnelEngine
	sessionToken   string
	listenAddr     string
	onExit         func()
	build          BuildInfo
	onUpdateStaged func(*updater.Staged)
	webFS          fs.ReadFileFS
	fileSrv        http.Handler
	// assetVersion is a content hash of the cacheable panel assets. index.html (served no-store)
	// links them as "?v=<hash>", so after an update the browser never pairs new HTML with a
	// cached old app.js/style.css.
	assetVersion string
}

// cacheBustedAssets are referenced from index.html and cached by the browser.
var cacheBustedAssets = []string{"/theme.js", "/style.css", "/js/main.js"}

func webAssetVersion(fsys fs.ReadFileFS) string {
	h := sha256.New()
	for _, p := range []string{"theme.js", "style.css"} {
		data, _ := fsys.ReadFile(p)
		h.Write([]byte(p))
		h.Write(data)
	}
	if entries, err := fs.ReadDir(fsys, "js"); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".js") {
				continue
			}
			rel := "js/" + ent.Name()
			data, _ := fsys.ReadFile(rel)
			h.Write([]byte(rel))
			h.Write(data)
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// NewHandler creates the HTTP control-plane handler with security middleware applied.
func NewHandler(opts Options) http.Handler {
	if opts.Build.Commit == "" {
		opts.Build.Commit = "dev"
	}
	if opts.Build.Date == "" {
		opts.Build.Date = "unknown"
	}
	srv := &apiServer{
		store:          opts.Store,
		eng:            opts.Engine,
		sessionToken:   opts.SessionToken,
		listenAddr:     opts.ListenAddr,
		onExit:         opts.OnExit,
		onUpdateStaged: opts.OnUpdateStaged,
		build:          opts.Build,
		webFS:          web.FS,
		fileSrv:        http.FileServer(http.FS(web.FS)),
	}
	srv.assetVersion = webAssetVersion(srv.webFS)

	mux := http.NewServeMux()
	mux.HandleFunc("/auth", srv.handleAuth)
	mux.HandleFunc("/", srv.handleStaticOrIndex)
	mux.HandleFunc("/favicon.ico", srv.handleFavicon)
	mux.HandleFunc("/brand.png", srv.handleBrandPNG)
	mux.HandleFunc("/proxy.pac", srv.handleProxyPAC)
	mux.HandleFunc("/app/", handleApp)
	mux.HandleFunc("/api/healthz", srv.handleHealthz)
	mux.HandleFunc("/api/metrics", srv.handleMetrics)
	mux.HandleFunc("/api/status", srv.handleStatus)
	mux.HandleFunc("/api/netinfo", srv.handleNetInfo)
	mux.HandleFunc("/api/install/status", srv.handleInstallStatus)
	mux.HandleFunc("/api/install/setup", srv.handleInstallSetup)
	mux.HandleFunc("/api/config", srv.handleConfig)
	mux.HandleFunc("/api/services", srv.handleServices)
	mux.HandleFunc("/api/services/running", withConcurrencyLimit(2, srv.handleServicesRunning))
	mux.HandleFunc("/api/apps/installed", withConcurrencyLimit(2, srv.handleInstalledApps))
	mux.HandleFunc("/api/connect", withRateLimit(10, 10*time.Second, srv.handleConnect))
	mux.HandleFunc("/api/disconnect", srv.handleDisconnect)
	mux.HandleFunc("/api/emergency-reset", srv.handleEmergencyReset)
	mux.HandleFunc("/api/relaunch-admin", withRateLimit(5, 15*time.Second, srv.handleRelaunchAdmin))
	mux.HandleFunc("/api/probe", withConcurrencyLimit(2, srv.handleProbe))
	mux.HandleFunc("/api/trace", withConcurrencyLimit(2, srv.handleTrace))
	mux.HandleFunc("/api/speedtest", withConcurrencyLimit(1, srv.handleSpeedTest))
	mux.HandleFunc("/api/rescue", withConcurrencyLimit(2, srv.handleRescue))
	mux.HandleFunc("/api/new-identity", srv.handleNewIdentity)
	mux.HandleFunc("/api/tor/countries", srv.handleTorCountries)
	mux.HandleFunc("/api/reload", srv.handleReload)
	mux.HandleFunc("/api/shutdown", srv.handleShutdown)
	mux.HandleFunc("/api/export/openwrt", srv.handleExportOpenWrt)
	mux.HandleFunc("/api/update/check", withRateLimit(6, 60*time.Second, srv.handleUpdateCheck))
	mux.HandleFunc("/api/update/status", srv.handleUpdateStatus)
	mux.HandleFunc("/api/update/apply", withConcurrencyLimit(1, srv.handleUpdateApply))

	return securityMiddlewareWithToken(opts.SessionToken, mux)
}

func (s *apiServer) handleAuth(w http.ResponseWriter, r *http.Request) {
	if s.sessionToken == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	tok := strings.TrimSpace(r.URL.Query().Get("t"))
	if !tokensEqual(tok, s.sessionToken) {
		slog.Warn("security_blocked_auth_bootstrap", "path", r.URL.Path)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`<!DOCTYPE html><html lang="tr"><body><h1>401 — Yetkisiz Erişim</h1><p>OzeVPN kontrol panelini açmak için masaüstü kısayolunu veya Sistem Tepsisi (Tray) ikonunu kullanın.</p></body></html>`))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "ozevpn_session",
		Value:    s.sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

// handleApp serves the main screen's files without a session: they hold no secrets, and the
// interface program adds the token to its API calls itself. No directory listings.
func handleApp(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.FileServerFS(web.AppFS).ServeHTTP(w, r)
}

func (s *apiServer) handleStaticOrIndex(w http.ResponseWriter, r *http.Request) {
	cleanPath := strings.TrimPrefix(r.URL.Path, "/")
	if cleanPath == "" || cleanPath == "index.html" {
		s.serveIndexHTML(w, r)
		return
	}
	if _, err := fs.Stat(s.webFS, cleanPath); err != nil {
		s.serveNotFound(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/js/") && strings.HasSuffix(r.URL.Path, ".js") {
		etag := `"` + s.assetVersion + `"`
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", etag)
		if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm == etag || inm == s.assetVersion {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	} else if strings.HasSuffix(r.URL.Path, ".css") || strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".svg") {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	s.fileSrv.ServeHTTP(w, r)
}

func (s *apiServer) serveIndexHTML(w http.ResponseWriter, r *http.Request) {
	if s.sessionToken != "" && !tokensEqual(requestCookieToken(r), s.sessionToken) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`<!DOCTYPE html><html lang="tr"><body><h1>401 — Oturum Doğrulaması Gerekli</h1><p>Bu yerel kontrol paneli oturum anahtarıyla korunmaktadır. Lütfen OzeVPN'i Sistem Tepsisinden (Tray) veya uygulama kısayolundan açın.</p></body></html>`))
		return
	}
	data, readErr := s.webFS.ReadFile("index.html")
	if readErr != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// The version shown in the title and header badge always matches the running binary.
	html := strings.ReplaceAll(string(data), "__OZEVPN_VERSION__", AppVersion)
	for _, p := range cacheBustedAssets {
		for _, attr := range []string{`src="`, `href="`} {
			html = strings.Replace(html, attr+p+`"`, attr+p+"?v="+s.assetVersion+`"`, 1)
		}
	}
	if s.sessionToken != "" {
		metaTag := fmt.Sprintf(`<meta name="ozevpn-token" content="%s" />`+"\n</head>", s.sessionToken)
		html = strings.Replace(html, "</head>", metaTag, 1)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

func (s *apiServer) serveNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "İstenen API uç noktası bulunamadı."})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	if data, readErr := s.webFS.ReadFile("404.html"); readErr == nil {
		_, _ = w.Write(data)
		return
	}
	_, _ = w.Write([]byte("<!DOCTYPE html><html lang=\"tr\"><body><h1>404</h1><a href=\"/\">Ana Panele Dön</a></body></html>"))
}

func (s *apiServer) handleFavicon(w http.ResponseWriter, r *http.Request) {
	if len(assets.IconApp) > 0 {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(assets.IconApp)
		return
	}
	data, err := s.webFS.ReadFile("favicon.svg")
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *apiServer) handleBrandPNG(w http.ResponseWriter, r *http.Request) {
	if len(assets.BrandPNG) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(assets.BrandPNG)
}

func (s *apiServer) handleProxyPAC(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(pac.GeneratePAC(s.store.Get())))
}

func (s *apiServer) handleHealthz(w http.ResponseWriter, r *http.Request) {
	st := s.eng.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"app":           "ozevpn", // lets a launcher tell OzeVPN from another program on the port
		"ready":         st.SingBoxReady,
		"running":       st.Running,
		"singbox_alive": st.SingBoxAlive,
		"tor_alive":     st.TorAlive,
		"version":       AppVersion,
		"build_commit":  s.build.Commit,
		"build_date":    s.build.Date,
	})
}

func (s *apiServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	st := s.eng.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"build_commit":      s.build.Commit,
		"build_date":        s.build.Date,
		"uptime_sec":        st.UptimeSec,
		"connects":          metricConnects.Load(),
		"disconnects":       metricDisconnects.Load(),
		"reloads":           metricReloads.Load(),
		"config_updates":    metricConfigUpdates.Load(),
		"security_blocks":   metricSecurityBlocks.Load(),
		"watchdog_restarts": st.WatchdogRestarts,
		"tor_restarts":      st.TorRestarts,
	})
}

func (s *apiServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.eng.Status())
}

func (s *apiServer) handleNetInfo(w http.ResponseWriter, r *http.Request) {
	allowExt := !s.store.Get().DisableStartupNetProbe
	writeJSON(w, http.StatusOK, netinfo.DetectCachedWithExternal(allowExt))
}

func (s *apiServer) handleInstallStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, installer.GetStatus())
}

func (s *apiServer) handleInstallSetup(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		InstallStyle  config.InstallStyle `json:"install_style"`
		Mode          config.Mode         `json:"mode"`
		EngineProfile string              `json:"engine_profile"`
		ConnectNow    bool                `json:"connect_now"`
		RequireAdmin  bool                `json:"require_admin"`
	}
	if err := decodeStrictJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := config.ValidateConfig(config.Config{Mode: req.Mode, EngineProfile: req.EngineProfile, InstallStyle: req.InstallStyle}); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := s.store.Update(func(c *config.Config) {
		c.SetupCompleted = true
		if req.InstallStyle != "" {
			c.InstallStyle = req.InstallStyle
		}
		if req.Mode != "" {
			c.Mode = req.Mode
		}
		if req.EngineProfile != "" {
			c.EngineProfile = req.EngineProfile
		}
	}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Ayarlar kaydedilemedi: " + err.Error()})
		return
	}

	// One-time UAC flow: user chose Automatic Admin (Oyun TUN) while currently non-admin.
	if req.InstallStyle == config.InstallResident && req.RequireAdmin && !engine.IsAdmin() {
		extra := []string{"-install-admin-task"}
		if req.ConnectNow {
			extra = append(extra, "-autoconnect")
		}
		if err := engine.RelaunchAsAdmin(s.listenAddr, extra...); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Yönetici izni iptal edildi veya başlatılamadı: " + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                true,
			"relaunching_admin": true,
			"config":            s.store.Get().Redacted(),
			"install":           installer.GetStatus(),
			"logs":              []string{"Açılışta otomatik başlatma kuruluyor (tek seferlik yönetici onayı), servis devrediliyor..."},
		})
		s.scheduleExit(w)
		return
	}

	var logs []string
	var inst installer.Status
	var err error
	if req.InstallStyle == config.InstallResident {
		inst, err = installer.EnableResident()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if inst.ElevatedTaskEnabled {
			logs = append(logs, "Açılışta otomatik başlatma kuruldu: bundan sonra onay sormadan tüm sistem modunda açılır.")
		} else {
			logs = append(logs, "Yerleşik Mod kuruldu: Windows her açıldığında otomatik ve sessiz başlayacak.")
		}
	} else {
		inst, err = installer.DisableResident()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		logs = append(logs, "Aç/Kapa Modu seçildi.")
	}

	if req.ConnectNow {
		cLogs, cErr := s.eng.Start(s.store.Get())
		logs = append(logs, cLogs...)
		if cErr != nil {
			logs = append(logs, "Bağlantı uyarısı: "+cErr.Error())
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"config":  s.store.Get().Redacted(),
		"install": inst,
		"logs":    logs,
	})
}

func (s *apiServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.Get().Redacted())
	case http.MethodPost:
		s.handleConfigUpdate(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleServices lists the apps whose route the user can pin, with the routes each one supports.
func (s *apiServer) handleServices(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": config.Services()})
}

// runningApps reads which catalog apps are open; a test seam over the Windows process list.
var runningApps = appwatch.SessionRunning

// installedApps is a test seam over the file system and the process list.
var installedApps = func() []string {
	exists := func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}
	return appwatch.Installed(config.Services(), os.Getenv, exists, runningApps)
}

// handleInstalledApps lists the catalog apps found on this computer, for the setup wizard. Only
// catalog ids are returned: no paths or file names.
func (s *apiServer) handleInstalledApps(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"installed": installedApps()})
}

// handleServicesRunning lists the catalog services whose desktop app is open now, for the
// panel's "açık" marks. One process snapshot per call; the panel polls it every few seconds.
func (s *apiServer) handleServicesRunning(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ids := []string{}
	svcs := config.Services()
	up := appwatch.RunningServices(svcs, runningApps)
	for _, svc := range svcs {
		if up[svc.ID] {
			ids = append(ids, svc.ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"running": ids})
}

func (s *apiServer) handleConfigUpdate(w http.ResponseWriter, r *http.Request) {
	// Both default to on, so a client that does not send them keeps what is saved.
	current := s.store.Get()
	incoming := config.Config{NotifySound: current.NotifySound, NotifyMuteFullscreen: current.NotifyMuteFullscreen}
	if err := decodeStrictJSON(r, &incoming); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Geçersiz JSON: " + err.Error()})
		return
	}
	if err := config.ValidateConfig(incoming); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if incoming.TorExitCountry != s.store.Get().TorExitCountry && !s.exitCountryAllowed(incoming.TorExitCountry) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bu ülkede şu an yeterli Tor çıkışı yok: " + incoming.TorExitCountry})
		return
	}
	if strings.TrimSpace(incoming.CustomServer) != "" {
		if _, err := engine.ParseCustomOutbound(incoming.CustomServer); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Geçersiz özel sunucu bağlantısı: " + err.Error()})
			return
		}
	}
	incoming.CustomBypass = cleanSlice(incoming.CustomBypass)
	incoming.CustomTunnel = cleanSlice(incoming.CustomTunnel)
	incoming.CustomBypassApps = config.CleanAppList(incoming.CustomBypassApps)
	if err := s.store.Update(func(c *config.Config) {
		applyIncomingConfig(c, incoming)
	}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	metricConfigUpdates.Add(1)
	slog.Info("audit_action", "action", "config_update", "mode", incoming.Mode, "profile", incoming.EngineProfile, "kill_switch", incoming.KillSwitch)
	writeJSON(w, http.StatusOK, s.store.Get().Redacted())
}

func applyIncomingConfig(c *config.Config, incoming config.Config) {
	c.SetupCompleted = incoming.SetupCompleted
	c.AdBlockSpeed = incoming.AdBlockSpeed
	c.TorBridge = incoming.TorBridge
	c.TorExitCountry = incoming.TorExitCountry
	c.KillSwitch = incoming.KillSwitch
	c.BlockLAN = incoming.BlockLAN
	c.ShareLANProxy = incoming.ShareLANProxy
	c.DisableStartupNetProbe = incoming.DisableStartupNetProbe
	c.DisableUpdateCheck = incoming.DisableUpdateCheck
	c.DisableAppNotify = incoming.DisableAppNotify
	c.NotifySound = incoming.NotifySound
	c.NotifyMuteFullscreen = incoming.NotifyMuteFullscreen
	c.Language = incoming.Language
	if incoming.InstallStyle != "" {
		c.InstallStyle = incoming.InstallStyle
	}
	if incoming.EngineProfile != "" {
		c.EngineProfile = incoming.EngineProfile
	}
	if incoming.Mode != "" {
		c.Mode = incoming.Mode
	}
	if incoming.Protocol != "" {
		c.Protocol = incoming.Protocol
	}
	if incoming.WireGuardMTU == 0 || incoming.WireGuardMTU == 1280 || incoming.WireGuardMTU == 1360 || incoming.WireGuardMTU == 1400 || incoming.WireGuardMTU == 1420 {
		c.WireGuardMTU = incoming.WireGuardMTU
	}
	if incoming.DNSFamilies != "" {
		c.DNSFamilies = incoming.DNSFamilies
	}
	if incoming.ProxyPort >= 1024 && incoming.ProxyPort <= 65535 {
		c.ProxyPort = incoming.ProxyPort
	}
	// Explicit revocation or replacement of stored custom server secret
	if incoming.ClearCustomServer {
		c.CustomServer = ""
	} else if strings.TrimSpace(incoming.CustomServer) != "" {
		c.CustomServer = incoming.CustomServer
	}
	if len(incoming.BypassPresets) > 0 {
		c.BypassPresets = incoming.BypassPresets
	}
	if len(incoming.TunnelPresets) > 0 {
		c.TunnelPresets = incoming.TunnelPresets
	}
	c.CustomBypass = incoming.CustomBypass
	c.CustomBypassApps = incoming.CustomBypassApps
	c.CustomTunnel = incoming.CustomTunnel
	c.ServiceRoutes = config.CleanServiceRoutes(incoming.ServiceRoutes)
}

func (s *apiServer) handleConnect(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	metricConnects.Add(1)
	slog.Info("audit_action", "action", "connect", "profile", s.store.Get().EngineProfile)
	logs, err := s.eng.Start(s.store.Get())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": err.Error(),
			"logs":  logs,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"logs":   logs,
		"status": s.eng.Status(),
	})
}

func (s *apiServer) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	metricDisconnects.Add(1)
	slog.Info("audit_action", "action", "disconnect")
	s.eng.Stop()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": s.eng.Status()})
}

func (s *apiServer) handleEmergencyReset(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	s.eng.EmergencyReset()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Windows proxy sıfırlandı ve tüm tüneller kapatıldı."})
}

func (s *apiServer) handleRelaunchAdmin(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		InstallTask bool `json:"install_task"`
		Autoconnect bool `json:"autoconnect"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
	}
	var extra []string
	if req.InstallTask {
		extra = append(extra, "-install-admin-task")
	}
	if req.Autoconnect {
		extra = append(extra, "-autoconnect")
	}
	if err := engine.RelaunchAsAdmin(s.listenAddr, extra...); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	msg := "Tüm sistem modu (yönetici) başlatıldı, port devrediliyor..."
	if req.InstallTask {
		msg = "Yönetici izni alındı — açılışta otomatik başlatma kuruluyor, port devrediliyor..."
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg})
	s.scheduleExit(w)
}

func (s *apiServer) handleProbe(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 16*time.Second)
	defer cancel()
	rep := probe.Run(ctx, activeProxyPort(s.eng))
	rep.Trace = s.resolveTorLoc(rep.Trace)
	writeJSON(w, http.StatusOK, rep)
}

func (s *apiServer) handleTrace(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.resolveTorLoc(probe.FetchTraceOnly(ctx, activeProxyPort(s.eng))))
}

func (s *apiServer) handleSpeedTest(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, probe.RunSpeedTest(ctx, activeProxyPort(s.eng)))
}

func (s *apiServer) handleRescue(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Domain  string `json:"domain"`
		AddToEU bool   `json:"add_to_eu"`
	}
	if err := decodeStrictJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	dom := config.CleanDomain(req.Domain)
	if dom == "" || probe.IsBlockedInternalTarget(dom) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Geçerli bir genel alan adı girin (yerel/özel IP ve iç ağ hedefleri engellidir)"})
		return
	}
	if req.AddToEU {
		if err := s.store.Update(func(c *config.Config) {
			c.CustomTunnel = cleanSlice(append(c.CustomTunnel, dom))
		}); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Domain kaydedilemedi: " + err.Error()})
			return
		}
		metricReloads.Add(1)
		slog.Info("audit_action", "action", "reload_routing")
		msg, err := s.eng.ReloadRouting(s.store.Get())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "domain": dom, "message": msg, "config": s.store.Get().Redacted()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 32*time.Second)
	defer cancel()
	rep := probe.TestDomainPaths(ctx, dom, rescuePaths(s.eng.ProbeProxies()))
	writeJSON(w, http.StatusOK, rep)
}

// rescuePaths lists the routes to test, cheapest first. With no test inbounds (disconnected)
// nothing captures our traffic, so dialing from the process is the direct path.
func rescuePaths(proxies map[config.Route]*url.URL) []probe.Path {
	if len(proxies) == 0 {
		return []probe.Path{{Name: string(config.RouteDirect)}}
	}
	var paths []probe.Path
	for _, r := range []config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope} {
		if u := proxies[r]; u != nil {
			paths = append(paths, probe.Path{Name: string(r), Proxy: u})
		}
	}
	return paths
}

func (s *apiServer) handleNewIdentity(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	if !s.eng.Status().Running {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Yeni Avrupa IP almak için önce güç düğmesine basıp bağlanmalısın."})
		return
	}
	msg, err := s.eng.RotateTorIdentity()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg})
}

func (s *apiServer) handleReload(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	metricReloads.Add(1)
	slog.Info("audit_action", "action", "reload_routing")
	msg, err := s.eng.ReloadRouting(s.store.Get())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg})
}

func (s *apiServer) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	// pid lets `OzeVPN.exe -quit` (installer) wait for the process itself to end, not only for the
	// port: the listener closes first and Tor/sing-box/proxy cleanup continues after that.
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pid": os.Getpid(), "message": "OzeVPN güvenli şekilde kapatılıyor..."})
	s.scheduleExit(w)
}

func (s *apiServer) scheduleExit(w http.ResponseWriter) {
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		if s.onExit != nil {
			s.onExit()
			return
		}
		metricDisconnects.Add(1)
		slog.Info("audit_action", "action", "disconnect")
		s.eng.Stop()
		os.Exit(0)
	}()
}

func (s *apiServer) handleExportOpenWrt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="sing-box-openwrt.json"`)
	_, _ = w.Write([]byte(routerexport.GenerateOpenWrtSingBox(s.store.Get())))
}
