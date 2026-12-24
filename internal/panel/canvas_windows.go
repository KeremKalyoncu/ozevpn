//go:build windows

package panel

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"syscall"
	"unsafe"
)

// The window is drawn with Direct2D and DirectWrite, the text engine browsers use, through a
// software target: a graphics device would load the display driver into the process and cost far
// more memory than the window needs.
var (
	d2d1   = syscall.NewLazyDLL("d2d1.dll")
	dwrite = syscall.NewLazyDLL("dwrite.dll")

	bitBlt             = gdi32.NewProc("BitBlt")
	createCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection   = gdi32.NewProc("CreateDIBSection")
	selectObject       = gdi32.NewProc("SelectObject")
	deleteDC           = gdi32.NewProc("DeleteDC")
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	iidD2D1Factory   = guid{0x06152247, 0x6f50, 0x465a, [8]byte{0x92, 0x45, 0x11, 0x8b, 0xfd, 0x3b, 0x60, 0x07}}
	iidDWriteFactory = guid{0xb859ee5a, 0xd838, 0x4b5b, [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
)

// comObject is any COM interface; methods are called by their place in its table.
type comObject struct{ vtbl *[64]uintptr }

// Places in the method tables, from d2d1.h and dwrite.h.
const (
	comRelease = 2

	factoryCreateDCTarget = 16

	targetCreateBitmap    = 4
	targetCreateBrush     = 8
	targetCreateStops     = 9
	targetCreateRadial    = 11
	targetDrawLine        = 15
	targetDrawRoundedRect = 18
	targetFillRoundedRect = 19
	targetFillEllipse     = 21
	targetDrawBitmap      = 26
	targetDrawTextLayout  = 28
	targetSetTextAA       = 34
	targetPushClip        = 45
	targetPopClip         = 46
	targetClear           = 47
	targetBeginDraw       = 48
	targetEndDraw         = 49
	targetSetDPI          = 51
	targetBindDC          = 57
	brushSetColor         = 8
	writeFontCollection   = 3
	writeCreateFormat     = 15
	writeCreateLayout     = 18
	writeCreateEllipsis   = 20
	collectionFindFamily  = 5
	formatSetAlignment    = 3
	formatSetParagraph    = 4
	formatSetWrapping     = 5
	formatSetTrimming     = 9
	layoutGetMetrics      = 60
	errRecreateTarget     = 0x8899000C
	pixelFormatBGRA       = 87
	alphaPremultiplied    = 1
	alphaIgnore           = 3
	renderTargetSoftware  = 1
	interpolationLinear   = 1
	noWrap                = 1
	textGrayscale         = 2
	alignCenter           = 2
	paragraphCenter       = 2
	trimmingCharacter     = 1
	fontStretchNormal     = 5
	copyPixels            = 0x00CC0020
	defaultDPI            = 96
	antialiasPerPrimitive = 0
)

//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(hr) < 0 {
		return fmt.Errorf("COM method %d: 0x%08x", method, uint32(hr))
	}
	return nil
}

func (o *comObject) release() {
	if o != nil {
		_, _, _ = syscall.SyscallN(o.vtbl[comRelease], uintptr(unsafe.Pointer(o)))
	}
}

// f32 passes a float by value. Go copies the first four arguments to the float registers too.
func f32(v float32) uintptr { return uintptr(math.Float32bits(v)) }

// f32x2 passes a point or a size, eight bytes, by value.
func f32x2(x, y float32) uintptr { return f32(x) | f32(y)<<32 }

type roundedRect struct{ left, top, right, bottom, rx, ry float32 }

// argb is a color as 0xAARRGGBB.
type argb uint32

func (c argb) floats() [4]float32 {
	return [4]float32{float32(c>>16&255) / 255, float32(c>>8&255) / 255, float32(c&255) / 255, float32(c>>24) / 255}
}

// fade scales the color's opacity.
func (c argb) fade(by float32) argb { return c&0xffffff | argb(float32(c>>24)*by)<<24 }

// mix goes from c to to as t goes from 0 to 1.
func (c argb) mix(to argb, t float32) argb {
	var out argb
	for shift := 0; shift < 32; shift += 8 {
		a, b := float32(c>>shift&255), float32(to>>shift&255)
		out |= argb(a+(b-a)*t+0.5) << shift
	}
	return out
}

type font struct {
	family family
	size   float32
	weight int
	center bool // horizontally
	wrap   bool
}

type family int

const (
	sans family = iota
	mono
	icons
)

// familyNames are tried in order; the last ones exist on every supported Windows.
var familyNames = map[family][]string{
	sans:  {"Segoe UI Variable Text", "Segoe UI"},
	mono:  {"Cascadia Mono", "Consolas"},
	icons: {"Segoe Fluent Icons", "Segoe MDL2 Assets"},
}

// canvas draws into a memory bitmap that is then copied to the screen in one step.
type canvas struct {
	factory, write, target, brush, ellipsis *comObject

	families map[family]*uint16
	formats  map[font]*comObject
	logos    map[int]*comObject // by width in pixels
	logoPNG  []byte
	scale    float32 // pixels per unit
}

// surface is a bitmap with a device context to draw on.
type surface struct {
	dc, bitmap, before uintptr
	w, h               int
}

func newSurface(w, h int) (*surface, error) {
	header := struct {
		size          uint32
		w, h          int32
		planes, bits  uint16
		compression   uint32
		_, _, _, _, _ uint32
	}{size: 40, w: int32(w), h: -int32(h), planes: 1, bits: 32}
	var pixels uintptr
	s := &surface{w: w, h: h}
	s.dc, _, _ = createCompatibleDC.Call(0)
	s.bitmap, _, _ = createDIBSection.Call(s.dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if s.bitmap == 0 {
		_, _, _ = deleteDC.Call(s.dc)
		return nil, errors.New("no memory for the window's picture")
	}
	s.before, _, _ = selectObject.Call(s.dc, s.bitmap)
	return s, nil
}

func (s *surface) free() {
	if s == nil {
		return
	}
	_, _, _ = selectObject.Call(s.dc, s.before)
	_, _, _ = deleteObject.Call(s.bitmap)
	_, _, _ = deleteDC.Call(s.dc)
}

func newCanvas(logoPNG []byte) (*canvas, error) {
	c := &canvas{families: map[family]*uint16{}, formats: map[font]*comObject{}, logos: map[int]*comObject{}, scale: 1, logoPNG: logoPNG}
	if err := errors.Join(d2d1.Load(), dwrite.Load()); err != nil {
		return nil, err
	}
	hr, _, _ := d2d1.NewProc("D2D1CreateFactory").Call(0, uintptr(unsafe.Pointer(&iidD2D1Factory)), 0, uintptr(unsafe.Pointer(&c.factory)))
	if int32(hr) < 0 {
		return nil, fmt.Errorf("direct2d: 0x%08x", uint32(hr))
	}
	hr, _, _ = dwrite.NewProc("DWriteCreateFactory").Call(0, uintptr(unsafe.Pointer(&iidDWriteFactory)), uintptr(unsafe.Pointer(&c.write)))
	if int32(hr) < 0 {
		c.free()
		return nil, fmt.Errorf("directwrite: 0x%08x", uint32(hr))
	}
	if err := errors.Join(c.pickFamilies(), c.newTarget()); err != nil {
		c.free()
		return nil, err
	}
	return c, nil
}

func (c *canvas) pickFamilies() error {
	var installed *comObject
	if err := c.write.call(writeFontCollection, uintptr(unsafe.Pointer(&installed)), 0); err != nil {
		return err
	}
	defer installed.release()
	for f, names := range familyNames {
		for _, name := range names {
			var index uint32
			var found int32
			c.families[f] = wide(name)
			if installed.call(collectionFindFamily, uintptr(unsafe.Pointer(c.families[f])), uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&found))) == nil && found != 0 {
				break
			}
		}
	}
	return nil
}

func (c *canvas) newTarget() error {
	c.dropTarget()
	props := struct {
		kind, format, alpha uint32
		dpiX, dpiY          float32
		usage, level        uint32
	}{renderTargetSoftware, pixelFormatBGRA, alphaIgnore, 0, 0, 0, 0}
	if err := c.factory.call(factoryCreateDCTarget, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&c.target))); err != nil {
		return err
	}
	color := argb(0xffffffff).floats()
	return c.target.call(targetCreateBrush, uintptr(unsafe.Pointer(&color)), 0, uintptr(unsafe.Pointer(&c.brush)))
}

func (c *canvas) dropTarget() {
	c.dropLogos()
	c.brush.release()
	c.target.release()
	c.brush, c.target = nil, nil
}

// dropLogos forgets the pictures made for another scale.
func (c *canvas) dropLogos() {
	for _, o := range c.logos {
		o.release()
	}
	clear(c.logos)
}

func (c *canvas) free() {
	c.dropTarget()
	for _, f := range c.formats {
		f.release()
	}
	c.formats = nil
	c.ellipsis.release()
	c.write.release()
	c.factory.release()
}

// draw runs paint for the part of the surface inside clip.
func (c *canvas) draw(s *surface, clip rect, paint func()) error {
	bounds := [4]int32{0, 0, int32(s.w), int32(s.h)}
	if err := c.target.call(targetBindDC, s.dc, uintptr(unsafe.Pointer(&bounds))); err != nil {
		return err
	}
	c.void(targetSetDPI, f32(defaultDPI*c.scale), f32(defaultDPI*c.scale))
	c.void(targetBeginDraw)
	c.clip(clip, paint)
	hr, _, _ := syscall.SyscallN(c.target.vtbl[targetEndDraw], uintptr(unsafe.Pointer(c.target)), 0, 0)
	if uint32(hr) == errRecreateTarget {
		return errors.Join(errors.New("direct2d lost its target"), c.newTarget())
	}
	if int32(hr) < 0 {
		return fmt.Errorf("direct2d: 0x%08x", uint32(hr))
	}
	return nil
}

// void calls a drawing method; Direct2D reports their errors from EndDraw.
//
//go:uintptrescapes
func (c *canvas) void(method int, args ...uintptr) {
	_, _, _ = syscall.SyscallN(c.target.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(c.target))}, args...)...)
}

// snap moves v to a pixel edge, which keeps lines sharp at every scale.
func (c *canvas) snap(v float32) float32 {
	return float32(math.Round(float64(v*c.scale))) / c.scale
}

func (c *canvas) snapRect(r rect) rect {
	x, y := c.snap(r.x), c.snap(r.y)
	return rect{x, y, c.snap(r.x+r.w) - x, c.snap(r.y+r.h) - y}
}

// line is a whole number of pixels close to w units.
func (c *canvas) lineWidth(w float32) float32 {
	return float32(max(1, math.Round(float64(w*c.scale)))) / c.scale
}

func (c *canvas) use(color argb) uintptr {
	f := color.floats()
	_, _, _ = syscall.SyscallN(c.brush.vtbl[brushSetColor], uintptr(unsafe.Pointer(c.brush)), uintptr(unsafe.Pointer(&f)))
	return uintptr(unsafe.Pointer(c.brush))
}

func (c *canvas) clip(r rect, paint func()) {
	r = c.snapRect(r)
	edges := [4]float32{r.x, r.y, r.x + r.w, r.y + r.h}
	c.void(targetPushClip, uintptr(unsafe.Pointer(&edges)), antialiasPerPrimitive)
	paint()
	c.void(targetPopClip)
}

func (c *canvas) clear(color argb) {
	f := color.floats()
	c.void(targetClear, uintptr(unsafe.Pointer(&f)))
}

func rounded(r rect, radius float32) roundedRect {
	radius = min(radius, r.w/2, r.h/2)
	return roundedRect{r.x, r.y, r.x + r.w, r.y + r.h, radius, radius}
}

func (c *canvas) fill(r rect, radius float32, color argb) {
	rr := rounded(c.snapRect(r), radius)
	c.void(targetFillRoundedRect, uintptr(unsafe.Pointer(&rr)), c.use(color))
}

// border draws a line of the given width just inside r.
func (c *canvas) border(r rect, radius, width float32, color argb) {
	width = c.lineWidth(width)
	rr := rounded(c.snapRect(r).inset(width/2), radius-width/2)
	c.void(targetDrawRoundedRect, uintptr(unsafe.Pointer(&rr)), c.use(color), f32(width), 0)
}

func (c *canvas) box(r rect, radius float32, color, edge argb) {
	c.fill(r, radius, color)
	c.border(r, radius, 1, edge)
}

func (c *canvas) rule(x0, x1, y float32, color argb) {
	c.fill(rect{x0, y, x1 - x0, c.lineWidth(1)}, 0, color)
}

func (c *canvas) dot(x, y, radius float32, color argb) {
	e := [4]float32{x, y, radius, radius}
	c.void(targetFillEllipse, uintptr(unsafe.Pointer(&e)), c.use(color))
}

// glow fills r with a light that fades out from the point x, y.
func (c *canvas) glow(r rect, radius, x, y, rx, ry float32, color argb) {
	type stop struct {
		at    float32
		color [4]float32
	}
	points := [2]stop{{0, color.floats()}, {1, color.fade(0).floats()}}
	var stops, brush *comObject
	if c.target.call(targetCreateStops, uintptr(unsafe.Pointer(&points)), 2, 0, 0, uintptr(unsafe.Pointer(&stops))) != nil {
		return
	}
	defer stops.release()
	shape := [6]float32{x, y, 0, 0, rx, ry}
	if c.target.call(targetCreateRadial, uintptr(unsafe.Pointer(&shape)), 0, uintptr(unsafe.Pointer(stops)), uintptr(unsafe.Pointer(&brush))) != nil {
		return
	}
	defer brush.release()
	rr := rounded(c.snapRect(r), radius)
	c.void(targetFillRoundedRect, uintptr(unsafe.Pointer(&rr)), uintptr(unsafe.Pointer(brush)))
}

func (c *canvas) format(f font) *comObject {
	if o := c.formats[f]; o != nil {
		return o
	}
	var o *comObject
	if c.write.call(writeCreateFormat, uintptr(unsafe.Pointer(c.families[f.family])), 0, uintptr(f.weight), 0, fontStretchNormal, f32(f.size), uintptr(unsafe.Pointer(wide(""))), uintptr(unsafe.Pointer(&o))) != nil {
		return nil
	}
	if f.center {
		_ = o.call(formatSetAlignment, alignCenter)
	}
	if !f.wrap {
		_ = o.call(formatSetWrapping, noWrap)
		_ = o.call(formatSetParagraph, paragraphCenter)
	}
	if c.ellipsis == nil {
		_ = c.write.call(writeCreateEllipsis, uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&c.ellipsis)))
	}
	trim := [3]uint32{trimmingCharacter}
	_ = o.call(formatSetTrimming, uintptr(unsafe.Pointer(&trim)), uintptr(unsafe.Pointer(c.ellipsis)))
	c.formats[f] = o
	return o
}

func (c *canvas) layout(s string, w, h float32, f font) *comObject {
	format := c.format(f)
	text, err := syscall.UTF16FromString(s)
	if format == nil || err != nil {
		return nil
	}
	var o *comObject
	_ = c.write.call(writeCreateLayout, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(format)), f32(w), f32(h), uintptr(unsafe.Pointer(&o)))
	return o
}

// text draws s inside r: one line centered vertically, or wrapped from the top.
func (c *canvas) text(s string, r rect, f font, color argb) {
	if s == "" {
		return
	}
	if o := c.layout(s, max(0, r.w), r.h, f); o != nil {
		if f.family == icons { // colored fringes show on their thin lines
			c.void(targetSetTextAA, textGrayscale)
			defer c.void(targetSetTextAA, 0)
		}
		c.void(targetDrawTextLayout, f32x2(r.x, r.y), uintptr(unsafe.Pointer(o)), c.use(color), 0)
		o.release()
	}
}

// measure returns the size of s when it may be at most w wide.
func (c *canvas) measure(s string, w float32, f font) (width, height float32) {
	o := c.layout(s, w, 1000, f)
	if o == nil {
		return 0, 0
	}
	defer o.release()
	// DWRITE_TEXT_METRICS: left, top, width, width with trailing spaces, height, ...
	var m [9]float32
	_ = o.call(layoutGetMetrics, uintptr(unsafe.Pointer(&m)))
	return m[2], m[4]
}

// picture draws the lynx logo, prepared for a width of size units, into r.
func (c *canvas) picture(r rect, size, opacity float32) {
	px := int(math.Round(float64(size * c.scale)))
	logo := c.logos[px]
	if logo == nil {
		pix, err := scaledPNG(c.logoPNG, px)
		if err != nil {
			return
		}
		props := struct {
			format, alpha uint32
			dpiX, dpiY    float32
		}{pixelFormatBGRA, alphaPremultiplied, defaultDPI, defaultDPI}
		if c.target.call(targetCreateBitmap, uintptr(px)|uintptr(px)<<32, uintptr(unsafe.Pointer(&pix[0])), uintptr(px*4), uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&logo))) != nil {
			return
		}
		c.logos[px] = logo
	}
	r = c.snapRect(r)
	to := [4]float32{r.x, r.y, r.x + r.w, r.y + r.h}
	c.void(targetDrawBitmap, uintptr(unsafe.Pointer(logo)), uintptr(unsafe.Pointer(&to)), f32(opacity), interpolationLinear, 0)
}

// scaledPNG decodes a square picture and averages it to size x size premultiplied BGRA pixels.
func scaledPNG(data []byte, size int) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if size < 1 {
		return nil, errors.New("empty picture")
	}
	return scale(img, size), nil
}

func scale(img image.Image, size int) []byte {
	b := img.Bounds()
	out := make([]byte, size*size*4)
	for y := range size {
		for x := range size {
			// Each source pixel counts by how much of it the target pixel covers.
			x0, x1 := float64(x)*float64(b.Dx())/float64(size), float64(x+1)*float64(b.Dx())/float64(size)
			y0, y1 := float64(y)*float64(b.Dy())/float64(size), float64(y+1)*float64(b.Dy())/float64(size)
			var sum [4]float64
			area := (x1 - x0) * (y1 - y0)
			for sy := int(y0); float64(sy) < y1 && sy < b.Dy(); sy++ {
				for sx := int(x0); float64(sx) < x1 && sx < b.Dx(); sx++ {
					part := (min(x1, float64(sx+1)) - max(x0, float64(sx))) * (min(y1, float64(sy+1)) - max(y0, float64(sy))) / area
					r, g, bl, a := img.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
					for i, v := range [4]uint32{bl, g, r, a} {
						sum[i] += part * float64(v) / 257
					}
				}
			}
			for i, v := range sum {
				out[(y*size+x)*4+i] = byte(min(255, v+0.5))
			}
		}
	}
	return out
}
