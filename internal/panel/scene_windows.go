//go:build windows

package panel

import (
	"fmt"
	"math"

	"ozevpn/internal/config"
)

// palette holds the design tokens of docs/DESIGN.md. Soft colors are light washes over a surface.
type palette struct {
	canvas, surface, raised, high, inset   argb
	line, control                          argb
	text, dim                              argb
	ok, okSoft, okLine                     argb
	warn, warnSoft, warnLine               argb
	danger, hover, focus, okText, warnText argb
	dpi, europe                            argb
}

var (
	darkPalette = palette{
		canvas: 0xff070b0f, surface: 0xff0e141c, raised: 0xff141c27, high: 0xff1b2533, inset: 0xff080c12,
		line: 0x2494a3b8, control: 0x4294a3b8,
		text: 0xffeef4f2, dim: 0xff98a8b8,
		ok: 0xff10b981, okSoft: 0x2610b981, okLine: 0x8034d399,
		warn: 0xfff59e0b, warnSoft: 0x26f59e0b, warnLine: 0x80fbbf24,
		danger: 0xfffb7185, hover: 0x8c10b981, focus: 0xff34d399, okText: 0xff6ee7b7, warnText: 0xfff59e0b,
		dpi: 0xff38bdf8, europe: 0xffa78bfa,
	}
	lightPalette = palette{
		canvas: 0xfff3f6f5, surface: 0xffffffff, raised: 0xfff6f9f8, high: 0xffebf1ef, inset: 0xffeef3f1,
		line: 0x1a0f172a, control: 0x380f172a,
		text: 0xff0b1418, dim: 0xff475569,
		ok: 0xff047857, okSoft: 0x1a047857, okLine: 0x70047857,
		warn: 0xffb45309, warnSoft: 0x1fb45309, warnLine: 0x70b45309,
		danger: 0xffbe123c, hover: 0x8c059669, focus: 0xff059669, okText: 0xff065f46, warnText: 0xff92400e,
		dpi: 0xff0369a1, europe: 0xff6d28d9,
	}
)

// contrastPalette uses only the colors of the Windows contrast theme; routes are told apart by
// their text there.
func contrastPalette() palette {
	system := func(i uintptr) argb {
		c, _, _ := user32.NewProc("GetSysColor").Call(i)
		return argb(0xff000000 | c&255<<16 | c&0xff00 | c>>16&255)
	}
	back, text, mark := system(5), system(8), system(13)
	return palette{
		canvas: back, surface: back, raised: back, high: back, inset: back,
		line: text, control: text, text: text, dim: text,
		ok: text, okSoft: back, okLine: text, warn: text, warnSoft: back, warnLine: text,
		danger: text, hover: mark, focus: mark, okText: text, warnText: text, dpi: text, europe: text,
	}
}

func (p palette) route(r config.Route) argb {
	switch r {
	case config.RouteDirect:
		return p.dim
	case config.RouteDPI:
		return p.dpi
	case config.RouteTunnel:
		return p.ok
	case config.RouteEurope:
		return p.europe
	}
	return p.control
}

const (
	radiusS = 8
	radiusM = 12
	radiusL = 18

	glyphGear    = "\uE713"
	glyphChevron = "\uE70D"
	glyphRefresh = "\uE72C"
)

var (
	fontBrand   = font{family: sans, size: 17, weight: 700}
	fontTitle   = font{family: sans, size: 20, weight: 700}
	fontHeading = font{family: sans, size: 15, weight: 700}
	fontStrong  = font{family: sans, size: 13, weight: 600}
	fontButton  = font{family: sans, size: 13, weight: 600, center: true}
	fontBody    = font{family: sans, size: 13, weight: 400}
	fontSub     = font{family: sans, size: 13, weight: 400, center: true, wrap: true}
	fontHint    = font{family: sans, size: 12.5, weight: 400, wrap: true}
	fontSmall   = font{family: sans, size: 12, weight: 400}
	fontCount   = font{family: sans, size: 12, weight: 600}
	fontLabel   = font{family: sans, size: 11.5, weight: 400}
	fontBadge   = font{family: sans, size: 11, weight: 600, center: true}
	fontData    = font{family: mono, size: 12, weight: 600}
	fontPill    = font{family: mono, size: 12, weight: 600, center: true}
	fontGlyph   = font{family: icons, size: 14, weight: 400, center: true}
	fontChevron = font{family: icons, size: 9, weight: 400, center: true}
)

// scene draws the whole window from its current state.
func (p *window) scene() {
	c, g, pal := p.canvas, p.geo, p.pal
	c.clear(pal.canvas)

	c.picture(g.logo, g.logo.w, 1)
	c.text("OzeVPN", g.brand, fontBrand, pal.text)
	if p.version != "" {
		w, _ := c.measure("OzeVPN", g.brand.w, fontBrand)
		p.pill(p.version, g.brand.x+w+10, g.brand.y+g.brand.h/2, pal.okText, pal.okSoft, pal.okLine)
	}
	p.button(p.moreButton, g.more, glyphGear, p.text.more)

	p.heroCard()
	p.servicesCard()
	p.focusRing()
}

// pill draws a small rounded label whose left edge is at x and returns its width.
func (p *window) pill(s string, x, middle float32, color, fill, edge argb) float32 {
	w, _ := p.canvas.measure(s, 200, fontPill)
	r := rect{x, middle - 11, w + 18, 22}
	p.canvas.box(r, r.h/2, fill, edge)
	p.canvas.text(s, r, fontPill, color)
	return r.w
}

func (p *window) button(c *control, r rect, glyph, label string) {
	pal := p.pal
	fill := pal.raised.mix(pal.high, c.heat)
	if c.pressed {
		fill = pal.inset
	}
	color := pal.text
	if c.waits(p.shown.busy) {
		color = pal.dim
	}
	p.canvas.box(r, radiusS, fill, pal.control.mix(pal.hover, c.heat))
	s := plain(label)
	w, _ := p.canvas.measure(s, r.w, fontButton)
	x := r.x + (r.w-w-22)/2
	p.canvas.text(glyph, rect{x, r.y, 16, r.h}, fontGlyph, color)
	p.canvas.text(s, rect{x + 22, r.y, w + 2, r.h}, fontButton, color)
}

func (p *window) heroCard() {
	c, g, pal, v := p.canvas, p.geo, p.pal, &p.shown
	edge, soft := pal.line, argb(0)
	switch v.phase {
	case phaseOn:
		edge, soft = pal.okLine, pal.okSoft
	case phaseConnecting:
		edge, soft = pal.warnLine, pal.warnSoft
	}
	c.fill(g.hero, radiusL, pal.surface)
	if soft != 0 && !p.contrast {
		c.glow(g.hero, radiusL, g.hero.x+g.hero.w/2, g.hero.y+g.power.h/2, 230, 230, soft)
	}
	c.border(g.hero, radiusL, 1, edge)

	p.powerButton(edge, soft)

	// The title and the time are centered together.
	titleW, _ := c.measure(v.title, g.title.w, fontTitle)
	pillW := float32(0)
	if v.uptime != "" {
		pillW, _ = c.measure(v.uptime, 200, fontPill)
		pillW += 18 + 10
	}
	x := g.title.x + (g.title.w-titleW-pillW)/2
	color := pal.text
	if v.phase == phaseBroken {
		color = pal.danger
	}
	c.text(v.title, rect{x, g.title.y, titleW + 2, g.title.h}, fontTitle, color)
	if v.uptime != "" {
		p.pill(v.uptime, x+titleW+10, g.title.y+g.title.h/2+1, pal.okText, soft, edge)
	}
	color = pal.dim
	if v.bad {
		color = pal.danger
	}
	c.text(v.sub, g.sub, fontSub, color)

	c.rule(g.exit.x, g.traffic.right(), g.exit.y-14, pal.line)
	p.fact(g.exit, p.text.exit, v.exit)
	p.fact(g.scope, p.text.scope, v.scope)
	p.fact(g.traffic, p.text.traffic, v.traffic)
	p.fact(g.latency, p.text.latency, v.latency)
	p.button(p.measureButton, g.measure, glyphRefresh, p.text.measure)
}

func (p *window) powerButton(edge, soft argb) {
	c, pal, b := p.canvas, p.pal, p.powerButtonControl
	r := p.geo.power
	if p.shown.phase == phaseOff || p.shown.phase == phaseBroken {
		edge = pal.control
	}
	fill, opacity := pal.raised, float32(1)
	size := -2 * b.heat // grows a little under the pointer
	if b.pressed {
		size = 2
	}
	if p.shown.busy && p.shown.phase != phaseConnecting {
		opacity = 0.72
	}
	if b.heat > 0 && p.shown.phase != phaseConnecting {
		edge = edge.mix(pal.hover, b.heat)
	}
	button := r.inset(size)
	c.fill(button, 32, fill)
	if soft != 0 {
		c.fill(button, 32, soft)
	}
	c.border(button, 32, 2, edge)
	switch p.shown.phase {
	case phaseOn:
		c.border(r.inset(-7), 38, 2, edge)
	case phaseConnecting:
		// A slow breath: the ring widens and fades.
		wave := float32(1-math.Cos(p.pulse*2*math.Pi)) / 2
		c.border(r.inset(-7-4*wave), 38+4*wave, 2, edge.fade(1-0.7*wave))
	}
	const picture = 86
	c.picture(r.inset((r.w-picture)/2+size), picture, opacity)
}

func (p *window) fact(r rect, label, value string) {
	c, pal := p.canvas, p.pal
	c.box(r, radiusS, pal.raised, pal.line)
	c.text(label, rect{r.x + 11, r.y + 7, r.w - 18, 16}, fontLabel, pal.dim)
	c.text(value, rect{r.x + 11, r.y + 25, r.w - 18, 19}, fontData, pal.text)
}

func (p *window) servicesCard() {
	c, g, pal := p.canvas, p.geo, p.pal
	c.box(g.services, radiusL, pal.surface, pal.line)
	c.text(p.text.services, g.heading, fontHeading, pal.text)
	w, _ := c.measure(p.text.servicesMeta, g.heading.w, fontSmall)
	c.text(p.text.servicesMeta, rect{g.heading.right() - w - 1, g.heading.y, w + 2, g.heading.h}, fontSmall, pal.dim)
	c.text(p.hint(), g.hint, fontHint, pal.dim)

	x := g.sums.x
	for i, r := range summaryRoutes {
		c.fill(rect{x, g.sums.y + 5, 8, 8}, 2, pal.route(r))
		x += 14
		for _, part := range []struct {
			s     string
			f     font
			color argb
			after float32
		}{{p.text.short[r], fontSmall, pal.dim, 6}, {fmt.Sprint(p.shown.counts[i]), fontCount, pal.text, 16}} {
			w, _ := c.measure(part.s, g.sums.w, part.f)
			c.text(part.s, rect{x, g.sums.y, w + 2, g.sums.h}, part.f, part.color)
			x += w + part.after
		}
	}
	c.text(p.shown.openNow, g.now, fontSmall, pal.text)
	for i := range p.services {
		p.tile(i)
	}
}

func (p *window) tile(i int) {
	c, pal, r, s := p.canvas, p.pal, p.geo.tiles[i], p.services[i]
	box := p.choices[i]
	route := offered(s)[p.selected[i]]
	fill := pal.raised.mix(pal.high, box.heat)
	c.box(r, radiusM, fill, pal.line.mix(pal.hover, box.heat))

	// The colored edge follows the rounded corners and thins out towards them.
	c.clip(rect{r.x, r.y, radiusM - 2, r.h}, func() {
		in := c.lineWidth(1)
		c.fill(r, radiusM, pal.surface)
		c.fill(r, radiusM, pal.route(route))
		c.fill(rect{r.x + 3, r.y + in, r.w - 3 - in, r.h - 2*in}, radiusM-2, fill)
	})

	right := r.right() - 10
	if blocked(s) {
		w, _ := c.measure(p.text.blocked, 120, fontBadge)
		badge := rect{right - w - 14, r.y + 10, w + 14, 18}
		c.box(badge, 9, pal.warnSoft, pal.warnLine)
		c.text(p.text.blocked, badge, fontBadge, pal.warnText)
		right = badge.x - 6
	}
	name := rect{r.x + 14, r.y + 9, right - r.x - 14, 20}
	open := p.isRunning(s.ID)
	if open {
		name.w -= 14
	}
	c.text(p.text.serviceName(s), name, fontStrong, pal.text)
	if open {
		w, _ := c.measure(p.text.serviceName(s), name.w, fontStrong)
		c.dot(name.x+w+11, name.y+name.h/2+1, 7, pal.okSoft)
		c.dot(name.x+w+11, name.y+name.h/2+1, 4, pal.ok)
	}
	color := pal.text
	if route == config.RouteAuto {
		color = pal.dim
	}
	c.text(p.text.routes[route], rect{r.x + 14, r.y + 31, r.w - 14 - 28, 18}, fontSmall, color)
	c.text(glyphChevron, rect{r.right() - 26, r.y + 31, 16, 18}, fontChevron, pal.dim)
}

// listEntry draws one line of an open list on a surface of its own.
func (p *window) listEntry(r rect, s config.Service, entry int, marked bool) {
	c, pal := p.canvas, p.pal
	route := offered(s)[entry]
	c.clear(pal.raised)
	color := pal.text
	if marked {
		if p.contrast {
			c.border(r, 0, 2, pal.focus)
		} else {
			c.fill(r.inset(3), 6, pal.high)
			c.fill(rect{r.x + 3, r.y + r.h/2 - 7, 3, 14}, 1.5, pal.focus)
		}
	}
	c.fill(rect{r.x + 14, r.y + r.h/2 - 4, 8, 8}, 2, pal.route(route))
	c.text(p.text.entry(s, route), rect{r.x + 31, r.y, r.w - 36, r.h}, fontBody, color)
}

// focusRing marks the control the keyboard is on; the mouse needs no such mark.
func (p *window) focusRing() {
	if p.focused == nil || !p.active || !p.keyboard {
		return
	}
	radius, away := float32(radiusM), float32(3)
	switch p.focused {
	case p.powerButtonControl:
		radius, away = 32, 11 // around the ring of an open connection
	case p.moreButton, p.measureButton:
		radius = radiusS
	}
	p.canvas.border(p.focused.at.inset(-away), radius+away, 2, p.pal.focus)
}
