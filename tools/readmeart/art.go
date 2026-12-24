package main

import (
	"fmt"
	"html"
	"strings"
)

// Colors follow the tokens in docs/DESIGN.md.
type theme struct {
	name, bg, bg2, card, line, text, muted, accent, ok, violet, warn string
}

var themes = []theme{
	{"dark", "#080b10", "#0d1524", "#111a2b", "#243044", "#eef2f7", "#9aa7bc", "#38bdf8", "#34d399", "#a78bfa", "#fbbf24"},
	{"light", "#f2f5f9", "#ffffff", "#ffffff", "#d7dee8", "#0b1220", "#475569", "#0369a1", "#047857", "#6d28d9", "#b45309"},
}

const (
	sans = `'Segoe UI Variable','Segoe UI',system-ui,sans-serif`
	mono = `'Cascadia Mono','JetBrains Mono',Consolas,monospace`
)

type canvas struct {
	strings.Builder
	t theme
}

func newCanvas(t theme, w, h int, label string) *canvas {
	c := &canvas{t: t}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-label="%s">`, w, h, w, h, html.EscapeString(label))
	c.f(`<style>.flow{stroke-dasharray:4 10;animation:flow 1.4s linear infinite}@keyframes flow{to{stroke-dashoffset:-28}}.pulse{animation:pulse 2.4s ease-in-out infinite}@keyframes pulse{50%%{opacity:.35}}@media (prefers-reduced-motion:reduce){.flow,.pulse{animation:none}}</style>`)
	c.f(`<defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`, t.bg, t.bg2)
	c.f(`<rect x="1" y="1" width="%d" height="%d" rx="22" fill="url(#bg)" stroke="%s" stroke-width="1.5"/>`, w-2, h-2, t.line)
	return c
}

func (c *canvas) f(format string, a ...any) { fmt.Fprintf(&c.Builder, format+"\n", a...) }

func (c *canvas) done() string {
	c.f(`</svg>`)
	return c.String()
}

func (c *canvas) box(x, y, w, h int, stroke string) {
	c.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="16" fill="%s" stroke="%s" stroke-width="1.5"/>`, x, y, w, h, c.t.card, stroke)
}

func (c *canvas) text(x, y, size, weight int, color, anchor, s string) {
	c.f(`<text x="%d" y="%d" font-family="%s" font-size="%d" font-weight="%d" fill="%s" text-anchor="%s">%s</text>`, x, y, sans, size, weight, color, anchor, html.EscapeString(s))
}

func (c *canvas) code(x, y, size int, color, anchor, s string) {
	c.f(`<text x="%d" y="%d" font-family="%s" font-size="%d" font-weight="600" fill="%s" text-anchor="%s">%s</text>`, x, y, mono, size, color, anchor, html.EscapeString(s))
}

// lynx draws the mascot from assets/logo.svg.
func (c *canvas) lynx(x, y int, scale float64) {
	c.f(`<g transform="translate(%d,%d) scale(%.2f)">`, x, y, scale)
	c.f(`<rect x="4" y="4" width="120" height="120" rx="30" fill="#080c14" stroke="%s" stroke-width="4"/>`, c.t.accent)
	c.f(`<path d="M26 18L34 32L50 46Q64 40 78 46L94 32L102 18L98 38L102 62L112 82L98 90L102 102L82 110L76 96Q64 102 52 96L46 110L26 102L30 90L16 82L26 62L30 38Z" fill="#f8fafc"/>`)
	c.f(`<path d="M36 40L50 54Q64 49 78 54L92 40L92 62L96 80L86 90L78 100Q64 106 50 100L42 90L32 80L36 62Z" fill="#080c14"/>`)
	c.f(`<polygon points="37,40 47,51 39,57" fill="#38bdf8"/><polygon points="91,40 81,51 89,57" fill="#10b981"/>`)
	c.f(`<g class="pulse" fill="#34d399"><path d="M40 67L58 72L52 81L41 76Z"/><path d="M88 67L70 72L76 81L87 76Z"/></g>`)
	c.f(`<polygon points="64,84 70,90 64,94 58,90" fill="#cbd5e1"/></g>`)
}

func hero(t theme, l lang) string {
	c := newCanvas(t, 960, 300, "OzeVPN. "+l.heroLine)
	c.lynx(56, 66, 1.3)
	c.text(260, 128, 72, 800, t.text, "start", "OzeVPN")
	c.text(264, 172, 24, 600, t.accent, "start", l.heroLine)
	c.text(264, 206, 19, 400, t.muted, "start", l.heroSub)
	x := 264
	for i, chip := range l.chips {
		color := []string{t.accent, t.ok, t.violet, t.warn}[i%4]
		w := len([]rune(chip))*10 + 28
		c.f(`<rect x="%d" y="228" width="%d" height="32" rx="16" fill="%s" stroke="%s"/>`, x, w, t.card, color)
		c.code(x+w/2, 249, 15, color, "middle", chip)
		x += w + 12
	}
	c.f(`<path class="flow" d="M620 74C690 20 760 128 830 74S900 60 920 74" fill="none" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, t.accent)
	c.f(`<circle class="pulse" cx="920" cy="74" r="8" fill="%s"/>`, t.ok)
	return c.done()
}

func features(t theme, l lang) string {
	c := newCanvas(t, 960, 500, l.featuresTitle)
	c.text(40, 52, 26, 800, t.text, "start", l.featuresTitle)
	colors := []string{t.accent, t.ok, t.violet, t.warn, t.ok, t.accent}
	for i, card := range l.features {
		x, y := 32+(i%2)*456, 76+(i/2)*136
		c.box(x, y, 440, 120, t.line)
		c.f(`<rect x="%d" y="%d" width="6" height="72" rx="3" fill="%s"/>`, x+18, y+24, colors[i])
		c.text(x+42, y+44, 21, 700, t.text, "start", card[0])
		c.text(x+42, y+76, 17, 400, t.muted, "start", card[1])
		c.text(x+42, y+100, 17, 400, t.muted, "start", card[2])
	}
	return c.done()
}

func routes(t theme, l lang) string {
	c := newCanvas(t, 960, 520, l.routesTitle)
	c.text(40, 52, 26, 800, t.text, "start", l.routesTitle)
	c.text(40, 80, 17, 400, t.muted, "start", l.routesSub)
	colors := []string{t.muted, t.accent, t.ok, t.violet, t.warn}
	for i := range l.routes {
		y := 140 + i*74
		c.f(`<path d="M232 288C330 288 330 %d 430 %d" fill="none" stroke="%s" stroke-width="2" opacity=".3"/>`, y, y, colors[i])
		c.f(`<path class="flow" d="M232 288C330 288 330 %d 430 %d" fill="none" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, y, y, colors[i])
	}
	c.box(40, 208, 192, 164, t.accent)
	c.lynx(88, 222, 0.75)
	c.text(136, 344, 19, 800, t.text, "middle", "OzeVPN")
	c.text(136, 364, 13, 400, t.muted, "middle", l.device)
	for i, r := range l.routes {
		y := 108 + i*74
		c.box(430, y, 490, 64, colors[i])
		c.text(450, y+28, 19, 700, colors[i], "start", r[0])
		c.text(450, y+50, 15, 400, t.muted, "start", r[1])
	}
	c.code(480, 498, 14, t.ok, "middle", l.shield)
	return c.done()
}

func steps(t theme, l lang) string {
	c := newCanvas(t, 960, 250, l.stepsTitle)
	c.text(40, 52, 26, 800, t.text, "start", l.stepsTitle)
	for i, s := range l.steps {
		x := 32 + i*306
		c.box(x, 76, 284, 146, t.line)
		c.f(`<circle cx="%d" cy="112" r="19" fill="%s"/>`, x+38, t.accent)
		c.text(x+38, 119, 19, 800, t.bg, "middle", fmt.Sprint(i+1))
		c.text(x+70, 119, 20, 700, t.text, "start", s[0])
		c.text(x+20, 168, 16, 400, t.muted, "start", s[1])
		c.text(x+20, 194, 16, 400, t.muted, "start", s[2])
		if i < 2 {
			c.f(`<path class="flow" d="M%d 149h22" stroke="%s" stroke-width="3"/>`, x+284, t.accent)
		}
	}
	return c.done()
}

// trustTiles returns name, result and detail for each audit.
func trustTiles(l lang, s Stats) [][3]string {
	sonar, reuse := l.failed, l.failed
	if s.SonarPassed {
		sonar = l.passed
	}
	if s.ReuseOK {
		reuse = l.compliant
	}
	return [][3]string{
		{"OpenSSF Best Practices", fmt.Sprintf("Passing %d%%", s.BestPassing), fmt.Sprintf("Silver %d%% · %s", s.BestSilver, l.selfAssessed)},
		{"OpenSSF Scorecard", fmt.Sprintf("%.1f / 10", s.Scorecard), fmt.Sprintf(l.tens, s.ScorecardTens, s.ScorecardTotal)},
		{"SonarCloud", sonar, l.securityGrade + " " + s.SonarSecurity},
		{"FSFE REUSE", reuse, l.reuseSub},
		{"Sigstore", "SLSA L2", l.provenanceSub},
		{"CodeQL · CI", "Go + JS", l.ciSub},
	}
}

func trust(t theme, l lang, s Stats) string {
	c := newCanvas(t, 960, 396, l.trustTitle)
	c.text(40, 52, 26, 800, t.text, "start", l.trustTitle)
	c.text(920, 52, 15, 400, t.muted, "end", l.measured+" "+s.Date)
	for i, tile := range trustTiles(l, s) {
		x, y := 32+(i%3)*302, 76+(i/3)*152
		c.box(x, y, 292, 136, t.line)
		c.text(x+22, y+34, 16, 600, t.muted, "start", tile[0])
		c.text(x+22, y+82, 34, 800, t.ok, "start", tile[1])
		c.text(x+22, y+114, 15, 400, t.muted, "start", tile[2])
	}
	return c.done()
}

// The narrow variants are drawn for phones, where a 960 px graphic shrinks to unreadable text.

func featuresNarrow(t theme, l lang) string {
	c := newCanvas(t, 480, 830, l.featuresTitle)
	c.text(28, 52, 28, 800, t.text, "start", l.featuresTitle)
	colors := []string{t.accent, t.ok, t.violet, t.warn, t.ok, t.accent}
	for i, card := range l.features {
		y := 76 + i*124
		c.box(20, y, 440, 112, t.line)
		c.f(`<rect x="38" y="%d" width="6" height="72" rx="3" fill="%s"/>`, y+20, colors[i])
		c.text(62, y+38, 23, 700, t.text, "start", card[0])
		c.text(62, y+68, 19, 400, t.muted, "start", card[1])
		c.text(62, y+93, 19, 400, t.muted, "start", card[2])
	}
	return c.done()
}

func routesNarrow(t theme, l lang) string {
	c := newCanvas(t, 480, 716, l.routesTitle)
	c.text(28, 52, 28, 800, t.text, "start", l.routesTitle)
	c.text(28, 82, 16, 400, t.muted, "start", l.routesSub)
	colors := []string{t.muted, t.accent, t.ok, t.violet, t.warn}
	for i := range l.routes {
		y := 278 + i*84
		c.f(`<path d="M40 190V%dH64" fill="none" stroke="%s" stroke-width="2" opacity=".3"/>`, y, colors[i])
		c.f(`<path class="flow" d="M40 190V%dH64" fill="none" stroke="%s" stroke-width="3" stroke-linecap="round"/>`, y, colors[i])
	}
	c.box(20, 104, 440, 112, t.accent)
	c.lynx(40, 116, 0.7)
	c.text(150, 156, 25, 800, t.text, "start", "OzeVPN")
	c.text(150, 184, 17, 400, t.muted, "start", l.device)
	for i, r := range l.routes {
		y := 242 + i*84
		c.box(64, y, 396, 72, colors[i])
		c.text(80, y+31, 21, 700, colors[i], "start", r[0])
		c.text(80, y+56, 15, 400, t.muted, "start", r[1])
	}
	c.text(240, 690, 15, 600, t.ok, "middle", l.shield)
	return c.done()
}

func trustNarrow(t theme, l lang, s Stats) string {
	c := newCanvas(t, 480, 704, l.trustTitle)
	c.text(28, 52, 28, 800, t.text, "start", l.trustTitle)
	c.text(452, 52, 16, 400, t.muted, "end", l.measured+" "+s.Date)
	for i, tile := range trustTiles(l, s) {
		y := 76 + i*102
		c.box(20, y, 440, 90, t.line)
		c.text(38, y+38, 18, 600, t.muted, "start", tile[0])
		c.text(442, y+40, 25, 800, t.ok, "end", tile[1])
		c.text(38, y+68, 17, 400, t.muted, "start", tile[2])
	}
	return c.done()
}

// render returns every graphic keyed by file name.
func render(s Stats) map[string]string {
	out := map[string]string{}
	for _, l := range langs {
		for _, t := range themes {
			suffix := "-" + l.code + "-" + t.name + ".svg"
			out["hero"+suffix] = hero(t, l)
			out["features"+suffix] = features(t, l)
			out["routes"+suffix] = routes(t, l)
			out["steps"+suffix] = steps(t, l)
			out["trust"+suffix] = trust(t, l, s)
			out["features-narrow"+suffix] = featuresNarrow(t, l)
			out["routes-narrow"+suffix] = routesNarrow(t, l)
			out["trust-narrow"+suffix] = trustNarrow(t, l, s)
		}
	}
	return out
}
