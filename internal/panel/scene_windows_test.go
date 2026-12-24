//go:build windows

package panel

import (
	"math"
	"testing"

	"ozevpn/assets"
	"ozevpn/internal/config"
)

func testCanvas(t *testing.T) *canvas {
	t.Helper()
	c, err := newCanvas(assets.BrandPNG)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.free)
	return c
}

// TestTextsFit keeps every fixed text readable without "…" in both languages.
func TestTextsFit(t *testing.T) {
	c, g := testCanvas(t), arrange(13)
	fits := func(what, s string, room float32, f font) {
		t.Helper()
		if w, _ := c.measure(s, 5000, f); w > room {
			t.Errorf("%s: %q needs %.0f, has %.0f", what, s, w, room)
		}
	}
	lines := func(what, s string, place rect, f font) {
		t.Helper()
		if _, h := c.measure(s, place.w, f); h > place.h {
			t.Errorf("%s: %q is %.0f tall, has %.0f", what, s, h, place.h)
		}
	}
	for code, l := range langs {
		fits(code, plain(l.more), g.more.w-34, fontButton)
		fits(code, plain(l.measure), g.measure.w-34, fontButton)
		for _, s := range []string{l.off, l.connecting, l.noAPI} {
			fits(code, s, g.title.w, fontTitle)
		}
		for _, s := range []string{l.wholeSystem, l.browserOnly, l.picked} {
			fits(code, s, g.scope.w-18, fontData)
		}
		fits(code, l.dpi, g.scope.w-18, fontData)
		fits(code, "↓ 999.9 MB/s · ↑ 999.9 MB/s · 99.99 GB", g.traffic.w-18, fontData)
		for _, s := range []string{l.noLatency, l.measuring, "10000 ms"} {
			fits(code, s, g.latency.w-18, fontData)
		}
		for _, s := range []string{l.fullSub, l.smartSub, l.browserSub, l.pickedSub, l.dpiSub, l.ready} {
			lines(code, s, g.sub, fontSub)
		}
		lines(code, l.hint, g.hint, fontHint)
		for _, s := range config.Services() {
			room := float32(tileW - 14 - 10)
			if blocked(s) {
				w, _ := c.measure(l.blocked, 500, fontBadge)
				room -= w + 14 + 6
			}
			fits(code, l.serviceName(s), room-14, fontStrong)
			for _, r := range offered(s) {
				fits(code, l.routes[r], tileW-14-28, fontSmall)
				fits(code, l.entry(s, r), listEntryMinW-36, fontBody)
				lines(code, l.note(s, r), g.hint, fontHint)
			}
		}
	}
}

// contrastRatio is the WCAG formula for two opaque colors.
func contrastRatio(a, b argb) float64 {
	light := func(c argb) float64 {
		sum := 0.0
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			v := float64(c.floats()[i])
			if v <= 0.03928 {
				v /= 12.92
			} else {
				v = math.Pow((v+0.055)/1.055, 2.4)
			}
			sum += weight * v
		}
		return sum
	}
	x, y := light(a), light(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestTextContrast(t *testing.T) {
	for name, p := range map[string]palette{"dark": darkPalette, "light": lightPalette} {
		for what, pair := range map[string][2]argb{
			"text on canvas": {p.text, p.canvas}, "text on surface": {p.text, p.surface}, "text on tile": {p.text, p.high},
			"dim on surface": {p.dim, p.surface}, "dim on tile": {p.dim, p.high}, "error": {p.danger, p.surface},
			"badge": {p.warnText, over(p.warnSoft, p.high)}, "clock": {p.okText, over(p.okSoft, over(p.okSoft, p.surface))},
			"version": {p.okText, over(p.okSoft, p.canvas)},
		} {
			if r := contrastRatio(pair[0], pair[1]); r < 4.5 {
				t.Errorf("%s, %s: %.2f, want at least 4.5", name, what, r)
			}
		}
	}
}

// over is what a translucent color looks like on an opaque one.
func over(top, below argb) argb {
	return 0xff000000 | below.mix(top|0xff000000, float32(top>>24)/255)&0xffffff
}

func TestScaledPNG(t *testing.T) {
	pix, err := scaledPNG(assets.BrandPNG, 40)
	if err != nil || len(pix) != 40*40*4 {
		t.Fatal(len(pix), err)
	}
	if middle := pix[(20*40+20)*4+3]; middle != 255 || pix[3] != 0 {
		t.Errorf("opacity: middle %d, corner %d", middle, pix[3])
	}
	for i := 0; i < len(pix); i += 4 {
		if a := pix[i+3]; pix[i] > a || pix[i+1] > a || pix[i+2] > a {
			t.Fatal("not premultiplied")
		}
	}
	if _, err := scaledPNG([]byte("no"), 40); err == nil {
		t.Error("a broken picture must be reported")
	}
}

func TestCountryNames(t *testing.T) {
	if icu.Load() != nil {
		t.Skip("no ICU here")
	}
	for _, c := range [][3]string{{"tr", "DE", "Almanya"}, {"en", "nl", "Netherlands"}, {"tr", "GB", "Birleşik Krallık"}} {
		if got := countryNames(c[0])(c[1]); got != c[2] {
			t.Errorf("%s in %s: %q, want %q", c[1], c[0], got, c[2])
		}
	}
}
