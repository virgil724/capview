package render

import "testing"

func TestWindowModeStringsAndParse(t *testing.T) {
	cases := []struct {
		mode WindowMode
		str  string
		fs   bool
		bl   bool
	}{
		{WindowModeWindowed, "windowed", false, false},
		{WindowModeBorderless, "borderless", false, true},
		{WindowModeBorderlessFullscreen, "borderless_fullscreen", true, false},
		{WindowModeFullscreen, "fullscreen", true, false},
	}
	for _, tc := range cases {
		if got := tc.mode.String(); got != tc.str {
			t.Errorf("%v.String() = %q, want %q", tc.mode, got, tc.str)
		}
		if got := tc.mode.IsFullscreen(); got != tc.fs {
			t.Errorf("%v.IsFullscreen() = %v, want %v", tc.mode, got, tc.fs)
		}
		if got := tc.mode.IsBorderlessWindow(); got != tc.bl {
			t.Errorf("%v.IsBorderlessWindow() = %v, want %v", tc.mode, got, tc.bl)
		}
		if got := ParseWindowMode(tc.str, false); got != tc.mode {
			t.Errorf("ParseWindowMode(%q, false) = %v, want %v", tc.str, got, tc.mode)
		}
	}

	if got := ParseWindowMode("borderless-fullscreen", true); got != WindowModeBorderlessFullscreen {
		t.Errorf("hyphenated alias got %v, want WindowModeBorderlessFullscreen", got)
	}
	if got := ParseWindowMode("", true); got != WindowModeFullscreen {
		t.Errorf("empty with legacyFullscreen=true got %v, want WindowModeFullscreen", got)
	}
	if got := ParseWindowMode("unknown", false); got != WindowModeWindowed {
		t.Errorf("unknown with legacyFullscreen=false got %v, want WindowModeWindowed", got)
	}
}

func TestConfigInitialWindowMode(t *testing.T) {
	if got := (Config{}).initialWindowMode(); got != WindowModeWindowed {
		t.Errorf("empty Config got %v, want WindowModeWindowed", got)
	}
	if got := (Config{Fullscreen: true}).initialWindowMode(); got != WindowModeFullscreen {
		t.Errorf("legacy Fullscreen=true got %v, want WindowModeFullscreen", got)
	}
	if got := (Config{WindowMode: WindowModeBorderless, Fullscreen: true}).initialWindowMode(); got != WindowModeBorderless {
		t.Errorf("explicit WindowModeBorderless got %v, want WindowModeBorderless", got)
	}
	if got := (Config{WindowMode: WindowModeBorderlessFullscreen}).initialWindowMode(); got != WindowModeBorderlessFullscreen {
		t.Errorf("explicit WindowModeBorderlessFullscreen got %v", got)
	}
}

func TestWindowModeStateTransitions(t *testing.T) {
	// 1. Windowed <-> Fullscreen <-> Borderless Fullscreen <-> Windowed
	s := newWindowModeState(WindowModeWindowed)
	if got := s.ToggleFullscreen(); got != WindowModeFullscreen {
		t.Fatalf("Windowed -> F11 = %v, want Fullscreen", got)
	}
	if got := s.ToggleBorderlessFullscreen(); got != WindowModeBorderlessFullscreen {
		t.Fatalf("Fullscreen -> Shift+F11 = %v, want BorderlessFullscreen", got)
	}
	if got := s.ToggleBorderlessFullscreen(); got != WindowModeWindowed {
		t.Fatalf("BorderlessFullscreen -> Shift+F11 = %v, want Windowed", got)
	}

	// 2. Borderless Window -> Fullscreen -> restores Borderless Window
	if got := s.ToggleBorderlessWindow(); got != WindowModeBorderless {
		t.Fatalf("Windowed -> B = %v, want Borderless", got)
	}
	if got := s.ToggleFullscreen(); got != WindowModeFullscreen {
		t.Fatalf("Borderless -> F11 = %v, want Fullscreen", got)
	}
	if got := s.ToggleFullscreen(); got != WindowModeBorderless {
		t.Fatalf("Fullscreen -> F11 (from Borderless) = %v, want Borderless", got)
	}

	// 3. Borderless Window -> Borderless Fullscreen -> Fullscreen -> restores Borderless Window
	if got := s.ToggleBorderlessFullscreen(); got != WindowModeBorderlessFullscreen {
		t.Fatalf("Borderless -> Shift+F11 = %v, want BorderlessFullscreen", got)
	}
	if got := s.ToggleFullscreen(); got != WindowModeFullscreen {
		t.Fatalf("BorderlessFullscreen -> F11 = %v, want Fullscreen", got)
	}
	if got := s.ToggleFullscreen(); got != WindowModeBorderless {
		t.Fatalf("Fullscreen -> F11 (from Borderless via BorderlessFullscreen) = %v, want Borderless", got)
	}

	// 4. Fullscreen -> B enters Borderless Window directly; B again returns to Windowed.
	s = newWindowModeState(WindowModeFullscreen)
	if got := s.ToggleBorderlessWindow(); got != WindowModeBorderless {
		t.Fatalf("Fullscreen -> B = %v, want Borderless", got)
	}
	if got := s.ToggleBorderlessWindow(); got != WindowModeWindowed {
		t.Fatalf("Borderless -> B = %v, want Windowed", got)
	}
}
