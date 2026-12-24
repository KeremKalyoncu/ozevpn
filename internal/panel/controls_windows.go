//go:build windows

package panel

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"

	"ozevpn/internal/config"
)

const (
	wmSetFocus       = 0x0007
	wmKillFocus      = 0x0008
	wmSetCursor      = 0x0020
	wmGetDlgCode     = 0x0087
	wmMouseMove      = 0x0200
	wmMouseWheel     = 0x020A
	wmLButtonUp      = 0x0202
	wmCaptureChanged = 0x0215
	wmMouseLeave     = 0x02A3
	cbAddString      = 0x0143
	cbGetCurSel      = 0x0147
	cbResetContent   = 0x014B
	cbSetCurSel      = 0x014E
	cbSetHeight      = 0x0153
	cbDropped        = 0x0157
	cbSetListWidth   = 0x0160

	wsChild       = 0x40000000 | 0x10000000 // visible
	wsTabStop     = 0x00010000 | 0x00020000 // each its own group, so arrow keys stay in it
	bsOwnerDraw   = 0x000B
	cbsDrawnList  = 0x0003 | 0x0010 | 0x0200 | 0x00200000 // a fixed list, entries drawn by us from its texts
	odsSelected   = 0x0001
	odsClosed     = 0x1000 // the entry shown while the list is closed
	odtComboBox   = 3
	vkTab         = 0x09
	vkReturn      = 0x0D
	listEntryH    = 34
	listEntryMinW = 250
)

// control is a child window. Windows gives it focus, keys and a screen reader's view of it; what
// it looks like comes from the window's picture.
type control struct {
	hwnd     uintptr
	list     uintptr // the drop-down window of a list
	at       rect
	text     string // as last given to Windows
	heat     float32
	hot      bool // under the pointer
	pressed  bool
	live     bool // a screen reader announces its changes
	isButton bool
	action   bool // has to wait while something is running
}

func (c *control) waits(busy bool) bool { return c.action && busy }

func (c *control) isOpen() bool {
	r, _, _ := sendMessage.Call(c.hwnd, cbDropped, 0, 0)
	return r != 0
}

func (c *control) setText(s string) (changed bool) {
	if c.text == s { // rewriting the same text makes screen readers repeat it
		return false
	}
	c.text = s
	_, _, _ = setWindowText.Call(c.hwnd, uintptr(unsafe.Pointer(wide(s))))
	return true
}

type drawItem struct {
	kind, id, item, _, state uint32
	hwnd, dc                 uintptr
	place                    [4]int32
	_                        uintptr
}

func (p *window) add(class string, style uintptr, id int, place rect) *control {
	c := &control{at: place}
	c.hwnd, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(wide(class))), 0, wsChild|style, 0, 0, 0, 0, p.hwnd, uintptr(id), 0, 0)
	c.isButton = class == "BUTTON"
	p.controls = append(p.controls, c)
	p.byHandle[c.hwnd] = c
	_, _, _ = comctl32.NewProc("SetWindowSubclass").Call(c.hwnd, controlProc, 1, 0)
	return c
}

func (p *window) label(place rect, live bool) *control {
	c := p.add("STATIC", 0, 0, place)
	if c.live = live; live {
		p.makeLive(c.hwnd)
	}
	return c
}

// build creates the controls in the order the Tab key and a screen reader visit them.
func (p *window) build() {
	g := &p.geo
	p.powerButtonControl = p.add("BUTTON", wsTabStop|bsOwnerDraw, idConnect, g.power)
	p.titleText = p.label(g.title, true)
	p.uptimeText = p.label(g.uptime, false)
	p.subText = p.label(g.sub, true)
	p.exitText = p.label(g.exit, false)
	p.scopeText = p.label(g.scope, false)
	p.trafficText = p.label(g.traffic, false)
	p.latencyText = p.label(g.latency, true)
	p.measureButton = p.add("BUTTON", wsTabStop|bsOwnerDraw, idMeasure, g.measure)
	p.moreButton = p.add("BUTTON", wsTabStop|bsOwnerDraw, idMore, g.more)
	p.powerButtonControl.action, p.measureButton.action = true, true
	p.headingText = p.label(g.heading, false)
	p.hintText = p.label(g.hint, false)
	p.sumsText = p.label(g.sums, false)
	p.openText = p.label(g.now, false)
	for i := range p.services {
		// A label right before a list is how Windows names the list for screen readers. It lies
		// under the list and shows the same picture.
		p.label(g.tiles[i], false)
		box := p.add("COMBOBOX", wsTabStop|cbsDrawnList, idFirstChoice+i, g.tiles[i])
		info := struct {
			size         uint32
			item, button [4]int32
			state        uint32
			combo, edit  uintptr
			list         uintptr
		}{}
		info.size = uint32(unsafe.Sizeof(info))
		_, _, _ = user32.NewProc("GetComboBoxInfo").Call(box.hwnd, uintptr(unsafe.Pointer(&info)))
		box.list = info.list
		round := uint32(3) // small round corners, Windows 11 only
		_, _, _ = setAttribute.Call(box.list, 33, uintptr(unsafe.Pointer(&round)), 4)
		p.choices = append(p.choices, box)
	}
	p.fillLists()
}

func (p *window) fillLists() {
	for i, s := range p.services {
		box := p.choices[i].hwnd
		_, _, _ = sendMessage.Call(box, cbResetContent, 0, 0)
		for _, r := range offered(s) {
			_, _, _ = sendMessage.Call(box, cbAddString, 0, uintptr(unsafe.Pointer(wide(p.text.entry(s, r)))))
		}
		_, _, _ = sendMessage.Call(box, cbSetCurSel, uintptr(p.selected[i]), 0)
	}
}

// offered are the entries of a service's list, in order.
func offered(s config.Service) []config.Route {
	return append([]config.Route{config.RouteAuto}, s.Routes...)
}

// nameControls gives the controls the texts the picture shows, for screen readers.
func (p *window) nameControls() {
	v, t := &p.shown, &p.text
	power := t.connect
	switch v.phase {
	case phaseOn:
		power = t.disconnect
	case phaseConnecting:
		power = t.connecting
	}
	p.powerButtonControl.setText(power)
	p.measureButton.setText(t.measure)
	p.moreButton.setText(t.more)
	p.uptimeText.setText(v.uptime)
	p.exitText.setText(t.exit + ": " + v.exit)
	p.scopeText.setText(t.scope + ": " + v.scope)
	p.trafficText.setText(t.traffic + ": " + v.traffic)
	p.headingText.setText(t.services)
	p.hintText.setText(t.hint)
	p.openText.setText(v.openNow)
	var sums []string
	for i, r := range summaryRoutes {
		sums = append(sums, fmt.Sprintf("%s: %d", t.short[r], v.counts[i]))
	}
	p.sumsText.setText(strings.Join(sums, ", "))
	for _, c := range []struct {
		*control
		text string
	}{{p.titleText, v.title}, {p.subText, v.sub}, {p.latencyText, t.latency + ": " + v.latency}} {
		if c.setText(c.text) {
			announce(c.hwnd)
		}
	}
	for i, s := range p.services {
		previous, _, _ := user32.NewProc("GetWindow").Call(p.choices[i].hwnd, 3)
		if label := p.byHandle[previous]; label != nil {
			label.setText(t.spoken(s, p.isRunning(s.ID)))
		}
	}
}

// pixels is r on the current picture.
func (p *window) pixels(r rect) (x, y, w, h int) {
	s := float64(p.canvas.scale)
	x, y = int(math.Round(float64(r.x)*s)), int(math.Round(float64(r.y)*s))
	return x, y, int(math.Round(float64(r.right())*s)) - x, int(math.Round(float64(r.bottom())*s)) - y
}

func (p *window) placeControls() {
	const noZOrder, noActivate, noRedraw = 0x4, 0x10, 0x8
	for _, c := range p.controls {
		x, y, w, h := p.pixels(c.at)
		if c.list != 0 {
			// The closed list is as tall as its entry plus a frame that depends on the theme.
			_, _, _ = sendMessage.Call(c.hwnd, cbSetHeight, 0, uintptr(listEntryH*p.canvas.scale))
			_, _, _ = sendMessage.Call(c.hwnd, cbSetHeight, ^uintptr(0), uintptr(h))
			_, _, _ = sendMessage.Call(c.hwnd, cbSetListWidth, uintptr(listEntryMinW*p.canvas.scale), 0)
			var is [4]int32
			_, _, _ = user32.NewProc("GetWindowRect").Call(c.hwnd, uintptr(unsafe.Pointer(&is)))
			_, _, _ = sendMessage.Call(c.hwnd, cbSetHeight, ^uintptr(0), uintptr(2*h-int(is[3]-is[1])))
		}
		_, _, _ = setWindowPos.Call(c.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), noZOrder|noActivate|noRedraw)
	}
}

// copyTo paints a window from the picture: the main window, or the control at x, y.
func (p *window) copyTo(hwnd uintptr, x, y int) {
	var ps [72]byte
	dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	p.copyPart(dc, x, y)
	_, _, _ = endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (p *window) copyPart(dc uintptr, x, y int) {
	if p.picture != nil {
		_, _, _ = bitBlt.Call(dc, 0, 0, uintptr(p.picture.w), uintptr(p.picture.h), p.picture.dc, uintptr(x), uintptr(y), copyPixels)
	}
}

func (p *window) drawItem(d *drawItem) {
	c := p.byHandle[d.hwnd]
	if c == nil {
		return
	}
	x, y, _, _ := p.pixels(c.at)
	if d.kind != odtComboBox {
		if pressed := d.state&odsSelected != 0 && !c.waits(p.shown.busy); pressed != c.pressed {
			c.pressed = pressed
			p.render(c.at.inset(-14))
		}
		p.copyPart(d.dc, x, y)
		return
	}
	if d.state&odsClosed != 0 { // the tile shows it
		return
	}
	i := int(d.id) - idFirstChoice
	if i < 0 || i >= len(p.services) || int(d.item) >= len(offered(p.services[i])) {
		return
	}
	w, h := int(d.place[2]-d.place[0]), int(d.place[3]-d.place[1])
	line, err := newSurface(w, h)
	if err != nil {
		return
	}
	defer line.free()
	place := rect{0, 0, float32(w) / p.canvas.scale, float32(h) / p.canvas.scale}
	if p.canvas.draw(line, place, func() { p.listEntry(place, p.services[i], int(d.item), d.state&odsSelected != 0) }) == nil {
		_, _, _ = bitBlt.Call(d.dc, uintptr(d.place[0]), uintptr(d.place[1]), uintptr(w), uintptr(h), line.dc, 0, 0, copyPixels)
	}
}

var (
	defSubclassProc = comctl32.NewProc("DefSubclassProc")
	controlProc     = syscall.NewCallback(func(hwnd, msg, wParam, lParam, _, _ uintptr) uintptr {
		if w := current; w != nil {
			if c := w.byHandle[hwnd]; c != nil {
				if r, done := w.controlMessage(c, msg, wParam, lParam); done {
					return r
				}
			}
		}
		r, _, _ := defSubclassProc.Call(hwnd, msg, wParam, lParam)
		if w := current; w != nil {
			w.afterMessage(hwnd, msg)
		}
		return r
	})
)

func (p *window) controlMessage(c *control, msg, wParam, lParam uintptr) (result uintptr, done bool) {
	switch msg {
	case wmPaint:
		if c.list == 0 && c.focusable() {
			return 0, false // an owner-drawn button asks for its picture with wmDrawItem
		}
		x, y, _, _ := p.pixels(c.at)
		p.copyTo(c.hwnd, x, y)
		return 0, true
	case wmEraseBkgnd:
		return 1, true
	case wmSetText:
		if c.focusable() {
			return 0, false
		}
		// A STATIC would paint itself in the system colors at once, outside wmPaint: a white flash.
		r, _, _ := defWindowProc.Call(c.hwnd, msg, wParam, lParam)
		return r, true
	case wmSetCursor:
		if !c.focusable() {
			return 0, false
		}
		shape := uintptr(32649) // hand
		if c.waits(p.shown.busy) {
			shape = 32512
		}
		_, _, _ = user32.NewProc("SetCursor").Call(cursor(shape))
		return 1, true
	case wmMouseWheel:
		// Turning the wheel over a closed list would change the route unnoticed.
		return 0, c.list != 0 && !c.isOpen()
	case wmMouseMove:
		if !c.hot && c.focusable() {
			track := struct {
				size, flags uint32
				hwnd        uintptr
				hover       uint32
			}{flags: 2, hwnd: c.hwnd}
			track.size = uint32(unsafe.Sizeof(track))
			_, _, _ = user32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&track)))
			p.setHot(c, true)
		}
	case wmMouseLeave:
		p.setHot(c, false)
	case wmSetFocus:
		p.focused = c
		p.active = true
		p.renderAll()
	case wmKillFocus:
		// focused is kept, so that returning to the window returns to the control.
		p.active = false
		p.renderAll()
	}
	return 0, false
}

func (c *control) focusable() bool { return c.list != 0 || c.isButton }

// afterMessage covers what a list paints on its own outside wmPaint.
func (p *window) afterMessage(hwnd, msg uintptr) {
	c := p.byHandle[hwnd]
	if c == nil || c.list == 0 {
		return
	}
	switch msg {
	case wmSetFocus, wmKillFocus, wmKeyDown, wmMouseMove, wmMouseLeave, wmLButtonDown, wmLButtonUp, cbSetCurSel, wmCommand, wmCaptureChanged:
		x, y, _, _ := p.pixels(c.at)
		dc, _, _ := user32.NewProc("GetDC").Call(hwnd)
		p.copyPart(dc, x, y)
		_, _, _ = user32.NewProc("ReleaseDC").Call(hwnd, dc)
	}
}

func (p *window) setHot(c *control, hot bool) {
	if c.hot == hot {
		return
	}
	c.hot = hot
	if c.list != 0 {
		p.render(p.geo.hint) // explains the route under the pointer
	}
	p.animate()
}

// press runs a button's command. BM_CLICK would do the same, but Windows may drop it when another
// window becomes active at that moment.
func (p *window) press(c *control) {
	id, _, _ := user32.NewProc("GetDlgCtrlID").Call(c.hwnd)
	p.command(int(id), 0)
}

// key handles what IsDialogMessage does not do for controls we draw. It returns true when the
// message is used up.
func (p *window) key(m *message) bool {
	switch m.id {
	case wmLButtonDown:
		if p.keyboard {
			p.keyboard = false
			p.renderAll()
		}
	case wmKeyDown, wmSysKeyDown:
		if !p.keyboard && (m.id == wmKeyDown || m.wParam == vkTab) {
			p.keyboard = true
			p.renderAll()
		}
		if c := p.byHandle[m.hwnd]; m.id == wmKeyDown && m.wParam == vkReturn && c != nil {
			if c.isButton {
				p.press(c)
				return true
			}
			if c.list != 0 && !c.isOpen() {
				const showList = 0x014F
				_, _, _ = sendMessage.Call(c.hwnd, showList, 1, 0)
				return true
			}
		}
	case wmSysChar:
		// Alt+C connects and disconnects in both languages, as in the web panel.
		if m.wParam == 'c' || m.wParam == 'C' {
			p.press(p.powerButtonControl)
			return true
		}
	}
	return false
}
