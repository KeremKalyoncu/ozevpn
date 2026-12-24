package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

// client talks to the panel API the Edge panel already uses; nothing was added to it.
type client struct {
	base string
	http http.Client
}

type status struct {
	State  string `json:"state"`
	Uptime int64  `json:"uptime_sec"`
	Down   int64  `json:"down_bps"`
	Up     int64  `json:"up_bps"`
}

func newClient(base string) *client {
	return &client{base: base, http: http.Client{Timeout: 60 * time.Second}}
}

func (c *client) call(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", path, res.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *client) status() (s status, err error) {
	err = c.call(http.MethodGet, "/api/status", nil, &s)
	return
}

func (c *client) toggle(connect bool) error {
	if connect {
		return c.call(http.MethodPost, "/api/connect", nil, nil)
	}
	return c.call(http.MethodPost, "/api/disconnect", nil, nil)
}

func (c *client) services() ([]config.Service, map[string]config.Route, error) {
	var list struct {
		Services []config.Service `json:"services"`
	}
	if err := c.call(http.MethodGet, "/api/services", nil, &list); err != nil {
		return nil, nil, err
	}
	var cfg config.Config
	if err := c.call(http.MethodGet, "/api/config", nil, &cfg); err != nil {
		return nil, nil, err
	}
	return list.Services, cfg.ServiceRoutes, nil
}

func (c *client) setRoute(id string, r config.Route) error {
	var cfg config.Config
	if err := c.call(http.MethodGet, "/api/config", nil, &cfg); err != nil {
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
	if err := c.call(http.MethodPost, "/api/config", cfg, nil); err != nil {
		return err
	}
	return c.call(http.MethodPost, "/api/reload", nil, nil)
}

// latency is the time of one web request, not a game or voice ping.
func (c *client) latency() (int64, error) {
	var rep probe.Report
	if err := c.call(http.MethodGet, "/api/probe", nil, &rep); err != nil {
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
