// Package config loads and saves capview user preferences as JSON.
package config

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Supported persisted window modes.
const (
	WindowModeWindowed             = "windowed"
	WindowModeBorderless           = "borderless"
	WindowModeBorderlessFullscreen = "borderless_fullscreen"
	WindowModeFullscreen           = "fullscreen"
)

// Config holds persisted viewer settings.
type Config struct {
	Device        string  `json:"device"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	FPS           float64 `json:"fps"`
	Format        string  `json:"format"`
	AudioIn       string  `json:"audio_in"`
	AudioOut      string  `json:"audio_out"`
	AudioMirrorID string  `json:"audio_mirror_id"` // playback endpoint ID for the mirror copy; "" = off
	AudioDisabled bool    `json:"audio_disabled"`
	Volume        float32 `json:"volume"`
	Muted         bool    `json:"muted"`
	VSync         bool    `json:"vsync"`
	Fullscreen    bool    `json:"fullscreen"`
	WindowMode    string  `json:"window_mode,omitempty"`
	Display       string  `json:"display"`
	VcamEnabled   bool    `json:"vcam_enabled"`
	WinX          int32   `json:"win_x,omitempty"`
	WinY          int32   `json:"win_y,omitempty"`
	WinW          int32   `json:"win_w,omitempty"`
	WinH          int32   `json:"win_h,omitempty"`
	// SpoutEnabled publishes the capture as a Spout2 sender (Windows).
	SpoutEnabled bool `json:"spout_enabled"`
	// AVSyncEnabled automatically synchronizes audience outputs (audio mirror,
	// virtual camera, Spout2) without adding any latency to local playback.
	AVSyncEnabled bool `json:"av_sync_enabled"`
	// AVSyncOffsetMS is a manual fine-tune offset in milliseconds for audience
	// outputs (+ delays audio further, - delays video further; clamped [-200..200]).
	AVSyncOffsetMS int `json:"av_sync_offset_ms"`
	// AudioMirrorDownstreamMS stores calibrated downstream audio latency (ms)
	// keyed by mirror WASAPI endpoint ID (e.g. VB-Cable CABLE Input ID).
	AudioMirrorDownstreamMS map[string]float64 `json:"audio_mirror_downstream_ms,omitempty"`
}

// Default returns sensible defaults for first launch.
func Default() Config {
	return Config{
		Device:        "auto",
		Width:         1920,
		Height:        1080,
		FPS:           60,
		Format:        "auto",
		AudioIn:       "auto",
		AudioOut:      "default",
		Volume:        1.0,
		WindowMode:    WindowModeWindowed,
		Display:       "primary",
		AVSyncEnabled: true,
	}
}

// NormalizeWindowMode canonicalizes a persisted window_mode string, falling
// back to the legacy fullscreen boolean when window_mode is empty or invalid.
func NormalizeWindowMode(mode string, legacyFullscreen bool) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case WindowModeWindowed:
		return WindowModeWindowed
	case WindowModeBorderless:
		return WindowModeBorderless
	case WindowModeBorderlessFullscreen, "borderless-fullscreen":
		return WindowModeBorderlessFullscreen
	case WindowModeFullscreen:
		return WindowModeFullscreen
	default:
		if legacyFullscreen {
			return WindowModeFullscreen
		}
		return WindowModeWindowed
	}
}

// DefaultPath returns %APPDATA%\capview\config.json.
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "capview", "config.json")
}

// Load reads config from path, returning Default() if the file does not exist.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	// Clear WindowMode before unmarshaling so legacy configs with only
	// "fullscreen": true resolve to WindowModeFullscreen rather than Default()'s
	// "windowed".
	cfg.WindowMode = ""
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	cfg.WindowMode = NormalizeWindowMode(cfg.WindowMode, cfg.Fullscreen)
	cfg.Fullscreen = cfg.WindowMode == WindowModeFullscreen
	if cfg.Width <= 0 || cfg.Height <= 0 {
		cfg.Width, cfg.Height = 1920, 1080
	}
	if cfg.FPS <= 0 {
		cfg.FPS = 60
	}
	if cfg.Device == "" {
		cfg.Device = "auto"
	}
	if cfg.Format == "" {
		cfg.Format = "auto"
	}
	if cfg.AudioIn == "" {
		cfg.AudioIn = "auto"
	}
	if cfg.AudioOut == "" {
		cfg.AudioOut = "default"
	}
	if cfg.Volume <= 0 || cfg.Volume > 1 {
		cfg.Volume = 1.0
	}
	if cfg.AVSyncOffsetMS < -200 {
		cfg.AVSyncOffsetMS = -200
	} else if cfg.AVSyncOffsetMS > 200 {
		cfg.AVSyncOffsetMS = 200
	}
	if len(cfg.AudioMirrorDownstreamMS) > 0 {
		cleaned := make(map[string]float64, len(cfg.AudioMirrorDownstreamMS))
		for k, v := range cfg.AudioMirrorDownstreamMS {
			if k == "" || math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			if v < 0 {
				v = 0
			} else if v > 250 {
				v = 250
			}
			cleaned[k] = v
		}
		if len(cleaned) > 0 {
			cfg.AudioMirrorDownstreamMS = cleaned
		} else {
			cfg.AudioMirrorDownstreamMS = nil
		}
	}
	return cfg, nil
}

// Save writes cfg to path atomically, creating parent directories if needed.
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
