//go:build windows

package win

import "testing"

func TestBorderlessGripPx(t *testing.T) {
	cases := []struct {
		dpi  uint32
		want int32
	}{
		{0, 8},
		{72, 8},
		{96, 8},
		{120, 10},
		{144, 12},
		{192, 16},
	}
	for _, tc := range cases {
		if got := BorderlessGripPx(tc.dpi); got != tc.want {
			t.Errorf("BorderlessGripPx(%d) = %d, want %d", tc.dpi, got, tc.want)
		}
	}
}

func TestHitTestBorderless(t *testing.T) {
	r := RECT{Left: 100, Top: 200, Right: 500, Bottom: 500}
	const grip = 8

	cases := []struct {
		name string
		pt   POINT
		want BorderHit
	}{
		{"outside left", POINT{99, 300}, HitNone},
		{"outside right exact", POINT{500, 300}, HitNone},
		{"outside top", POINT{200, 199}, HitNone},
		{"outside bottom exact", POINT{200, 500}, HitNone},
		{"top-left corner", POINT{100, 200}, HitTopLeft},
		{"top-left inner corner", POINT{107, 207}, HitTopLeft},
		{"top-right corner", POINT{499, 200}, HitTopRight},
		{"bottom-left corner", POINT{100, 499}, HitBottomLeft},
		{"bottom-right corner", POINT{499, 499}, HitBottomRight},
		{"left edge", POINT{103, 350}, HitLeft},
		{"right edge", POINT{492, 350}, HitRight},
		{"top edge", POINT{300, 205}, HitTop},
		{"bottom edge", POINT{300, 495}, HitBottom},
		{"interior move", POINT{300, 350}, HitMove},
		{"just inside interior", POINT{108, 208}, HitMove},
	}
	for _, tc := range cases {
		if got := HitTestBorderless(tc.pt, r, grip); got != tc.want {
			t.Errorf("%s: HitTestBorderless(%+v) = %v, want %v", tc.name, tc.pt, got, tc.want)
		}
	}

	// Empty or inverted rects return HitNone.
	if got := HitTestBorderless(POINT{10, 10}, RECT{10, 10, 10, 50}, 8); got != HitNone {
		t.Errorf("empty rect got %v, want HitNone", got)
	}
	if got := HitTestBorderless(POINT{10, 10}, RECT{50, 10, 10, 50}, 8); got != HitNone {
		t.Errorf("inverted rect got %v, want HitNone", got)
	}

	// Tiny window clamps grip to w/4, h/4 so interior remains HitMove.
	tiny := RECT{Left: 0, Top: 0, Right: 20, Bottom: 20} // max grip = 5
	if got := HitTestBorderless(POINT{10, 10}, tiny, 16); got != HitMove {
		t.Errorf("tiny center got %v, want HitMove", got)
	}
	if got := HitTestBorderless(POINT{4, 10}, tiny, 16); got != HitLeft {
		t.Errorf("tiny left edge got %v, want HitLeft", got)
	}
	if got := HitTestBorderless(POINT{5, 10}, tiny, 16); got != HitMove {
		t.Errorf("tiny past clamped grip got %v, want HitMove", got)
	}
}

func TestApplyBorderlessDrag(t *testing.T) {
	start := RECT{Left: 100, Top: 100, Right: 740, Bottom: 460} // 640x360

	cases := []struct {
		name   string
		hit    BorderHit
		dx, dy int32
		want   RECT
	}{
		{"move", HitMove, 25, -30, RECT{125, 70, 765, 430}},
		{"left grow", HitLeft, -40, 10, RECT{60, 100, 740, 460}},
		{"left clamp minW", HitLeft, 500, 0, RECT{420, 100, 740, 460}},
		{"right shrink", HitRight, -100, 10, RECT{100, 100, 640, 460}},
		{"right clamp minW", HitRight, -500, 0, RECT{100, 100, 420, 460}},
		{"top grow", HitTop, 10, -50, RECT{100, 50, 740, 460}},
		{"top clamp minH", HitTop, 0, 300, RECT{100, 280, 740, 460}},
		{"bottom shrink", HitBottom, 0, -80, RECT{100, 100, 740, 380}},
		{"bottom clamp minH", HitBottom, 0, -300, RECT{100, 100, 740, 280}},
		{"top-left", HitTopLeft, 400, 250, RECT{420, 280, 740, 460}},
		{"top-right", HitTopRight, -400, 250, RECT{100, 280, 420, 460}},
		{"bottom-left", HitBottomLeft, 400, -250, RECT{420, 100, 740, 280}},
		{"bottom-right", HitBottomRight, -400, -250, RECT{100, 100, 420, 280}},
	}
	for _, tc := range cases {
		got := ApplyBorderlessDrag(start, tc.hit, tc.dx, tc.dy, DefaultMinWindowW, DefaultMinWindowH)
		if got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestCursorIDForHit(t *testing.T) {
	cases := []struct {
		hit  BorderHit
		want uintptr
	}{
		{HitNone, IDC_ARROW},
		{HitMove, IDC_ARROW},
		{HitLeft, IDC_SIZEWE},
		{HitRight, IDC_SIZEWE},
		{HitTop, IDC_SIZENS},
		{HitBottom, IDC_SIZENS},
		{HitTopLeft, IDC_SIZENWSE},
		{HitBottomRight, IDC_SIZENWSE},
		{HitTopRight, IDC_SIZENESW},
		{HitBottomLeft, IDC_SIZENESW},
	}
	for _, tc := range cases {
		if got := CursorIDForHit(tc.hit); got != tc.want {
			t.Errorf("CursorIDForHit(%v) = %d, want %d", tc.hit, got, tc.want)
		}
	}
}
