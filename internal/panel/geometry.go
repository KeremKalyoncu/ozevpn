package panel

// rect is a place in the window in 96-DPI units.
type rect struct{ x, y, w, h float32 }

func (r rect) inset(d float32) rect { return rect{r.x + d, r.y + d, r.w - 2*d, r.h - 2*d} }

func (r rect) right() float32  { return r.x + r.w }
func (r rect) bottom() float32 { return r.y + r.h }

const (
	margin   = 16
	padding  = 20
	gap      = 8
	tileW    = 190
	tileH    = 58
	factH    = 52
	heroW    = 336
	cardTop  = 64
	gridTop  = 134 // inside the services card
	minCard  = 472 // the hero card's own content
	maxRows  = 6
	minCols  = 3
	powerBtn = 122
)

// geometry is where everything goes, for any scale.
type geometry struct {
	w, h float32

	logo, brand, more                  rect
	hero, power, title, uptime, sub    rect
	exit, scope, traffic, latency      rect
	measure                            rect
	services, heading, hint, sums, now rect
	tiles                              []rect
}

func arrange(services int) geometry {
	cols := max(minCols, (services+maxRows-1)/maxRows)
	rows := (services + cols - 1) / cols
	cardH := max(minCard, float32(gridTop+rows*(tileH+gap)-gap+padding))
	cardW := float32(2*padding + cols*(tileW+gap) - gap)

	var g geometry
	g.hero = rect{margin, cardTop, heroW, cardH}
	g.services = rect{g.hero.right() + 12, cardTop, cardW, cardH}
	g.w, g.h = g.services.right()+margin, cardTop+cardH+margin

	g.logo = rect{margin + 2, 15, 34, 34}
	g.brand = rect{g.logo.right() + 10, 15, 300, 34}
	g.more = rect{g.w - margin - 158, 14, 158, 36}

	left, inner := g.hero.x+margin, g.hero.w-2*margin
	g.power = rect{g.hero.x + (g.hero.w-powerBtn)/2, cardTop + 32, powerBtn, powerBtn}
	g.title = rect{left, g.power.bottom() + 18, inner, 28}
	g.uptime = rect{left + inner*2/3, g.title.y, inner / 3, 28}
	g.sub = rect{left, g.title.bottom() + 4, inner, 54}

	// The boxes sit at the bottom of the card, however tall the grid makes it.
	half := (inner - gap) / 2
	y := g.hero.bottom() - margin - 3*factH - 2*gap
	g.exit = rect{left, y, half, factH}
	g.scope = rect{left + half + gap, y, half, factH}
	g.traffic = rect{left, y + factH + gap, inner, factH}
	g.latency = rect{left, y + 2*(factH+gap), inner - 92 - gap, factH}
	g.measure = rect{left + inner - 92, y + 2*(factH+gap), 92, factH}

	left, inner = g.services.x+padding, g.services.w-2*padding
	g.heading = rect{left, cardTop + 16, inner, 24}
	g.hint = rect{left, cardTop + 44, inner, 36}
	g.sums = rect{left, cardTop + 84, inner, 18}
	g.now = rect{left, cardTop + 106, inner, 18}
	for i := range services {
		g.tiles = append(g.tiles, rect{left + float32(i%cols*(tileW+gap)), cardTop + gridTop + float32(i/cols*(tileH+gap)), tileW, tileH})
	}
	return g
}

// fitScale is the monitor's scale, or less when the window would not fit the screen at it. Both
// sizes are in pixels and leave out the window's frame.
func (g geometry) fitScale(dpi, maxW, maxH int) float32 {
	return min(float32(dpi)/96, float32(maxW)/g.w, float32(maxH)/g.h)
}
