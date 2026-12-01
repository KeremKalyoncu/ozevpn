// Package torgeo summarizes which countries currently have Tor exit relays, from files Tor
// already keeps on disk: the cached microdescriptor consensus and Tor's own GeoIP database.
// No network access and no Tor control port are needed.
package torgeo

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// MinExits is the smallest number of exit relays for a country to be offered: fewer relays
// make circuits slow, fragile and easier to correlate.
const MinExits = 5

var countryRe = regexp.MustCompile(`^[a-z]{2}$`)

// ValidCountryCode reports whether cc is a syntactically valid lowercase ISO 3166-1 alpha-2 code.
// It is the guard against torrc injection: only [a-z]{2} ever reaches "ExitNodes {cc}".
func ValidCountryCode(cc string) bool { return countryRe.MatchString(cc) }

// Country is one selectable exit country.
type Country struct {
	Code      string  `json:"code"`      // lowercase ISO alpha-2
	Exits     int     `json:"exits"`     // usable exit relays
	Share     float64 `json:"share"`     // fraction of total exit bandwidth (0..1)
	Speed     int     `json:"speed"`     // 3 strong, 2 medium, 1 weak
	Suggested bool    `json:"suggested"` // listed first in the UI
}

type v4Range struct {
	lo, hi uint32
	cc     string
}

// GeoIP maps IPv4 addresses to countries using Tor's "geoip" file (lo,hi,CC per line).
type GeoIP struct{ ranges []v4Range }

// LoadGeoIP parses Tor's IPv4 geoip file.
func LoadGeoIP(path string) (*GeoIP, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseGeoIP(f)
}

// ParseGeoIP parses "lo,hi,CC" lines (integers), skipping comments.
func ParseGeoIP(r io.Reader) (*GeoIP, error) {
	g := &GeoIP{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			continue
		}
		lo, err1 := strconv.ParseUint(parts[0], 10, 32)
		hi, err2 := strconv.ParseUint(parts[1], 10, 32)
		cc := strings.ToLower(parts[2])
		if err1 != nil || err2 != nil || lo > hi || !ValidCountryCode(cc) {
			continue
		}
		g.ranges = append(g.ranges, v4Range{uint32(lo), uint32(hi), cc})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(g.ranges) == 0 {
		return nil, errors.New("geoip dosyası boş")
	}
	sort.Slice(g.ranges, func(i, j int) bool { return g.ranges[i].lo < g.ranges[j].lo })
	return g, nil
}

// Lookup returns the lowercase country code for an IPv4 address, or "".
func (g *GeoIP) Lookup(ip net.IP) string {
	v4 := ip.To4()
	if v4 == nil {
		return ""
	}
	n := binary.BigEndian.Uint32(v4)
	i := sort.Search(len(g.ranges), func(i int) bool { return g.ranges[i].hi >= n })
	if i < len(g.ranges) && g.ranges[i].lo <= n {
		return g.ranges[i].cc
	}
	return ""
}

type exitRelay struct {
	ip net.IP
	bw int64
}

// parseExits reads a microdescriptor consensus and returns relays flagged Exit (not BadExit).
func parseExits(r io.Reader) ([]exitRelay, error) {
	var out []exitRelay
	var cur *exitRelay
	var isExit bool
	flush := func() {
		if cur != nil && isExit {
			out = append(out, *cur)
		}
		cur, isExit = nil, false
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "r "):
			flush()
			f := strings.Fields(line)
			// r nickname identity date time IP ORPort DirPort
			if len(f) >= 8 {
				if ip := net.ParseIP(f[5]); ip != nil {
					cur = &exitRelay{ip: ip}
				}
			}
		case strings.HasPrefix(line, "s ") && cur != nil:
			flags := strings.Fields(line)[1:]
			has := func(x string) bool { return slices.Contains(flags, x) }
			isExit = has("Exit") && !has("BadExit") && has("Running") && has("Valid")
		case strings.HasPrefix(line, "w ") && cur != nil:
			for _, kv := range strings.Fields(line)[1:] {
				if v, ok := strings.CutPrefix(kv, "Bandwidth="); ok {
					cur.bw, _ = strconv.ParseInt(v, 10, 64)
				}
			}
		case strings.HasPrefix(line, "directory-footer"):
			flush()
		}
	}
	flush()
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Summarize builds the per-country list (countries with fewer than MinExits exits are dropped),
// sorted by bandwidth share.
func Summarize(consensus io.Reader, geo *GeoIP) ([]Country, error) {
	exits, err := parseExits(consensus)
	if err != nil {
		return nil, err
	}
	if len(exits) == 0 {
		return nil, errors.New("consensus içinde çıkış rölesi yok")
	}
	type agg struct {
		n  int
		bw int64
	}
	by := map[string]*agg{}
	var total int64
	for _, e := range exits {
		cc := geo.Lookup(e.ip)
		if cc == "" {
			continue
		}
		a := by[cc]
		if a == nil {
			a = &agg{}
			by[cc] = a
		}
		a.n++
		a.bw += e.bw
		total += e.bw
	}
	var list []Country
	for cc, a := range by {
		if a.n < MinExits {
			continue
		}
		share := 0.0
		if total > 0 {
			share = float64(a.bw) / float64(total)
		}
		speed := 1
		switch {
		case share >= 0.04:
			speed = 3
		case share >= 0.01:
			speed = 2
		}
		list = append(list, Country{Code: cc, Exits: a.n, Share: share, Speed: speed, Suggested: speed == 3})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Share != list[j].Share {
			return list[i].Share > list[j].Share
		}
		return list[i].Code < list[j].Code
	})
	return list, nil
}

// LoadCountries reads the consensus and geoip files and summarizes them.
func LoadCountries(consensusPath, geoipPath string) ([]Country, error) {
	geo, err := LoadGeoIP(geoipPath)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(consensusPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Summarize(f, geo)
}
