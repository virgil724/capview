//go:build windows

package win

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW              = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW               = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow                 = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW                = modUser32.NewProc("DefWindowProcW")
	procPeekMessageW                  = modUser32.NewProc("PeekMessageW")
	procTranslateMessage              = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW              = modUser32.NewProc("DispatchMessageW")
	procSetProcessDpiAwarenessContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetForegroundWindow           = modUser32.NewProc("SetForegroundWindow")
	procSetWindowTextW                = modUser32.NewProc("SetWindowTextW")
	procGetClientRect                 = modUser32.NewProc("GetClientRect")
	procGetWindowRect                 = modUser32.NewProc("GetWindowRect")
	procGetWindowLongPtrW             = modUser32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW             = modUser32.NewProc("SetWindowLongPtrW")
	procSetWindowPos                  = modUser32.NewProc("SetWindowPos")
	procMonitorFromWindow             = modUser32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW               = modUser32.NewProc("GetMonitorInfoW")
	procLoadCursorW                   = modUser32.NewProc("LoadCursorW")
	procSetCursor                     = modUser32.NewProc("SetCursor")
	procShowCursor                    = modUser32.NewProc("ShowCursor")
	procSetCapture                    = modUser32.NewProc("SetCapture")
	procReleaseCapture                = modUser32.NewProc("ReleaseCapture")
	procGetKeyState                   = modUser32.NewProc("GetKeyState")
	procGetDpiForWindow               = modUser32.NewProc("GetDpiForWindow")
	procCreatePopupMenu               = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenu                = modUser32.NewProc("TrackPopupMenu")
	procDestroyMenu                   = modUser32.NewProc("DestroyMenu")
	procGetCursorPos                  = modUser32.NewProc("GetCursorPos")
	procMessageBoxW                   = modUser32.NewProc("MessageBoxW")
	procGetModuleHandleW              = modKernel32.NewProc("GetModuleHandleW")
	procQueryPerformanceCounter       = modKernel32.NewProc("QueryPerformanceCounter")
	procQueryPerformanceFrequency     = modKernel32.NewProc("QueryPerformanceFrequency")
	procSetThreadExecutionState       = modKernel32.NewProc("SetThreadExecutionState")
)

// Window messages, keys and styles.
const (
	WM_DESTROY        = 0x0002
	WM_SIZE           = 0x0005
	WM_CLOSE          = 0x0010
	WM_SETCURSOR      = 0x0020
	WM_KEYDOWN        = 0x0100
	WM_SYSKEYDOWN     = 0x0104
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_LBUTTONUP      = 0x0202
	WM_RBUTTONUP      = 0x0205
	WM_MOUSEWHEEL     = 0x020A
	WM_CAPTURECHANGED = 0x0215

	VK_RETURN = 0x0D
	VK_SHIFT  = 0x10
	VK_ESCAPE = 0x1B
	VK_UP     = 0x26
	VK_DOWN   = 0x28
	VK_F11    = 0x7A
	VK_B      = 0x42
	VK_F      = 0x46
	VK_M      = 0x4D
	VK_Q      = 0x51
	VK_V      = 0x56

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_POPUP            = 0x80000000
	WS_VISIBLE          = 0x10000000

	GWL_STYLE = ^uintptr(15) // -16

	SWP_NOSIZE        = 0x0001
	SWP_NOZORDER      = 0x0004
	SWP_NOACTIVATE    = 0x0010
	SWP_NOOWNERZORDER = 0x0200
	SWP_FRAMECHANGED  = 0x0020
	HWND_TOP          = 0
	HWND_TOPMOST      = ^uintptr(0) // -1
	HWND_NOTOPMOST    = ^uintptr(1) // -2
	WS_EX_TOPMOST     = 0x00000008

	HTCLIENT = 1

	MONITOR_DEFAULTTONEAREST = 2
	IDC_ARROW                = 32512
	IDC_SIZENWSE             = 32642
	IDC_SIZENESW             = 32643
	IDC_SIZEWE               = 32644
	IDC_SIZENS               = 32645
	PM_REMOVE                = 0x0001
)

// POINT is a Win32 screen/client coordinate.
type POINT struct{ X, Y int32 }

// WindowMode describes the Win32 presentation style and Z-order of the viewer.
type WindowMode int

const (
	WindowModeWindowed WindowMode = iota
	WindowModeBorderless
	WindowModeBorderlessFullscreen
	WindowModeFullscreen
)

// KeepAwake prevents display sleep / screen saver while viewing.
func KeepAwake() (restore func()) {
	const (
		esSystemRequired  = 0x00000001
		esDisplayRequired = 0x00000002
		esContinuous      = 0x80000000
	)
	procSetThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired)
	return func() { procSetThreadExecutionState.Call(esContinuous) }
}

func QPC() int64 {
	var t int64
	procQueryPerformanceCounter.Call(uintptr(unsafe.Pointer(&t)))
	return t
}

func QPCFrequency() int64 {
	var f int64
	procQueryPerformanceFrequency.Call(uintptr(unsafe.Pointer(&f)))
	return f
}

func SetDPIAware() {
	const perMonitorAwareV2 = ^uintptr(3)
	procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2)
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type monitorInfo struct {
	Size    uint32
	Monitor RECT
	Work    RECT
	Flags   uint32
}

type Msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

func NewWndProc(proc func(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr) uintptr {
	return syscall.NewCallback(proc)
}

// ModuleHandle returns the current executable's HINSTANCE.
func ModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

// CreateHiddenWindow creates an invisible message-only/offscreen window suitable
// for probing swapchain/surface capabilities without showing UI.
func CreateHiddenWindow(class string) (uintptr, error) {
	inst := ModuleHandle()
	cls, _ := windows.UTF16PtrFromString(class)
	wc := wndClassEx{
		WndProc:   NewWndProc(func(h uintptr, msg uint32, wp, lp uintptr) uintptr { return DefWindowProc(h, msg, wp, lp) }),
		Instance:  inst,
		ClassName: cls,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	h, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(cls)),
		uintptr(WS_OVERLAPPEDWINDOW), 0, 0, 64, 64, 0, 0, inst, 0)
	if h == 0 {
		return 0, err
	}
	return h, nil
}

// IsShiftDown reports whether either Shift key is currently pressed.
func IsShiftDown() bool {
	r, _, _ := procGetKeyState.Call(VK_SHIFT)
	return (uint16(r) & 0x8000) != 0
}

// GetCursorPos returns the current cursor position in screen coordinates.
func GetCursorPos() (POINT, bool) {
	var pt POINT
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt, r != 0
}

// GetWindowDPI returns the DPI for hwnd, falling back to 96 on older Windows builds.
func GetWindowDPI(hwnd uintptr) uint32 {
	if procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi > 0 {
			return uint32(dpi)
		}
	}
	return 96
}

// CreateViewerWindow creates the viewer window positioned at r using mode.
func CreateViewerWindow(class, title string, r RECT, mode WindowMode, wndProc uintptr) (uintptr, error) {
	inst, _, _ := procGetModuleHandleW.Call(0)
	cls, _ := windows.UTF16PtrFromString(class)
	ttl, _ := windows.UTF16PtrFromString(title)
	cursor, _, _ := procLoadCursorW.Call(0, IDC_ARROW)
	wc := wndClassEx{
		WndProc:   wndProc,
		Instance:  inst,
		Cursor:    cursor,
		ClassName: cls,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uintptr(WS_OVERLAPPEDWINDOW | WS_VISIBLE)
	exStyle := uintptr(0)
	switch mode {
	case WindowModeBorderless, WindowModeBorderlessFullscreen:
		style = uintptr(WS_POPUP | WS_VISIBLE)
	case WindowModeFullscreen:
		style = uintptr(WS_POPUP | WS_VISIBLE)
		exStyle = uintptr(WS_EX_TOPMOST)
	}
	h, _, err := procCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ttl)),
		style, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		0, 0, inst, 0)
	if h == 0 {
		return 0, err
	}
	procSetForegroundWindow.Call(h)
	return h, nil
}

// SetWindowTitle updates the window title text.
func SetWindowTitle(hwnd uintptr, title string) {
	p, _ := windows.UTF16PtrFromString(title)
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(p)))
}

// GetClientSize returns the window client area width and height in pixels.
func GetClientSize(hwnd uintptr) (int, int) {
	var r RECT
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

// GetWindowRect returns the window's screen rectangle.
func GetWindowRect(hwnd uintptr) RECT {
	var r RECT
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

// SetWindowMode applies style, Z-order, and bounds for mode (using the current
// monitor rect for fullscreen modes and savedRect for windowed modes).
func SetWindowMode(hwnd uintptr, mode WindowMode, savedRect RECT) {
	switch mode {
	case WindowModeFullscreen, WindowModeBorderlessFullscreen:
		mon, _, _ := procMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
		var mi monitorInfo
		mi.Size = uint32(unsafe.Sizeof(mi))
		procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
		zOrder := HWND_NOTOPMOST
		if mode == WindowModeFullscreen {
			zOrder = HWND_TOPMOST
		}
		procSetWindowLongPtrW.Call(hwnd, GWL_STYLE, uintptr(WS_POPUP|WS_VISIBLE))
		procSetWindowPos.Call(hwnd, zOrder,
			uintptr(mi.Monitor.Left), uintptr(mi.Monitor.Top),
			uintptr(mi.Monitor.Right-mi.Monitor.Left), uintptr(mi.Monitor.Bottom-mi.Monitor.Top),
			SWP_NOOWNERZORDER|SWP_FRAMECHANGED)
	case WindowModeBorderless:
		procSetWindowLongPtrW.Call(hwnd, GWL_STYLE, uintptr(WS_POPUP|WS_VISIBLE))
		procSetWindowPos.Call(hwnd, HWND_NOTOPMOST,
			uintptr(savedRect.Left), uintptr(savedRect.Top),
			uintptr(savedRect.Right-savedRect.Left), uintptr(savedRect.Bottom-savedRect.Top),
			SWP_NOOWNERZORDER|SWP_FRAMECHANGED)
	default:
		procSetWindowLongPtrW.Call(hwnd, GWL_STYLE, uintptr(WS_OVERLAPPEDWINDOW|WS_VISIBLE))
		procSetWindowPos.Call(hwnd, HWND_NOTOPMOST,
			uintptr(savedRect.Left), uintptr(savedRect.Top),
			uintptr(savedRect.Right-savedRect.Left), uintptr(savedRect.Bottom-savedRect.Top),
			SWP_NOOWNERZORDER|SWP_FRAMECHANGED)
	}
}

func DestroyWindow(h uintptr) { procDestroyWindow.Call(h) }

// ShowCursor toggles cursor visibility (Win32 internal counter).
func ShowCursor(show bool) {
	if show {
		procShowCursor.Call(1)
	} else {
		procShowCursor.Call(0)
	}
}

// MenuItem describes one entry in a native Win32 context menu.
type MenuItem struct {
	ID        uint32
	Label     string
	Checked   bool
	Disabled  bool
	Separator bool
	Submenu   []MenuItem
}

// ShowContextMenu displays a native Win32 popup menu at the current cursor
// position and returns the chosen item ID (0 if dismissed).
func ShowContextMenu(hwnd uintptr, items []MenuItem) uint32 {
	hmenu := buildMenu(items)
	if hmenu == 0 {
		return 0
	}
	defer procDestroyMenu.Call(hmenu)

	var pt struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)

	const (
		tpmReturnCmd   = 0x0100
		tpmRightButton = 0x0002
	)
	cmd, _, _ := procTrackPopupMenu.Call(
		hmenu,
		tpmReturnCmd|tpmRightButton,
		uintptr(pt.X), uintptr(pt.Y),
		0, hwnd, 0,
	)
	return uint32(cmd)
}

func buildMenu(items []MenuItem) uintptr {
	const (
		mfString    = 0x0000
		mfChecked   = 0x0008
		mfPopup     = 0x0010
		mfGrayed    = 0x0001
		mfSeparator = 0x0800
	)
	h, _, _ := procCreatePopupMenu.Call()
	if h == 0 {
		return 0
	}
	for _, it := range items {
		if it.Separator {
			procAppendMenuW.Call(h, mfSeparator, 0, 0)
			continue
		}
		lbl, _ := windows.UTF16PtrFromString(it.Label)
		if len(it.Submenu) > 0 {
			sub := buildMenu(it.Submenu)
			flags := uintptr(mfPopup | mfString)
			if it.Disabled {
				flags |= mfGrayed
			}
			procAppendMenuW.Call(h, flags, sub, uintptr(unsafe.Pointer(lbl)))
			continue
		}
		flags := uintptr(mfString)
		if it.Checked {
			flags |= mfChecked
		}
		if it.Disabled {
			flags |= mfGrayed
		}
		procAppendMenuW.Call(h, flags, uintptr(it.ID), uintptr(unsafe.Pointer(lbl)))
	}
	return h
}

// ShowErrorBox displays a native Windows error dialog (useful for windowsgui builds).
func ShowErrorBox(title, message string) {
	const mbIconError = 0x10
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(message)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconError)
}

// ShowInfoBox displays a native Windows informational dialog (useful for windowsgui builds).
func ShowInfoBox(title, message string) {
	const mbIconInformation = 0x40
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(message)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconInformation)
}

// ShowYesNoInfoBox displays a native Windows informational dialog with Yes/No
// buttons and returns true if the user clicked Yes.
func ShowYesNoInfoBox(title, message string) bool {
	const (
		mbYesNo           = 0x00000004
		mbIconInformation = 0x00000040
		idYes             = 6
	)
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(message)
	r, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbYesNo|mbIconInformation)
	return r == idYes
}

func DefWindowProc(h uintptr, msg uint32, wp, lp uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(h, uintptr(msg), wp, lp)
	return r
}

func PumpMessages() {
	var m Msg
	for {
		r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, PM_REMOVE)
		if r == 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
