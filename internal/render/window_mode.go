package render

import (
	"strings"

	"github.com/virgil724/capview/internal/config"
)

// IsFullscreen reports whether m covers the full monitor (topmost or non-topmost).
func (m WindowMode) IsFullscreen() bool {
	return m == WindowModeFullscreen || m == WindowModeBorderlessFullscreen
}

// IsBorderlessWindow reports whether m is the resizable borderless windowed mode.
func (m WindowMode) IsBorderlessWindow() bool {
	return m == WindowModeBorderless
}

// String returns the canonical config identifier for m.
func (m WindowMode) String() string {
	switch m {
	case WindowModeBorderless:
		return config.WindowModeBorderless
	case WindowModeBorderlessFullscreen:
		return config.WindowModeBorderlessFullscreen
	case WindowModeFullscreen:
		return config.WindowModeFullscreen
	default:
		return config.WindowModeWindowed
	}
}

// ParseWindowMode parses a persisted or CLI window mode string, falling back to
// legacyFullscreen when s is empty or unrecognized.
func ParseWindowMode(s string, legacyFullscreen bool) WindowMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case config.WindowModeWindowed:
		return WindowModeWindowed
	case config.WindowModeBorderless:
		return WindowModeBorderless
	case config.WindowModeBorderlessFullscreen, "borderless-fullscreen":
		return WindowModeBorderlessFullscreen
	case config.WindowModeFullscreen:
		return WindowModeFullscreen
	default:
		if legacyFullscreen {
			return WindowModeFullscreen
		}
		return WindowModeWindowed
	}
}

func (c Config) initialWindowMode() WindowMode {
	if c.WindowMode != WindowModeWindowed {
		return c.WindowMode
	}
	if c.Fullscreen {
		return WindowModeFullscreen
	}
	return WindowModeWindowed
}

// windowModeState manages transitions among the 4 window modes while remembering
// whether the user came from Windowed or Borderless Window before entering
// either fullscreen mode.
type windowModeState struct {
	current      WindowMode
	lastWindowed WindowMode
}

func newWindowModeState(initial WindowMode) windowModeState {
	last := WindowModeWindowed
	if initial == WindowModeBorderless {
		last = WindowModeBorderless
	}
	return windowModeState{
		current:      initial,
		lastWindowed: last,
	}
}

func (s *windowModeState) Mode() WindowMode { return s.current }

func (s *windowModeState) IsFullscreen() bool { return s.current.IsFullscreen() }

func (s *windowModeState) IsBorderlessWindow() bool { return s.current.IsBorderlessWindow() }

// ToggleFullscreen toggles topmost fullscreen (F11 / F / Alt+Enter).
// From any non-fullscreen mode or Borderless Fullscreen it enters Fullscreen;
// from Fullscreen it restores lastWindowed.
func (s *windowModeState) ToggleFullscreen() WindowMode {
	if s.current == WindowModeFullscreen {
		s.current = s.lastWindowed
		return s.current
	}
	if !s.current.IsFullscreen() {
		s.lastWindowed = s.current
	}
	s.current = WindowModeFullscreen
	return s.current
}

// ToggleBorderlessFullscreen toggles non-topmost borderless fullscreen (Shift+F11).
// From any non-fullscreen mode or Fullscreen it enters Borderless Fullscreen;
// from Borderless Fullscreen it restores lastWindowed.
func (s *windowModeState) ToggleBorderlessFullscreen() WindowMode {
	if s.current == WindowModeBorderlessFullscreen {
		s.current = s.lastWindowed
		return s.current
	}
	if !s.current.IsFullscreen() {
		s.lastWindowed = s.current
	}
	s.current = WindowModeBorderlessFullscreen
	return s.current
}

// ToggleBorderlessWindow toggles Borderless Window (B).
// From Borderless Window it switches to Windowed; from any other mode
// (including either fullscreen mode) it enters Borderless Window.
func (s *windowModeState) ToggleBorderlessWindow() WindowMode {
	if s.current == WindowModeBorderless {
		s.current = WindowModeWindowed
		s.lastWindowed = WindowModeWindowed
		return s.current
	}
	s.current = WindowModeBorderless
	s.lastWindowed = WindowModeBorderless
	return s.current
}
