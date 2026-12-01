package torgeo

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testGeo = `# comment
16777216,16777471,AU
167772160,184549375,DE
3232235520,3232301055,NL
3405803776,3405804031,US
`

func TestValidCountryCode(t *testing.T) {
	for _, ok := range []string{"de", "nl", "us"} {
		if !ValidCountryCode(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", "DE", "d", "deu", "d1", "de\n", "{de}", "de}\nExitNodes {us"} {
		if ValidCountryCode(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestGeoLookup(t *testing.T) {
	g, err := ParseGeoIP(strings.NewReader(testGeo))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{"10.0.0.1": "de", "192.168.0.9": "nl", "1.0.0.5": "au", "8.8.8.8": "", "::1": ""}
	for ip, want := range cases {
		if got := g.Lookup(net.ParseIP(ip)); got != want {
			t.Errorf("%s = %q, want %q", ip, got, want)
		}
	}
}

func relay(ip string, flags string, bw int) string {
	return fmt.Sprintf("r n id 2038-01-01 00:00:00 %s 443 0\nm x\ns %s\nw Bandwidth=%d\n", ip, flags, bw)
}

func TestSummarize(t *testing.T) {
	var b strings.Builder
	b.WriteString("network-status-version 3 microdesc\n")
	for i := range 6 {
		b.WriteString(relay(fmt.Sprintf("10.0.0.%d", i+1), "Exit Fast Running Valid", 1000))
	}
	for i := range 5 {
		b.WriteString(relay(fmt.Sprintf("192.168.0.%d", i+1), "Exit Running Valid", 100))
	}
	// Too few exits for AU; BadExit and non-exit relays never count.
	b.WriteString(relay("1.0.0.1", "Exit Running Valid", 5000))
	b.WriteString(relay("10.0.1.1", "BadExit Exit Running Valid", 9999))
	b.WriteString(relay("10.0.1.2", "Fast Guard Running Valid", 9999))
	b.WriteString("directory-footer\n")

	g, _ := ParseGeoIP(strings.NewReader(testGeo))
	list, err := Summarize(strings.NewReader(b.String()), g)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Code != "de" || list[1].Code != "nl" {
		t.Fatalf("unexpected list %+v", list)
	}
	if list[0].Exits != 6 || list[1].Exits != 5 || !list[0].Suggested || list[0].Speed != 3 {
		t.Fatalf("unexpected stats %+v", list)
	}
}

// TestRealConsensus runs against a local Tor cache when one exists (skipped in CI).
func TestRealConsensus(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", "..", "bin"))
	geo := filepath.Join(root, "tor", "data", "geoip")
	cons := filepath.Join(root, "tor_data", "cached-microdesc-consensus")
	if _, err := os.Stat(cons); err != nil {
		t.Skip("no local consensus")
	}
	list, err := LoadCountries(cons, geo)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 5 {
		t.Fatalf("only %d countries", len(list))
	}
	t.Logf("top: %+v", list[:5])
}
