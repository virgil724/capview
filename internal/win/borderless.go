//go:build windows

package win

// Default minimum dimensions for borderless window edge resizing.
const (
	DefaultMinWindowW int32 = 320
	DefaultMinWindowH int32 = 180
)

// BorderHit identifies which region of a borderless window the cursor is over.
type BorderHit uint8

const (
	HitNone BorderHit = iota
	HitMove
	HitLeft
	HitRight
	HitTop
	HitBottom
	HitTopLeft
	HitTopRight
	HitBottomLeft
	HitBottomRight
)

// BorderlessGripPx returns the DPI-scaled edge resize grip width in pixels
// (at least 8 px at 96 DPI).
func BorderlessGripPx(dpi uint32) int32 {
	if dpi < 96 {
		dpi = 96
	}
	px := int32((8*dpi + 48) / 96)
	if px < 8 {
		return 8
	}
	return px
}

// HitTestBorderless classifies screen point pt against window rect r using a
// grip thickness of grip pixels (clamped to 1/4 of width/height so the center
// always remains draggable).
func HitTestBorderless(pt POINT, r RECT, grip int32) BorderHit {
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	if w <= 0 || h <= 0 {
		return HitNone
	}
	if pt.X < r.Left || pt.X >= r.Right || pt.Y < r.Top || pt.Y >= r.Bottom {
		return HitNone
	}
	g := grip
	if g < 0 {
		g = 0
	}
	if maxG := w / 4; g > maxG {
		g = maxG
	}
	if maxG := h / 4; g > maxG {
		g = maxG
	}
	if g == 0 {
		return HitMove
	}

	left := pt.X < r.Left+g
	right := pt.X >= r.Right-g
	top := pt.Y < r.Top+g
	bottom := pt.Y >= r.Bottom-g

	switch {
	case top && left:
		return HitTopLeft
	case top && right:
		return HitTopRight
	case bottom && left:
		return HitBottomLeft
	case bottom && right:
		return HitBottomRight
	case left:
		return HitLeft
	case right:
		return HitRight
	case top:
		return HitTop
	case bottom:
		return HitBottom
	default:
		return HitMove
	}
}

// ApplyBorderlessDrag computes the new window rectangle from start after moving
// the cursor by (dx, dy), clamping resized edges against their opposite anchor
// edges so the window never shrinks below (minW, minH).
func ApplyBorderlessDrag(start RECT, hit BorderHit, dx, dy, minW, minH int32) RECT {
	if minW < 1 {
		minW = 1
	}
	if minH < 1 {
		minH = 1
	}
	out := start
	switch hit {
	case HitMove:
		out.Left += dx
		out.Right += dx
		out.Top += dy
		out.Bottom += dy
	case HitLeft:
		out.Left += dx
		if out.Right-out.Left < minW {
			out.Left = out.Right - minW
		}
	case HitRight:
		out.Right += dx
		if out.Right-out.Left < minW {
			out.Right = out.Left + minW
		}
	case HitTop:
		out.Top += dy
		if out.Bottom-out.Top < minH {
			out.Top = out.Bottom - minH
		}
	case HitBottom:
		out.Bottom += dy
		if out.Bottom-out.Top < minH {
			out.Bottom = out.Top + minH
		}
	case HitTopLeft:
		out.Left += dx
		if out.Right-out.Left < minW {
			out.Left = out.Right - minW
		}
		out.Top += dy
		if out.Bottom-out.Top < minH {
			out.Top = out.Bottom - minH
		}
	case HitTopRight:
		out.Right += dx
		if out.Right-out.Left < minW {
			out.Right = out.Left + minW
		}
		out.Top += dy
		if out.Bottom-out.Top < minH {
			out.Top = out.Bottom - minH
		}
	case HitBottomLeft:
		out.Left += dx
		if out.Right-out.Left < minW {
			out.Left = out.Right - minW
		}
		out.Bottom += dy
		if out.Bottom-out.Top < minH {
			out.Bottom = out.Top + minH
		}
	case HitBottomRight:
		out.Right += dx
		if out.Right-out.Left < minW {
			out.Right = out.Left + minW
		}
		out.Bottom += dy
		if out.Bottom-out.Top < minH {
			out.Bottom = out.Top + minH
		}
	}
	return out
}

// CursorIDForHit returns the Win32 standard cursor resource ID for hit.
func CursorIDForHit(hit BorderHit) uintptr {
	switch hit {
	case HitLeft, HitRight:
		return IDC_SIZEWE
	case HitTop, HitBottom:
		return IDC_SIZENS
	case HitTopLeft, HitBottomRight:
		return IDC_SIZENWSE
	case HitTopRight, HitBottomLeft:
		return IDC_SIZENESW
	default:
		return IDC_ARROW
	}
}

// BorderlessDrag implements live left-drag move and 8-direction edge/corner
// resizing for WS_POPUP borderless windows without blocking the render loop
// in a Win32 modal move/size loop.
type BorderlessDrag struct {
	minW, minH  int32
	active      bool
	hit         BorderHit
	startCursor POINT
	startRect   RECT
	lastRect    RECT
}

// NewBorderlessDrag creates a drag/resize controller enforcing at least minW x minH.
func NewBorderlessDrag(minW, minH int32) BorderlessDrag {
	if minW < 1 {
		minW = 1
	}
	if minH < 1 {
		minH = 1
	}
	return BorderlessDrag{minW: minW, minH: minH}
}

// Active reports whether a drag or resize operation is currently in progress.
func (d *BorderlessDrag) Active() bool { return d.active }

// Cancel ends any active drag/resize and releases Win32 mouse capture.
func (d *BorderlessDrag) Cancel() {
	if !d.active {
		return
	}
	d.active = false
	procReleaseCapture.Call()
}

// HandleMessage processes Win32 cursor/mouse capture messages for a borderless
// window. When enabled is false, any active drag is cancelled and messages pass
// through unhandled.
func (d *BorderlessDrag) HandleMessage(hwnd uintptr, enabled bool, msg uint32, wp, lp uintptr) (handled bool, ret uintptr) {
	if !enabled {
		d.Cancel()
		return false, 0
	}

	switch msg {
	case WM_SETCURSOR:
		if uint16(lp) != HTCLIENT {
			return false, 0
		}
		hit := d.hit
		if !d.active {
			pt, ok := GetCursorPos()
			if !ok {
				return false, 0
			}
			hit = HitTestBorderless(pt, GetWindowRect(hwnd), BorderlessGripPx(GetWindowDPI(hwnd)))
		}
		c, _, _ := procLoadCursorW.Call(0, CursorIDForHit(hit))
		if c != 0 {
			procSetCursor.Call(c)
		}
		return true, 1

	case WM_LBUTTONDOWN:
		pt, ok := GetCursorPos()
		if !ok {
			return false, 0
		}
		r := GetWindowRect(hwnd)
		hit := HitTestBorderless(pt, r, BorderlessGripPx(GetWindowDPI(hwnd)))
		if hit == HitNone {
			return false, 0
		}
		d.active = true
		d.hit = hit
		d.startCursor = pt
		d.startRect = r
		d.lastRect = r
		procSetCapture.Call(hwnd)
		return true, 0

	case WM_MOUSEMOVE:
		if !d.active {
			return false, 0
		}
		pt, ok := GetCursorPos()
		if !ok {
			return false, 0
		}
		next := ApplyBorderlessDrag(d.startRect, d.hit, pt.X-d.startCursor.X, pt.Y-d.startCursor.Y, d.minW, d.minH)
		if next != d.lastRect {
			d.lastRect = next
			flags := uintptr(SWP_NOZORDER | SWP_NOACTIVATE)
			if d.hit == HitMove {
				flags |= SWP_NOSIZE
			}
			procSetWindowPos.Call(hwnd, 0,
				uintptr(next.Left), uintptr(next.Top),
				uintptr(next.Right-next.Left), uintptr(next.Bottom-next.Top),
				flags)
		}
		return true, 0

	case WM_LBUTTONUP:
		if !d.active {
			return false, 0
		}
		d.Cancel()
		return true, 0

	case WM_CAPTURECHANGED:
		// Never call ReleaseCapture inside WM_CAPTURECHANGED.
		d.active = false
		return true, 0
	}

	return false, 0
}
