package main

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"html"
	"strings"
)

// GitHub shows README graphics as images, which cannot load other files, so the
// mascot and the font travel inside each SVG.
var (
	//go:embed lynx.webp
	lynxImage []byte
	//go:embed space-grotesk-latin.woff2
	fontLatin []byte
	//go:embed space-grotesk-latin-ext.woff2
	fontLatinExt []byte
)

// Size of lynx.webp, the mascot of assets/mascot-lynx.png without its frame.
const lynxW, lynxH = 328, 434

// Colors follow the tokens in docs/DESIGN.md.
type theme struct {
	name, text, muted string
	routes            [5]string // same order as lang.routes
}

var (
	dark  = theme{"dark", "#eef4f2", "#98a8b8", [5]string{"#98a8b8", "#38bdf8", "#10b981", "#a78bfa", "#f59e0b"}}
	light = theme{"light", "#0b1418", "#475569", [5]string{"#475569", "#0369a1", "#047857", "#6d28d9", "#b45309"}}
)

const canvasColor = "#070b0f"

type canvas struct {
	strings.Builder
	t theme
}

func newCanvas(t theme, w, h int, label string) *canvas {
	c := &canvas{t: t}
	face := func(data []byte, unicodes string) string {
		return `@font-face{font-family:SG;font-weight:300 700;src:url(data:font/woff2;base64,` + base64.StdEncoding.EncodeToString(data) + `) format("woff2");unicode-range:` + unicodes + `}`
	}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-label="%s">`, w, h, w, h, html.EscapeString(label))
	c.f(`<style>%s%s`, face(fontLatin, "U+0020-00FF,U+2019"), face(fontLatinExt, "U+011E-015F"))
	c.f(`text{font-family:SG,"Segoe UI",system-ui,sans-serif}.dot{stroke-dasharray:0 400;animation:go 4s linear infinite}@keyframes go{from{stroke-dashoffset:400}to{stroke-dashoffset:0}}@media (prefers-reduced-motion:reduce){.dot{display:none}}</style>`)
	return c
}

func (c *canvas) f(format string, a ...any) { fmt.Fprintf(&c.Builder, format+"\n", a...) }

func (c *canvas) done() string {
	c.f(`</svg>`)
	return c.String()
}

func (c *canvas) text(x, y, size, weight int, color, anchor, s string) {
	c.f(`<text x="%d" y="%d" font-size="%d" font-weight="%d" fill="%s" text-anchor="%s">%s</text>`, x, y, size, weight, color, anchor, html.EscapeString(s))
}

func (c *canvas) wordmark(x, y, size int) {
	c.f(`<text x="%d" y="%d" font-size="%d" font-weight="700" letter-spacing="%.1f" fill="%s">OzeVPN</text>`, x, y, size, -float64(size)*0.045, c.t.text)
}

// lynx places the mascot with its centre at x, y.
func (c *canvas) lynx(x, y, height int) {
	w := height * lynxW / lynxH
	c.f(`<image x="%d" y="%d" width="%d" height="%d" href="data:image/webp;base64,%s"/>`, x-w/2, y-height/2, w, height, base64.StdEncoding.EncodeToString(lynxImage))
}

// line draws one route; the dot travelling on it shows the direction of the traffic.
func (c *canvas) line(route, width int, path string) {
	color := c.t.routes[route]
	c.f(`<path d="%s" fill="none" stroke="%s" stroke-width="%d"/>`, path, color, width)
	c.f(`<path class="dot" d="%s" fill="none" stroke="%s" stroke-width="%d" stroke-linecap="round" style="animation-delay:-%.1fs"/>`, path, color, width*3, float64(route)*0.7)
}

// hero has one version for both GitHub themes: the dark canvas is the brand.
func hero(l lang) string {
	c := newCanvas(dark, 1280, 460, "OzeVPN. "+l.heroLine[0]+" "+l.heroLine[1])
	c.f(`<clipPath id="r"><rect width="1280" height="460" rx="16"/></clipPath><g clip-path="url(#r)"><rect width="1280" height="460" fill="%s"/>`, canvasColor)
	for i := range c.t.routes {
		c.line(i, 5, fmt.Sprintf("M900 %dC1080 %d 1080 %d 1290 %d", 214+i*8, 214+i*8, 46+i*92, 46+i*92))
	}
	c.lynx(900, 230, 400)
	c.wordmark(60, 196, 156)
	c.text(68, 270, 38, 500, c.t.text, "start", l.heroLine[0])
	c.text(68, 316, 38, 500, c.t.text, "start", l.heroLine[1])
	c.text(68, 382, 25, 400, c.t.muted, "start", l.heroSub)
	c.f(`</g>`)
	return c.done()
}

func routes(t theme, l lang) string {
	c := newCanvas(t, 1200, 540, l.routesTitle)
	for i, r := range l.routes {
		y, mid := 60+i*105, 242+i*14
		c.line(i, 4, fmt.Sprintf("M330 %dC450 %d 440 %d 560 %dC680 %d 670 %d 790 %d", y, y, mid, mid, mid, y, y))
		c.text(310, y+10, 29, 500, t.text, "end", r.app)
		c.text(812, y-3, 29, 700, t.routes[i], "start", r.name)
		c.text(812, y+28, 22, 400, t.muted, "start", r.note)
	}
	c.lynx(560, 270, 250)
	return c.done()
}

// The narrow variants are drawn for phones, where a wide graphic shrinks to unreadable text.

func heroNarrow(l lang) string {
	c := newCanvas(dark, 640, 700, "OzeVPN. "+l.heroLine[0]+" "+l.heroLine[1])
	c.f(`<clipPath id="r"><rect width="640" height="700" rx="16"/></clipPath><g clip-path="url(#r)"><rect width="640" height="700" fill="%s"/>`, canvasColor)
	for i := range c.t.routes {
		c.line(i, 5, fmt.Sprintf("M200 %dC400 %d 400 %d 650 %d", 184+i*8, 184+i*8, 40+i*76, 40+i*76))
	}
	c.lynx(200, 200, 320)
	c.wordmark(38, 490, 140)
	c.text(44, 556, 36, 500, c.t.text, "start", l.heroLine[0])
	c.text(44, 600, 36, 500, c.t.text, "start", l.heroLine[1])
	c.text(44, 656, 25, 400, c.t.muted, "start", l.heroSub)
	c.f(`</g>`)
	return c.done()
}

func routesNarrow(t theme, l lang) string {
	c := newCanvas(t, 640, 850, l.routesTitle)
	// The longest route is drawn first so the shorter ones stay visible beside it.
	for i := len(l.routes) - 1; i >= 0; i-- {
		x, y := 40+(4-i)*14, 252+i*132
		c.line(i, 4, fmt.Sprintf("M%d 150V%dQ%d %d %d %dH130", x, y-16, x, y, x+16, y))
	}
	c.lynx(76, 100, 180)
	c.text(170, 112, 31, 500, t.text, "start", l.routesTitle)
	for i, r := range l.routes {
		y := 252 + i*132
		c.text(148, y+2, 34, 700, t.routes[i], "start", r.name)
		c.text(148, y+34, 25, 500, t.text, "start", r.app)
		c.text(148, y+65, 24, 400, t.muted, "start", r.note)
	}
	return c.done()
}

// render returns every graphic keyed by file name.
func render() map[string]string {
	out := map[string]string{}
	for _, l := range langs {
		out["hero-"+l.code+".svg"] = hero(l)
		out["hero-narrow-"+l.code+".svg"] = heroNarrow(l)
		for _, t := range []theme{dark, light} {
			suffix := "-" + l.code + "-" + t.name + ".svg"
			out["routes"+suffix] = routes(t, l)
			out["routes-narrow"+suffix] = routesNarrow(t, l)
		}
	}
	return out
}
