package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

const defaultAddr = "127.0.0.1:7777"

// allowedAPI is everything the page may call. A new screen adds its endpoints here and in
// docs/UI-PLAN.md; nothing else reaches the core.
var allowedAPI = map[string]string{
	"GET /api/healthz":          "",
	"GET /api/status":           "",
	"GET /api/services":         "",
	"GET /api/services/running": "",
	"GET /api/config":           "",
	"GET /api/trace":            "",
	"POST /api/config":          "",
	"POST /api/reload":          "",
	"POST /api/connect":         "",
	"POST /api/disconnect":      "",
	// Advanced view and settings.
	"GET /api/tor/countries":    "",
	"GET /api/netinfo":          "",
	"GET /api/metrics":          "",
	"GET /api/install/status":   "",
	"GET /api/update/check":     "",
	"GET /api/export/openwrt":   "",
	"GET /proxy.pac":            "",
	"POST /api/new-identity":    "",
	"POST /api/install/setup":   "",
	"POST /api/emergency-reset": "",
	"POST /api/shutdown":        "",
	// Flows: site rescue, tests and updates.
	"GET /api/probe":         "",
	"GET /api/speedtest":     "",
	"GET /api/update/status": "",
	"POST /api/rescue":       "",
	"POST /api/update/apply": "",
	// Setup wizard.
	"GET /api/apps/installed": "",
}

// longTasks are requests whose answer the user is waiting for.
var longTasks = map[string]bool{
	"GET /api/probe": true, "GET /api/speedtest": true, "POST /api/rescue": true, "POST /api/update/apply": true,
}

// busy reports such a request in progress.
func (c *core) busy() bool { return c.long.Load() > 0 }

func allowed(method, path string) bool {
	if method == http.MethodGet && (path == "/brand.png" || strings.HasPrefix(path, "/app/") && !strings.Contains(path, "..")) {
		return true
	}
	_, ok := allowedAPI[method+" "+path]
	return ok
}

type health struct {
	OK      bool   `json:"ok"`
	App     string `json:"app"`
	Version string `json:"version"`
}

// core is the running OzeVPN, found through the files it keeps in its data folder.
type core struct {
	dir  string
	addr atomic.Pointer[string]
	long atomic.Int32 // longTasks in progress
	// token is set only after the address proved to be OzeVPN, and dropped on any failure.
	token atomic.Pointer[string]
}

func (c *core) address() string {
	raw, err := os.ReadFile(filepath.Join(c.dir, "ozevpn.json"))
	if err == nil {
		var cfg struct {
			ListenAddr string `json:"listen_addr"`
		}
		if json.Unmarshal(raw, &cfg) == nil && loopback(cfg.ListenAddr) {
			return cfg.ListenAddr
		}
	}
	return defaultAddr
}

func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

func probe(ctx context.Context, addr string) (health, error) {
	var h health
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/api/healthz", nil)
	if err != nil {
		return h, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return h, err
	}
	defer res.Body.Close()
	if err := json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&h); err != nil {
		return h, err
	}
	if res.StatusCode != http.StatusOK || !h.OK || h.App != "ozevpn" {
		return h, errors.New("adresteki program OzeVPN değil")
	}
	return h, nil
}

// connect verifies who listens before the session token is read, so it is never sent elsewhere.
func (c *core) connect(ctx context.Context) (health, error) {
	addr := c.address()
	h, err := probe(ctx, addr)
	if err != nil {
		c.token.Store(nil)
		return h, err
	}
	raw, err := os.ReadFile(filepath.Join(c.dir, ".ozevpn_token"))
	if err != nil {
		return h, err
	}
	token := strings.TrimSpace(string(raw))
	if b, err := hex.DecodeString(token); err != nil || len(b) != 32 {
		return h, errors.New("oturum anahtarı geçersiz")
	}
	c.addr.Store(&addr)
	c.token.Store(&token)
	return h, nil
}

func (c *core) handler() http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(&url.URL{Scheme: "http", Host: *c.addr.Load()})
			// The core checks these for requests from web pages; this call comes from our process.
			for _, name := range []string{"Origin", "Referer", "Cookie", "Sec-Fetch-Site", "Authorization", "X-OzeVPN-Token"} {
				r.Out.Header.Del(name)
			}
			if strings.HasPrefix(r.Out.URL.Path, "/api/") {
				r.Out.Header.Set("X-OzeVPN-Token", *c.token.Load())
			}
		},
		ModifyResponse: func(res *http.Response) error {
			if res.StatusCode == http.StatusUnauthorized {
				c.token.Store(nil) // the core restarted with a new token
			}
			res.Header.Del("Set-Cookie")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			c.token.Store(nil)
			writeError(w, http.StatusBadGateway, "OzeVPN yanıt vermiyor")
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r.Method, r.URL.Path) {
			writeError(w, http.StatusForbidden, "bu istek arayüzden yapılamaz")
			return
		}
		if c.token.Load() == nil {
			if _, err := c.connect(r.Context()); err != nil {
				writeError(w, http.StatusBadGateway, "OzeVPN’e ulaşılamıyor")
				return
			}
		}
		if longTasks[r.Method+" "+r.URL.Path] {
			c.long.Add(1)
			defer c.long.Add(-1)
		}
		proxy.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
