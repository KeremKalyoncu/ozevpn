package config

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestServiceCatalogIsWellFormed(t *testing.T) {
	if err := ValidateCatalog(Catalog{Version: BuiltinCatalogVersion, Services: builtinServices}); err != nil {
		t.Fatalf("built-in catalog: %v", err)
	}
	// Rules are emitted in catalog order: the generic browser match must come last so a
	// specific service opened in a browser keeps its own route.
	svcs := Services()
	if last := svcs[len(svcs)-1]; last.ID != "browsers" {
		t.Errorf("last service = %q, want browsers", last.ID)
	}
}

// useCatalog makes c active for one test and restores the built-in catalog afterwards.
func useCatalog(t *testing.T, c Catalog) {
	t.Helper()
	t.Cleanup(func() {
		catalogMu.Lock()
		active = Catalog{Version: BuiltinCatalogVersion, Services: builtinServices}
		catalogMu.Unlock()
	})
	if ok, err := ApplyCatalog(c); !ok || err != nil {
		t.Fatalf("ApplyCatalog: applied=%v err=%v", ok, err)
	}
}

func TestValidateCatalogRejects(t *testing.T) {
	good := func() Service {
		return Service{ID: "svc", Name: "Svc", Domains: []string{"svc.example"}, Routes: []Route{RouteDirect, RouteTunnel}}
	}
	cases := map[string]func(*Catalog){
		"no version":          func(c *Catalog) { c.Version = 0 },
		"no services":         func(c *Catalog) { c.Services = nil },
		"bad id":              func(c *Catalog) { c.Services[0].ID = "Bad ID" },
		"duplicate id":        func(c *Catalog) { c.Services = append(c.Services, c.Services[0]) },
		"empty name":          func(c *Catalog) { c.Services[0].Name = "" },
		"no routes":           func(c *Catalog) { c.Services[0].Routes = nil },
		"unknown route":       func(c *Catalog) { c.Services[0].Routes = []Route{"moon"} },
		"auto as a choice":    func(c *Catalog) { c.Services[0].Routes = []Route{RouteAuto} },
		"duplicate route":     func(c *Catalog) { c.Services[0].Routes = []Route{RouteDirect, RouteDirect} },
		"suggestion not made": func(c *Catalog) { c.Services[0].Suggested = RouteDPI },
		"bad process":         func(c *Catalog) { c.Services[0].Processes = []string{`..\evil.exe`} },
		"unclean domain":      func(c *Catalog) { c.Services[0].Domains = []string{"https://svc.example/"} },
		"domain in two": func(c *Catalog) {
			other := good()
			other.ID = "other"
			c.Services = append(c.Services, other)
		},
		"bad country": func(c *Catalog) { c.Services[0].BlockedIn = []string{"tr"} },
	}
	for name, mutate := range cases {
		c := Catalog{Version: 1, Services: []Service{good()}}
		mutate(&c)
		if err := ValidateCatalog(c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := ValidateCatalog(Catalog{Version: 1, Services: []Service{good()}}); err != nil {
		t.Errorf("valid catalog rejected: %v", err)
	}
}

func TestApplyCatalogOnlyMovesForward(t *testing.T) {
	next := Catalog{Version: BuiltinCatalogVersion + 1, Services: []Service{
		{ID: "kick", Name: "Kick", Domains: []string{"kick.com"}, Routes: []Route{RouteDirect, RouteDPI}, BlockedIn: []string{"TR"}},
	}}
	useCatalog(t, next)
	if v := CatalogVersion(); v != next.Version {
		t.Errorf("version = %d, want %d", v, next.Version)
	}
	if _, ok := ServiceByID("kick"); !ok {
		t.Error("new service missing after apply")
	}
	if _, ok := ServiceByID("discord"); ok {
		t.Error("the new catalog replaces the built-in one, it does not merge")
	}
	// A replay of an older (or the same) catalog is ignored, not an error.
	for _, v := range []int64{BuiltinCatalogVersion, next.Version} {
		old := Catalog{Version: v, Services: builtinServices}
		if ok, err := ApplyCatalog(old); ok || err != nil {
			t.Errorf("version %d: applied=%v err=%v, want ignored", v, ok, err)
		}
	}
	if ok, err := ApplyCatalog(Catalog{Version: next.Version + 1}); ok || err == nil {
		t.Errorf("invalid catalog: applied=%v err=%v", ok, err)
	}
	if _, ok := ServiceByID("kick"); !ok {
		t.Error("a rejected catalog must leave the active one in place")
	}
}

func TestPruneServiceRoutes(t *testing.T) {
	useCatalog(t, Catalog{Version: BuiltinCatalogVersion + 1, Services: []Service{
		{ID: "discord", Name: "Discord", Domains: []string{"discord.com"}, Routes: []Route{RouteDirect, RouteTunnel}},
	}})
	got := PruneServiceRoutes(map[string]Route{"discord": RouteTunnel, "roblox": RouteTunnel})
	if len(got) != 1 || got["discord"] != RouteTunnel {
		t.Errorf("removed service kept: %v", got)
	}
	if got := PruneServiceRoutes(map[string]Route{"discord": RouteDPI}); got != nil {
		t.Errorf("route the service no longer offers kept: %v", got)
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

func TestCatalogProcessNamesMayContainSpaces(t *testing.T) {
	for name, want := range map[string]bool{
		"League of Legends.exe":  true,
		"LeagueClientUx.exe":     true,
		"two  spaces.exe":        false,
		" leading.exe":           false,
		"trailing.exe ":          false,
		"League of; Legends.exe": false,
		"":                       false,
	} {
		if got := validCatalogProcess(name); got != want {
			t.Errorf("validCatalogProcess(%q) = %v, want %v", name, got, want)
		}
	}
	riot, _ := ServiceByID("riot")
	if !slices.Contains(riot.Processes, "League of Legends.exe") {
		t.Error("the LoL match process is missing")
	}
}

// The signed catalog in the repository may predate builtinServices; it must not undo it.
func TestPublishedCatalogDoesNotReplaceBuiltin(t *testing.T) {
	data, err := os.ReadFile("../../catalog/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var published Catalog
	if err := json.Unmarshal(data, &published); err != nil {
		t.Fatal(err)
	}
	if published.Version > BuiltinCatalogVersion {
		t.Skip("a newer catalog is published")
	}
	if ok, err := ApplyCatalog(published); ok || err != nil {
		t.Errorf("published %d: applied=%v err=%v, want ignored", published.Version, ok, err)
	}
}
