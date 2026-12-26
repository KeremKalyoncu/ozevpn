// Command winicon builds the icon of the window program (ui/icon.ico) from the mascot. Small
// sizes are cut inside the picture's frame, which would otherwise take pixels from the face.
//
//	go run ./tools/winicon
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

var sizes = []int{16, 20, 24, 32, 40, 48, 64, 128, 256}

const (
	framedFrom = 64   // smaller pictures drop the frame
	inset      = 46   // frame width to cut, in pixels of the 512 px mascot
	corner     = 0.22 // corner radius of a cut picture, as a part of its side
)

func main() {
	f, err := os.Open("assets/mascot-lynx.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	mascot, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	ico, err := build(mascot)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("ui/icon.ico", ico, 0o644); err != nil {
		log.Fatal(err)
	}
}

func build(mascot image.Image) ([]byte, error) {
	var head, body bytes.Buffer
	offset := 6 + 16*len(sizes)
	_ = binary.Write(&head, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	for _, size := range sizes {
		from, round := mascot.Bounds(), 0.0
		if size < framedFrom {
			from, round = from.Inset(from.Dx()*inset/512), corner*float64(size)
		}
		var picture bytes.Buffer
		if err := png.Encode(&picture, shrink(mascot, from, size, round)); err != nil {
			return nil, err
		}
		head.Write([]byte{byte(size), byte(size), 0, 0}) // 256 wraps to 0, as the format wants
		_ = binary.Write(&head, binary.LittleEndian, []uint16{1, 32})
		_ = binary.Write(&head, binary.LittleEndian, []uint32{uint32(picture.Len()), uint32(offset + body.Len())})
		body.Write(picture.Bytes())
	}
	return append(head.Bytes(), body.Bytes()...), nil
}

// shrink averages every source pixel under each target pixel, which keeps thin lines (whiskers,
// ear tufts) that nearest or bilinear sampling loses. round cuts the corners.
func shrink(src image.Image, from image.Rectangle, size int, round float64) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			x0, x1 := from.Min.X+x*from.Dx()/size, from.Min.X+(x+1)*from.Dx()/size
			y0, y1 := from.Min.Y+y*from.Dy()/size, from.Min.Y+(y+1)*from.Dy()/size
			var r, g, b, a, n float64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					pr, pg, pb, pa := src.At(sx, sy).RGBA() // already multiplied by alpha
					r, g, b, a, n = r+float64(pr), g+float64(pg), b+float64(pb), a+float64(pa), n+1
				}
			}
			keep := coverage(float64(x)+0.5, float64(y)+0.5, float64(size), round) / n / 257
			out.SetRGBA(x, y, color.RGBA{uint8(r * keep), uint8(g * keep), uint8(b * keep), uint8(a * keep)})
		}
	}
	return out
}

// coverage is how much of the pixel at (x, y) lies inside a square with rounded corners.
func coverage(x, y, side, round float64) float64 {
	dx := math.Max(0, math.Max(round-x, x-(side-round)))
	dy := math.Max(0, math.Max(round-y, y-(side-round)))
	if round == 0 {
		return 1
	}
	return math.Max(0, math.Min(1, round-math.Hypot(dx, dy)+0.5))
}
