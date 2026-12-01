package server

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"ozevpn/internal/probe"
	"ozevpn/internal/torgeo"
)

// fallbackCountries is shown before Tor has ever downloaded a consensus: countries that
// reliably host many exits (measured 2026-12). Live data replaces it after the first connect.
var fallbackCountries = []torgeo.Country{
	{Code: "nl", Speed: 3, Suggested: true}, {Code: "de", Speed: 3, Suggested: true},
	{Code: "us", Speed: 3, Suggested: true}, {Code: "at", Speed: 3, Suggested: true},
	{Code: "se", Speed: 3, Suggested: true}, {Code: "fr", Speed: 3, Suggested: true},
	{Code: "ch", Speed: 2}, {Code: "fi", Speed: 2}, {Code: "ca", Speed: 2}, {Code: "pl", Speed: 2},
	{Code: "ro", Speed: 2}, {Code: "lu", Speed: 2}, {Code: "gb", Speed: 1},
}

var countryCache struct {
	sync.Mutex
	at   time.Time
	list []torgeo.Country
}

// availableCountries returns the live list (cached 30 min) or the fallback list.
func (s *apiServer) availableCountries() (list []torgeo.Country, live bool) {
	countryCache.Lock()
	defer countryCache.Unlock()
	if countryCache.list == nil || time.Since(countryCache.at) > 30*time.Minute {
		cons, geo := s.eng.TorGeoFiles()
		if cons != "" && geo != "" {
			if l, err := torgeo.LoadCountries(cons, geo); err == nil && len(l) > 0 {
				countryCache.list, countryCache.at = l, time.Now()
			}
		}
	}
	if countryCache.list == nil {
		return fallbackCountries, false
	}
	return countryCache.list, true
}

// exitCountryAllowed: ExitNodes naming a country without usable exits would leave web traffic
// with no circuit at all, so only listed countries are accepted.
func (s *apiServer) exitCountryAllowed(cc string) bool {
	if cc == "" {
		return true
	}
	list, _ := s.availableCountries()
	for _, c := range list {
		if c.Code == cc {
			return true
		}
	}
	return false
}

// handleTorCountries lists selectable Tor exit countries from the local consensus (no network).
func (s *apiServer) handleTorCountries(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	list, live := s.availableCountries()
	writeJSON(w, http.StatusOK, map[string]any{"live": live, "countries": list, "selected": s.store.Get().TorExitCountry})
}

var torGeoCache struct {
	sync.Mutex
	geo *torgeo.GeoIP
}

// resolveTorLoc replaces Cloudflare's "T1" (Tor) pseudo-country with the exit relay's real
// country from Tor's bundled GeoIP database, so the panel shows what websites geolocate.
func (s *apiServer) resolveTorLoc(t probe.TraceInfo) probe.TraceInfo {
	if t.Location != "T1" {
		return t
	}
	ip := net.ParseIP(t.IP)
	if ip == nil {
		return t
	}
	torGeoCache.Lock()
	defer torGeoCache.Unlock()
	if torGeoCache.geo == nil {
		_, path := s.eng.TorGeoFiles()
		if path == "" {
			return t
		}
		g, err := torgeo.LoadGeoIP(path)
		if err != nil {
			return t
		}
		torGeoCache.geo = g
	}
	if cc := torGeoCache.geo.Lookup(ip); cc != "" {
		t.Location = strings.ToUpper(cc)
		t.ViaTor = true
	}
	return t
}
