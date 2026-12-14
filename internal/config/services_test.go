package config

import (
	"slices"
	"strings"
	"testing"
)

func TestServiceCatalogIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	domainOwner := map[string]string{}
	svcs := Services()
	for _, s := range svcs {
		if s.ID == "" || seen[s.ID] {
			t.Errorf("empty or duplicate service id %q", s.ID)
		}
		seen[s.ID] = true
		if len(s.Routes) == 0 {
			t.Errorf("%s offers no routes", s.ID)
		}
		if s.Suggested != RouteAuto && !slices.Contains(s.Routes, s.Suggested) {
			t.Errorf("%s suggests %q, which it does not offer", s.ID, s.Suggested)
		}
		for _, p := range s.Processes {
			if CleanAppName(p) == "" {
				t.Errorf("%s: invalid process name %q", s.ID, p)
			}
		}
		for _, d := range s.Domains {
			if CleanDomain(d) != d {
				t.Errorf("%s: domain %q is not in clean form", s.ID, d)
			}
			// A domain in two services would follow whichever comes first, silently.
			if owner, dup := domainOwner[d]; dup {
				t.Errorf("domain %q is in both %s and %s", d, owner, s.ID)
			}
			domainOwner[d] = s.ID
		}
		for _, c := range s.BlockedIn {
			if len(c) != 2 || strings.ToUpper(c) != c {
				t.Errorf("%s: blocked_in %q is not an upper-case ISO country code", s.ID, c)
			}
		}
	}
	// Rules are emitted in catalog order: the generic browser match must come last so a
	// specific service opened in a browser keeps its own route.
	if last := svcs[len(svcs)-1]; last.ID != "browsers" {
		t.Errorf("last service = %q, want browsers", last.ID)
	}
}

func TestValidateServiceRoutes(t *testing.T) {
	cases := []struct {
		name   string
		routes map[string]Route
		ok     bool
	}{
		{"none", nil, true},
		{"user example", map[string]Route{"discord": RouteDPI, "roblox": RouteTunnel, "browsers": RouteEurope}, true},
		{"auto", map[string]Route{"steam": RouteAuto}, true},
		{"unknown service", map[string]Route{"tiktok": RouteDirect}, false},
		{"unknown route", map[string]Route{"discord": "moon"}, false},
		{"route not offered (browsers dpi)", map[string]Route{"browsers": RouteDPI}, false},
		{"route not offered (discord europe)", map[string]Route{"discord": RouteEurope}, false},
	}
	for _, c := range cases {
		err := ValidateConfig(Config{ServiceRoutes: c.routes})
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestCleanServiceRoutesDropsAutomatic(t *testing.T) {
	got := CleanServiceRoutes(map[string]Route{"discord": RouteDPI, "steam": RouteAuto})
	if len(got) != 1 || got["discord"] != RouteDPI {
		t.Errorf("got %v, want only discord=dpi", got)
	}
	if CleanServiceRoutes(map[string]Route{"steam": RouteAuto}) != nil {
		t.Error("all-automatic routes must be stored as nil")
	}
}
