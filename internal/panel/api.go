// Package panel is OzeVPN's native main window: connection, speed, web latency and per-service
// routes. Every other setting stays in the web panel.
//
// The window is made of standard Win32 controls, which bring the keyboard, focus and screen reader
// behavior, but it paints all of them itself: scene_windows.go draws one picture of the whole
// window and every control copies its own part of it.
package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

const (
	callTimeout    = 20 * time.Second
	connectTimeout = 3 * time.Minute // a first connection may try many WARP endpoints and Tor
)

// client talks to the same local API as the web panel, so both follow the same rules.
type client struct {
	base, token string
	http        http.Client
}

type status struct {
	State     string `json:"state"`
	Admin     bool   `json:"is_admin"`
	Uptime    int64  `json:"uptime_sec"`
	Down      int64  `json:"down_bps"`
	Up        int64  `json:"up_bps"`
	TotalDown int64  `json:"total_down_bytes"`
	TotalUp   int64  `json:"total_up_bytes"`
	TorAlive  bool   `json:"tor_alive"`
	LastError string `json:"last_error"`
}

func (s status) connected() bool  { return strings.EqualFold(s.State, "connected") }
func (s status) connecting() bool { return strings.EqualFold(s.State, "connecting") }

// apiError carries the message the API wrote for the user.
type apiError string

func (e apiError) Error() string { return string(e) }

func newClient(base, token string) *client {
	return &client{base: base, token: token, http: http.Client{Transport: &http.Transport{}}}
}

func (c *client) call(timeout time.Duration, method, path string, in, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-OzeVPN-Token", c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&e)
		if e.Error != "" {
			return apiError(e.Error)
		}
		return fmt.Errorf("%s: %s", path, res.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *client) status() (s status, err error) {
	err = c.call(callTimeout, http.MethodGet, "/api/status", nil, &s)
	return
}

func (c *client) toggle(connect bool) error {
	if connect {
		return c.call(connectTimeout, http.MethodPost, "/api/connect", nil, nil)
	}
	return c.call(callTimeout, http.MethodPost, "/api/disconnect", nil, nil)
}

func (c *client) services() ([]config.Service, error) {
	var list struct {
		Services []config.Service `json:"services"`
	}
	err := c.call(callTimeout, http.MethodGet, "/api/services", nil, &list)
	return list.Services, err
}

// running are the IDs of the services whose app is open.
func (c *client) running() ([]string, error) {
	var list struct {
		Running []string `json:"running"`
	}
	err := c.call(callTimeout, http.MethodGet, "/api/services/running", nil, &list)
	return list.Running, err
}

// exit asks where websites see this PC.
func (c *client) exit() (t probe.TraceInfo, err error) {
	err = c.call(callTimeout, http.MethodGet, "/api/trace", nil, &t)
	return
}

func (c *client) config() (cfg config.Config, err error) {
	err = c.call(callTimeout, http.MethodGet, "/api/config", nil, &cfg)
	return
}

// setRoute saves the choice like the web panel does and applies it to a running tunnel.
func (c *client) setRoute(id string, r config.Route) error {
	cfg, err := c.config()
	if err != nil {
		return err
	}
	if cfg.ServiceRoutes == nil {
		cfg.ServiceRoutes = map[string]config.Route{}
	}
	if r == config.RouteAuto {
		delete(cfg.ServiceRoutes, id)
	} else {
		cfg.ServiceRoutes[id] = r
	}
	if err := c.call(callTimeout, http.MethodPost, "/api/config", cfg, nil); err != nil {
		return err
	}
	return c.call(callTimeout, http.MethodPost, "/api/reload", nil, nil)
}

// latency is the time of one web request, not a game or voice ping.
func (c *client) latency() (int64, error) {
	var rep probe.Report
	if err := c.call(time.Minute, http.MethodGet, "/api/probe", nil, &rep); err != nil {
		return 0, err
	}
	best := int64(0)
	for _, t := range rep.Targets {
		if t.Reachable && (best == 0 || t.LatencyMS < best) {
			best = t.LatencyMS
		}
	}
	return best, nil
}
