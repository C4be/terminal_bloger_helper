// Package video implements code-typing video generation.
package video

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the complete video-generator configuration.
type Config struct {
	InputDir     string       `yaml:"input_dir"`
	OutputDir    string       `yaml:"output_dir"`
	Overwrite    bool         `yaml:"overwrite"`
	SkipExisting bool         `yaml:"skip_existing"`
	FailFast     bool         `yaml:"fail_fast"`
	Language     string       `yaml:"language"`
	Video        VideoConfig  `yaml:"video"`
	Editor       EditorConfig `yaml:"editor"`
	Typing       TypingConfig `yaml:"typing"`
	Audio        AudioConfig  `yaml:"audio"`
	Scan         ScanConfig   `yaml:"scan"`
}

// VideoConfig controls duration, dimensions and codec.
type VideoConfig struct {
	Resolution    string  `yaml:"resolution"`
	Width         *int    `yaml:"width"`
	Height        *int    `yaml:"height"`
	FPS           float64 `yaml:"fps"`
	Duration      float64 `yaml:"duration"`
	IntroDuration float64 `yaml:"intro_duration"`
	OutroDuration float64 `yaml:"outro_duration"`
	Codec         string  `yaml:"codec"`
	Quality       string  `yaml:"quality"`
}

// EditorConfig controls the editor-like frame appearance.
type EditorConfig struct {
	Theme        string  `yaml:"theme"`
	FontPath     string  `yaml:"font_path"`
	FontSize     *int    `yaml:"font_size"`
	AutoFontSize bool    `yaml:"auto_font_size"`
	MinFontSize  int     `yaml:"min_font_size"`
	MaxFontSize  int     `yaml:"max_font_size"`
	LineHeight   float64 `yaml:"line_height"`
	LineNumbers  bool    `yaml:"line_numbers"`
	TabSize      int     `yaml:"tab_size"`
	WrapLines    bool    `yaml:"wrap_lines"`
	WindowFrame  bool    `yaml:"window_frame"`
}

// TypingConfig controls the typing timeline and cursor.
type TypingConfig struct {
	NaturalTyping       bool    `yaml:"natural_typing"`
	Seed                int64   `yaml:"seed"`
	CursorEnabled       bool    `yaml:"cursor_enabled"`
	CursorBlinkInterval float64 `yaml:"cursor_blink_interval"`
	CursorWidth         int     `yaml:"cursor_width"`
}

// AudioConfig controls the keyboard audio track.
type AudioConfig struct {
	Enabled bool    `yaml:"enabled"`
	Path    string  `yaml:"path"`
	Volume  float64 `yaml:"volume"`
}

// ScanConfig controls batch source discovery.
type ScanConfig struct {
	Recursive     bool    `yaml:"recursive"`
	Include       string  `yaml:"include"`
	Exclude       string  `yaml:"exclude"`
	MaxFileSizeMB float64 `yaml:"max_file_size_mb"`
}

// Resolution is a named pixel-size preset.
type Resolution struct {
	Name   string
	Width  int
	Height int
}

var resolutions = []Resolution{
	{Name: "horizontal-full-hd", Width: 1920, Height: 1080},
	{Name: "vertical-full-hd", Width: 1080, Height: 1920},
	{Name: "horizontal-2k", Width: 2560, Height: 1440},
	{Name: "vertical-2k", Width: 1440, Height: 2560},
}

// Defaults returns the reference configuration from the original feature.
func Defaults() Config {
	return Config{
		InputDir: "IN", OutputDir: "OUT", SkipExisting: true,
		Video: VideoConfig{
			Resolution: "horizontal-full-hd", FPS: 90, Duration: 20,
			IntroDuration: 2, OutroDuration: 2, Codec: "h264", Quality: "standard",
		},
		Editor: EditorConfig{
			Theme: "dark", AutoFontSize: true, MinFontSize: 14, MaxFontSize: 72,
			LineHeight: 1.35, LineNumbers: true, TabSize: 4, WindowFrame: true,
		},
		Typing: TypingConfig{
			Seed: 42, CursorEnabled: true, CursorBlinkInterval: .5, CursorWidth: 3,
		},
		Audio: AudioConfig{Enabled: true, Path: "keyboard.mp3", Volume: .7},
		Scan:  ScanConfig{Recursive: true, MaxFileSizeMB: 5},
	}
}

// LoadConfig loads strict YAML over defaults. Empty path means defaults only.
func LoadConfig(path string) (Config, error) {
	config := Defaults()
	if strings.TrimSpace(path) == "" {
		return config, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open video config: %w", err)
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("decode video config: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return Config{}, fmt.Errorf("decode video config: multiple YAML documents are not supported")
	} else if !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("decode video config: %w", err)
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

// Validate checks structural and numeric settings.
func (c Config) Validate() error {
	width, height, err := c.Dimensions()
	if err != nil {
		return err
	}
	if width <= 0 || height <= 0 || width%2 != 0 || height%2 != 0 {
		return fmt.Errorf("video dimensions must be positive even numbers, got %dx%d", width, height)
	}
	if c.Video.FPS <= 0 || math.IsNaN(c.Video.FPS) || math.IsInf(c.Video.FPS, 0) {
		return fmt.Errorf("video.fps must be greater than zero")
	}
	if c.Video.Duration <= 0 {
		return fmt.Errorf("video.duration must be greater than zero")
	}
	if c.Video.IntroDuration < 0 || c.Video.OutroDuration < 0 {
		return fmt.Errorf("intro and outro durations cannot be negative")
	}
	if c.TypingDuration() <= 0 {
		return fmt.Errorf("typing duration must be greater than zero")
	}
	if !oneOf(c.Video.Codec, "h264", "prores") {
		return fmt.Errorf("video.codec must be h264 or prores")
	}
	if !oneOf(c.Video.Quality, "preview", "standard", "high") {
		return fmt.Errorf("video.quality must be preview, standard or high")
	}
	if !oneOf(c.Editor.Theme, "dark", "light") {
		return fmt.Errorf("editor.theme must be dark or light")
	}
	if c.Editor.TabSize <= 0 || c.Editor.MinFontSize <= 0 || c.Typing.CursorWidth <= 0 {
		return fmt.Errorf("tab size, minimum font size and cursor width must be positive")
	}
	if c.Editor.MaxFontSize < c.Editor.MinFontSize {
		return fmt.Errorf("editor.max_font_size must be at least min_font_size")
	}
	if c.Editor.FontSize != nil && *c.Editor.FontSize <= 0 {
		return fmt.Errorf("editor.font_size must be positive")
	}
	if c.Editor.LineHeight <= 0 || c.Typing.CursorBlinkInterval <= 0 {
		return fmt.Errorf("line height and cursor blink interval must be positive")
	}
	if c.Audio.Volume < 0 || c.Audio.Volume > 2 {
		return fmt.Errorf("audio.volume must be between 0 and 2")
	}
	if c.Scan.MaxFileSizeMB <= 0 {
		return fmt.Errorf("scan.max_file_size_mb must be greater than zero")
	}
	return nil
}

// Dimensions returns explicit dimensions or a named preset.
func (c Config) Dimensions() (int, int, error) {
	if (c.Video.Width == nil) != (c.Video.Height == nil) {
		return 0, 0, fmt.Errorf("video.width and video.height must be specified together")
	}
	if c.Video.Width != nil {
		return *c.Video.Width, *c.Video.Height, nil
	}
	for _, preset := range resolutions {
		if preset.Name == c.Video.Resolution {
			return preset.Width, preset.Height, nil
		}
	}
	return 0, 0, fmt.Errorf("unknown video resolution %q", c.Video.Resolution)
}

// TypingDuration returns the time occupied by typing, excluding intro/outro.
func (c Config) TypingDuration() float64 {
	return c.Video.Duration - c.Video.IntroDuration - c.Video.OutroDuration
}

// FrameCount returns the rounded number of generated frames.
func (c Config) FrameCount() int {
	return int(math.Round(c.Video.Duration * c.Video.FPS))
}

// Resolutions returns supported presets without exposing mutable package state.
func Resolutions() []Resolution {
	return append([]Resolution(nil), resolutions...)
}

// Themes returns supported editor themes.
func Themes() []string { return []string{"dark", "light"} }

func oneOf(value string, values ...string) bool {
	for _, candidate := range values {
		if value == candidate {
			return true
		}
	}
	return false
}
