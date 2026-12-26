//go:build windows

package panel

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"ozevpn/assets"
	"ozevpn/internal/winapi"
)

const (
	noticeClass = "OzeVPNNoticeWindowClass"
	wmNotice    = 0x8000 + 10

	noticeWidth  = 360
	noticeLasts  = 8 * time.Second
	noticeMargin = 12
)

var (
	noticeTitle = font{family: sans, size: 14, weight: 600}
	noticeBody  = font{family: sans, size: 13, weight: 400, wrap: true}
	noticeClose = font{family: icons, size: 10, weight: 400, center: true}

	// One card per process: Windows callbacks cannot be freed.
	noticesMu     sync.Mutex
	activeNotices *Notices
	noticeProc    = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		if n := activeNotices; n != nil && (n.hwnd == 0 || n.hwnd == hwnd) {
			return n.proc(hwnd, msg, wParam, lParam)
		}
		r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
		return r
	})
)

// Notices shows OzeVPN's own notification card: topmost, at the bottom right, never taking the
// focus. A newer notice replaces the one on screen.
type Notices struct {
	opts NoticeOptions

	mu          sync.Mutex
	hwnd        uintptr
	failed      bool
	title, text string // of the next notice to show

	// Owned by the window's thread.
	canvas  *canvas
	picture *surface
	pal     palette
	shown   struct{ title, text string }
	w, h    float32 // units
}

// NewNotices returns the card; its window is created with the first notice.
func NewNotices(o NoticeOptions) *Notices {
	if o.lasts == 0 {
		o.lasts = noticeLasts
	}
	if o.fullscreen == nil {
		o.fullscreen = fullscreenBusy
	}
	if o.hovered == nil {
		o.hovered = pointerOver
	}
	if o.play == nil {
		o.play = playNoticeSound
	}
	return &Notices{opts: o}
}

// fullscreenBusy reports a full screen game, video or presentation.
func fullscreenBusy() bool {
	var state int32
	hr, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("SHQueryUserNotificationState").Call(uintptr(unsafe.Pointer(&state)))
	// QUNS_BUSY, QUNS_RUNNING_D3D_FULL_SCREEN, QUNS_PRESENTATION_MODE
	return int32(hr) >= 0 && (state == 2 || state == 3 || state == 4)
}

func pointerOver(hwnd uintptr) bool {
	var at [2]int32
	var bounds [4]int32
	_, _, _ = user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&at)))
	_, _, _ = user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	return at[0] >= bounds[0] && at[0] < bounds[2] && at[1] >= bounds[1] && at[1] < bounds[3]
}

func playNoticeSound() {
	const async, alias = 0x1, 0x10000
	_, _, _ = syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW").Call(uintptr(unsafe.Pointer(wide("SystemNotification"))), 0, async|alias)
}

func on(setting func() bool) bool { return setting == nil || setting() }

// Show puts the notice on screen. It is true when the notice was taken care of, including being
// held back because of a full screen app; false means the caller should use another way.
func (n *Notices) Show(title, text string) bool {
	if n == nil {
		return false
	}
	if on(n.opts.MuteFullscreen) && n.opts.fullscreen() {
		slog.Info("notice_muted_fullscreen")
		return true
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.hwnd == 0 {
		if n.failed {
			return false
		}
		if err := n.start(); err != nil {
			n.failed = true
			slog.Warn("notice_window_failed", "error", err.Error())
			return false
		}
	}
	n.title, n.text = title, text
	ok, _, _ := postMessage.Call(n.hwnd, wmNotice, 0, 0)
	if ok != 0 && on(n.opts.Sound) {
		n.opts.play()
	}
	return ok != 0
}

// Close removes the card and its thread.
func (n *Notices) Close() {
	if n == nil {
		return
	}
	n.mu.Lock()
	hwnd := n.hwnd
	n.failed = true
	n.mu.Unlock()
	if hwnd != 0 {
		_, _, _ = sendMessage.Call(hwnd, wmClose, 0, 0)
	}
}

// start creates the window on a thread of its own. The caller holds mu.
func (n *Notices) start() error {
	ready := make(chan uintptr)
	failure := make(chan error, 1)
	go func() {
		// Never unlocked: Windows then ends the thread together with its DPI state.
		runtime.LockOSThread()
		noticesMu.Lock()
		defer noticesMu.Unlock()
		_, _, _ = user32.NewProc("SetThreadDpiAwarenessContext").Call(^uintptr(3)) // per monitor v2
		c, err := newCanvas(assets.BrandPNG)
		if err != nil {
			failure <- err
			return
		}
		n.canvas = c
		activeNotices = n
		class := wndClass{proc: noticeProc, cursor: cursor(32649), name: wide(noticeClass)} // the hand
		class.size = uint32(unsafe.Sizeof(class))
		_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
		const topmost, toolWindow, noActivate, popup = 0x8, 0x80, 0x08000000, 0x80000000
		hwnd, _, err := createWindow.Call(topmost|toolWindow|noActivate, uintptr(unsafe.Pointer(wide(noticeClass))), uintptr(unsafe.Pointer(wide("OzeVPN"))), popup, 0, 0, 0, 0, 0, 0, 0, 0)
		if hwnd == 0 {
			c.free()
			activeNotices = nil
			failure <- fmt.Errorf("window: %w", err)
			return
		}
		round := int32(2) // Windows 11 only; older versions ignore it
		_, _, _ = setAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&round)), 4)
		ready <- hwnd

		var m message
		getMessage, dispatch := user32.NewProc("GetMessageW"), user32.NewProc("DispatchMessageW")
		for {
			if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
				break
			}
			_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
		activeNotices = nil
		_, _, _ = user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(noticeClass))), 0)
		n.picture.free()
		n.picture = nil
		n.canvas.free()
	}()
	select {
	case n.hwnd = <-ready:
		return nil
	case err := <-failure:
		return err
	}
}

func (n *Notices) proc(hwnd, msg, wParam, lParam uintptr) uintptr {
	const wmMouseActivate, noActivate = 0x21, 3
	switch msg {
	case wmNotice:
		n.present(hwnd)
		return 0
	case wmPaint:
		var paint [72]byte // PAINTSTRUCT
		dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		if n.picture != nil {
			_, _, _ = bitBlt.Call(dc, 0, 0, uintptr(n.picture.w), uintptr(n.picture.h), n.picture.dc, 0, 0, copyPixels)
		}
		_, _, _ = endPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseActivate:
		return noActivate
	case wmTimer:
		// The pointer on the card means it is being read: ask again later.
		if !n.opts.hovered(hwnd) {
			n.hide(hwnd)
		}
		return 0
	case wmLButtonUp:
		x, y := float32(int16(lParam&0xffff))/n.canvas.scale, float32(int16(lParam>>16&0xffff))/n.canvas.scale
		n.hide(hwnd)
		closing := x >= n.w-40 && y < 36
		if !closing && n.opts.OnClick != nil {
			go n.opts.OnClick()
		}
		return 0
	case wmClose:
		_, _, _ = user32.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func (n *Notices) hide(hwnd uintptr) {
	_, _, _ = killTimer.Call(hwnd, 1)
	_, _, _ = user32.NewProc("ShowWindow").Call(hwnd, 0)
}

func (n *Notices) colors() palette {
	light, _ := winapi.DWORD(winapi.CurrentUser, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme")
	switch {
	case n.opts.theme == "light":
		return lightPalette
	case n.opts.theme == "dark":
		return darkPalette
	case highContrast():
		return contrastPalette()
	case light == 0:
		return darkPalette
	}
	return lightPalette
}

// present draws the pending notice and shows the card without taking the focus.
func (n *Notices) present(hwnd uintptr) {
	n.mu.Lock()
	n.shown.title, n.shown.text = n.title, n.text
	n.mu.Unlock()
	n.pal = n.colors()

	dpi, _, _ := user32.NewProc("GetDpiForSystem").Call()
	if dpi == 0 {
		dpi = defaultDPI
	}
	if scale := float32(dpi) / defaultDPI; scale != n.canvas.scale {
		n.canvas.scale = scale
		n.canvas.dropLogos()
	}
	_, body := n.canvas.measure(n.shown.text, noticeWidth-80, noticeBody)
	n.w, n.h = noticeWidth, max(68, 14+20+4+min(body, 96)+14)

	w, h := int(n.w*n.canvas.scale+0.5), int(n.h*n.canvas.scale+0.5)
	if n.picture == nil || n.picture.w != w || n.picture.h != h {
		picture, err := newSurface(w, h)
		if err != nil {
			slog.Warn("notice_layout_failed", "error", err.Error())
			return
		}
		n.picture.free()
		n.picture = picture
	}
	all := rect{0, 0, n.w, n.h}
	if err := n.canvas.draw(n.picture, all, n.scene); err != nil {
		if err = n.canvas.draw(n.picture, all, n.scene); err != nil {
			slog.Warn("notice_draw_failed", "error", err.Error())
			return
		}
	}

	var work [4]int32
	_, _, _ = systemInfo.Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0) // SPI_GETWORKAREA
	margin := int(noticeMargin * n.canvas.scale)
	topmost := ^uintptr(0)
	const noActivate, showWindow = 0x10, 0x40
	_, _, _ = setWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(n.shown.title+". "+n.shown.text))))
	_, _, _ = setWindowPos.Call(hwnd, topmost, uintptr(int(work[2])-w-margin), uintptr(int(work[3])-h-margin), uintptr(w), uintptr(h), noActivate|showWindow)
	_, _, _ = redrawWindow.Call(hwnd, 0, 0, 0x1|0x100) // invalidate, update now
	// EVENT_SYSTEM_ALERT: screen readers announce the window's text.
	_, _, _ = user32.NewProc("NotifyWinEvent").Call(0x2, hwnd, ^uintptr(9), 0)
	_, _, _ = setTimer.Call(hwnd, 1, uintptr(n.opts.lasts.Milliseconds()), 0)
}

func (n *Notices) scene() {
	all := rect{0, 0, n.w, n.h}
	n.canvas.clear(n.pal.surface)
	n.canvas.border(all, 8, 1, n.pal.control)
	n.canvas.picture(rect{14, 14, 40, 40}, 40, 1)
	n.canvas.text(n.shown.title, rect{66, 12, n.w - 66 - 40, 20}, noticeTitle, n.pal.text)
	n.canvas.text(n.shown.text, rect{66, 36, n.w - 80, n.h - 36 - 10}, noticeBody, n.pal.dim)
	n.canvas.text("\uE8BB", rect{n.w - 34, 10, 24, 24}, noticeClose, n.pal.dim)
}
