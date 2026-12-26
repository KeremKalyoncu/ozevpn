//go:build windows

package panel

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

func noticeVisible(n *Notices) bool {
	r, _, _ := user32.NewProc("IsWindowVisible").Call(n.hwnd)
	return r != 0
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); {
		if time.Now().After(end) {
			t.Fatal("timed out: " + what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// savePicture writes what the card shows when OZEVPN_SHOT_DIR is set, for review by eye.
func savePicture(t *testing.T, n *Notices, name string) {
	time.Sleep(100 * time.Millisecond) // the window paints after it is shown
	dir := os.Getenv("OZEVPN_SHOT_DIR")
	if dir == "" {
		return
	}
	w, h := n.picture.w, n.picture.h
	shot, err := newSurface(w, h)
	if err != nil {
		t.Fatal(err)
	}
	defer shot.free()
	// PrintWindow asks the window itself, so other windows on the screen are never captured.
	_, _, _ = user32.NewProc("PrintWindow").Call(n.hwnd, shot.dc, 2)
	info := struct {
		size          uint32
		w, h          int32
		planes, bits  uint16
		compression   uint32
		_, _, _, _, _ uint32
	}{size: 40, w: int32(w), h: -int32(h), planes: 1, bits: 32}
	pix := make([]byte, w*h*4)
	_, _, _ = gdi32.NewProc("GetDIBits").Call(shot.dc, shot.bitmap, 0, uintptr(h), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&info)), 0)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(pix); i += 4 {
		copy(img.Pix[i:], []byte{pix[i+2], pix[i+1], pix[i], 255})
	}
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}

func TestNoticeCard(t *testing.T) {
	var clicks, sounds atomic.Int32
	var sound, mute, full atomic.Bool
	sound.Store(true)
	mute.Store(true)
	n := NewNotices(NoticeOptions{
		OnClick: func() { clicks.Add(1) }, Sound: sound.Load, MuteFullscreen: mute.Load,
		theme: "dark", lasts: time.Minute, fullscreen: full.Load, play: func() { sounds.Add(1) },
	})
	defer n.Close()

	foreground := user32.NewProc("GetForegroundWindow")
	before, _, _ := foreground.Call()
	if !n.Show("Discord açıldı", "Discord şu an DPI kırıcıdan gidiyor. Başka bir yol denemek için tıkla.") {
		t.Fatal("not shown")
	}
	waitFor(t, "card visible", func() bool { return noticeVisible(n) })
	after, _, _ := foreground.Call()
	if after == n.hwnd && before != n.hwnd {
		t.Error("the card took the focus")
	}
	style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(n.hwnd, ^uintptr(19)) // GWL_EXSTYLE
	for name, bit := range map[string]uintptr{"topmost": 0x8, "tool window": 0x80, "no activate": 0x08000000} {
		if style&bit == 0 {
			t.Errorf("not %s", name)
		}
	}
	var bounds, work [4]int32
	_, _, _ = user32.NewProc("GetWindowRect").Call(n.hwnd, uintptr(unsafe.Pointer(&bounds)))
	_, _, _ = systemInfo.Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	if bounds[2] > work[2] || bounds[3] > work[3] || work[2]-bounds[2] > 40 || work[3]-bounds[3] > 40 {
		t.Errorf("not at the bottom right: window %v, work area %v", bounds, work)
	}
	savePicture(t, n, "notice-dark.png")
	if sounds.Load() != 1 {
		t.Errorf("sounds %d", sounds.Load())
	}

	_, _, _ = sendMessage.Call(n.hwnd, wmLButtonUp, 0, 20|40<<16)
	waitFor(t, "click", func() bool { return clicks.Load() == 1 && !noticeVisible(n) })

	sound.Store(false)
	n.Show("OzeVPN çalışmaya devam ediyor", "Tamamen kapatmak için tepsi simgesine sağ tıklayıp Çıkış'ı seç.")
	waitFor(t, "second card", func() bool { return noticeVisible(n) })
	if sounds.Load() != 1 {
		t.Error("played with sound off")
	}
	savePicture(t, n, "notice-hint.png")
	// The close button closes without opening the panel.
	right := uintptr(n.picture.w - 15)
	_, _, _ = sendMessage.Call(n.hwnd, wmLButtonUp, 0, right|15<<16)
	waitFor(t, "closed", func() bool { return !noticeVisible(n) })
	time.Sleep(50 * time.Millisecond)
	if clicks.Load() != 1 {
		t.Error("the close button opened the panel")
	}

	full.Store(true)
	if !n.Show("sessiz", "sessiz") || noticeVisible(n) {
		t.Error("a full screen app must hold the notice back without a fallback")
	}
	mute.Store(false)
	n.Show("tam ekranda", "Susturma kapalı.")
	waitFor(t, "shown over full screen", func() bool { return noticeVisible(n) })
}

func TestNoticeHidesItself(t *testing.T) {
	var reading atomic.Bool
	reading.Store(true)
	n := NewNotices(NoticeOptions{theme: "light", lasts: 300 * time.Millisecond, fullscreen: func() bool { return false }, play: func() {},
		hovered: func(uintptr) bool { return reading.Load() }})
	defer n.Close()
	n.Show("Güncelleme", "OzeVPN v9.9.9 yayımlandı.")
	waitFor(t, "card visible", func() bool { return noticeVisible(n) })
	savePicture(t, n, "notice-light.png")
	time.Sleep(400 * time.Millisecond)
	if !noticeVisible(n) {
		t.Fatal("hidden while being read")
	}
	reading.Store(false)
	waitFor(t, "hidden after its time", func() bool { return !noticeVisible(n) })
	n.Close()
	if n.Show("kapalı", "kapalı") {
		t.Error("a closed card must report failure so the caller falls back")
	}
}
