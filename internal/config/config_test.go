package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "capview", "config.json")

	// Missing file returns defaults with no error.
	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if cfg.Width != 1920 || cfg.Height != 1080 || cfg.Device != "auto" || cfg.VcamEnabled {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}

	cfg.Device = "Live Gamer Ultra-Video"
	cfg.Width = 1280
	cfg.Height = 720
	cfg.Volume = 0.65
	cfg.Muted = true
	cfg.VSync = true
	cfg.VcamEnabled = true
	cfg.WinW = 1440
	cfg.WinH = 810
	if err := Save(p, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"vcam_enabled": true`) {
		t.Fatalf("expected snake_case vcam_enabled in JSON, got:\n%s", string(raw))
	}

	got, err := Load(p)
	if err != nil {
		t.Fatalf("Load saved: %v", err)
	}
	if !reflect.DeepEqual(got, cfg) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, cfg)
	}
}

func TestAudioMirrorIDField(t *testing.T) {
	if Default().AudioMirrorID != "" {
		t.Fatal("mirror must default to off")
	}
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"audio_mirror_id":"{0.0.0.00000000}.{abc}"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil || cfg.AudioMirrorID != "{0.0.0.00000000}.{abc}" {
		t.Fatalf("Load audio_mirror_id = %q, %v", cfg.AudioMirrorID, err)
	}
	if err := Save(p, cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	if !strings.Contains(string(data), `"audio_mirror_id": "{0.0.0.00000000}.{abc}"`) {
		t.Fatalf("saved JSON missing snake_case field: %s", data)
	}
}

func TestSpoutEnabledKey(t *testing.T) {
	if Default().SpoutEnabled {
		t.Fatal("Spout output must default to off")
	}
	p := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.SpoutEnabled = true
	if err := Save(p, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"spout_enabled": true`) {
		t.Fatalf("missing snake_case key: %s", data)
	}
	if err := os.WriteFile(p, []byte(`{"spout_enabled": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil || !got.SpoutEnabled {
		t.Fatalf("Load spout_enabled = %v, %v", got.SpoutEnabled, err)
	}
}

func TestAVSyncConfigFields(t *testing.T) {
	def := Default()
	if !def.AVSyncEnabled || def.AVSyncOffsetMS != 0 {
		t.Fatalf("unexpected AVSync defaults: enabled=%v offset=%d", def.AVSyncEnabled, def.AVSyncOffsetMS)
	}

	p := filepath.Join(t.TempDir(), "config.json")
	// Legacy config missing av_sync_enabled must default to true.
	if err := os.WriteFile(p, []byte(`{"width":1920,"height":1080}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil || !got.AVSyncEnabled || got.AVSyncOffsetMS != 0 {
		t.Fatalf("legacy config load: enabled=%v offset=%d err=%v", got.AVSyncEnabled, got.AVSyncOffsetMS, err)
	}

	// Explicit false + offset round-trip and snake_case JSON keys.
	got.AVSyncEnabled = false
	got.AVSyncOffsetMS = -30
	if err := Save(p, got); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"av_sync_enabled": false`) || !strings.Contains(string(raw), `"av_sync_offset_ms": -30`) {
		t.Fatalf("missing snake_case av_sync keys in JSON:\n%s", raw)
	}
	got2, err := Load(p)
	if err != nil || got2.AVSyncEnabled || got2.AVSyncOffsetMS != -30 {
		t.Fatalf("round-trip mismatch: enabled=%v offset=%d err=%v", got2.AVSyncEnabled, got2.AVSyncOffsetMS, err)
	}

	// Out-of-range offsets clamp to [-200, +200].
	if err := os.WriteFile(p, []byte(`{"av_sync_offset_ms": 500}`), 0o644); err != nil {
		t.Fatal(err)
	}
	clampedHi, _ := Load(p)
	if clampedHi.AVSyncOffsetMS != 200 {
		t.Fatalf("high clamp = %d, want 200", clampedHi.AVSyncOffsetMS)
	}
	if err := os.WriteFile(p, []byte(`{"av_sync_offset_ms": -999}`), 0o644); err != nil {
		t.Fatal(err)
	}
	clampedLo, _ := Load(p)
	if clampedLo.AVSyncOffsetMS != -200 {
		t.Fatalf("low clamp = %d, want -200", clampedLo.AVSyncOffsetMS)
	}
}

func TestAudioMirrorDownstreamMSRoundTrip(t *testing.T) {
	if Default().AudioMirrorDownstreamMS != nil {
		t.Fatal("AudioMirrorDownstreamMS must default to nil")
	}

	p := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.AudioMirrorDownstreamMS = map[string]float64{
		"{0.0.0.00000000}.{cable}": 61.5,
		"{0.0.0.00000000}.{other}": 12.0,
	}
	if err := Save(p, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"audio_mirror_downstream_ms"`) {
		t.Fatalf("missing snake_case audio_mirror_downstream_ms in JSON:\n%s", raw)
	}

	got, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got.AudioMirrorDownstreamMS, cfg.AudioMirrorDownstreamMS) {
		t.Fatalf("round-trip map mismatch: got %+v, want %+v", got.AudioMirrorDownstreamMS, cfg.AudioMirrorDownstreamMS)
	}

	// Out-of-range values clamp to [0, 250].
	if err := os.WriteFile(p, []byte(`{"audio_mirror_downstream_ms":{"a":-10,"b":999,"c":42.5}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	clamped, err := Load(p)
	if err != nil {
		t.Fatalf("Load clamped: %v", err)
	}
	if clamped.AudioMirrorDownstreamMS["a"] != 0 || clamped.AudioMirrorDownstreamMS["b"] != 250 || clamped.AudioMirrorDownstreamMS["c"] != 42.5 {
		t.Fatalf("unexpected clamped values: %+v", clamped.AudioMirrorDownstreamMS)
	}
}

func TestWindowModeConfig(t *testing.T) {
	def := Default()
	if def.WindowMode != WindowModeWindowed || def.Fullscreen {
		t.Fatalf("unexpected default window mode: mode=%q fullscreen=%v", def.WindowMode, def.Fullscreen)
	}

	p := filepath.Join(t.TempDir(), "config.json")

	// Legacy config with fullscreen=true and no window_mode must load as fullscreen.
	if err := os.WriteFile(p, []byte(`{"fullscreen": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyFS, err := Load(p)
	if err != nil {
		t.Fatalf("Load legacy fullscreen=true: %v", err)
	}
	if legacyFS.WindowMode != WindowModeFullscreen || !legacyFS.Fullscreen {
		t.Fatalf("legacy fullscreen=true got mode=%q fullscreen=%v", legacyFS.WindowMode, legacyFS.Fullscreen)
	}

	// Legacy config with fullscreen=false must load as windowed.
	if err := os.WriteFile(p, []byte(`{"fullscreen": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyWin, err := Load(p)
	if err != nil {
		t.Fatalf("Load legacy fullscreen=false: %v", err)
	}
	if legacyWin.WindowMode != WindowModeWindowed || legacyWin.Fullscreen {
		t.Fatalf("legacy fullscreen=false got mode=%q fullscreen=%v", legacyWin.WindowMode, legacyWin.Fullscreen)
	}

	// All 4 modes round-trip via Save + Load with snake_case window_mode.
	for _, tc := range []struct {
		mode           string
		wantFullscreen bool
	}{
		{mode: WindowModeWindowed, wantFullscreen: false},
		{mode: WindowModeBorderless, wantFullscreen: false},
		{mode: WindowModeBorderlessFullscreen, wantFullscreen: false},
		{mode: WindowModeFullscreen, wantFullscreen: true},
	} {
		cfg := Default()
		cfg.WindowMode = tc.mode
		cfg.Fullscreen = tc.wantFullscreen
		if err := Save(p, cfg); err != nil {
			t.Fatalf("Save(%q): %v", tc.mode, err)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", tc.mode, err)
		}
		if !strings.Contains(string(raw), `"window_mode": "`+tc.mode+`"`) {
			t.Fatalf("missing snake_case window_mode=%q in JSON:\n%s", tc.mode, raw)
		}
		got, err := Load(p)
		if err != nil {
			t.Fatalf("Load(%q): %v", tc.mode, err)
		}
		if got.WindowMode != tc.mode || got.Fullscreen != tc.wantFullscreen {
			t.Fatalf("round-trip %q got mode=%q fullscreen=%v", tc.mode, got.WindowMode, got.Fullscreen)
		}
	}

	// Hyphenated alias normalizes to borderless_fullscreen.
	if err := os.WriteFile(p, []byte(`{"window_mode":"borderless-fullscreen","fullscreen":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	alias, err := Load(p)
	if err != nil {
		t.Fatalf("Load alias: %v", err)
	}
	if alias.WindowMode != WindowModeBorderlessFullscreen || alias.Fullscreen {
		t.Fatalf("alias got mode=%q fullscreen=%v", alias.WindowMode, alias.Fullscreen)
	}

	// Invalid window_mode falls back to legacy fullscreen bool.
	if err := os.WriteFile(p, []byte(`{"window_mode":"invalid","fullscreen":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	inv, err := Load(p)
	if err != nil {
		t.Fatalf("Load invalid: %v", err)
	}
	if inv.WindowMode != WindowModeFullscreen || !inv.Fullscreen {
		t.Fatalf("invalid fallback got mode=%q fullscreen=%v", inv.WindowMode, inv.Fullscreen)
	}
}
