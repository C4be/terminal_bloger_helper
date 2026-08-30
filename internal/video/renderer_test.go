package video

import (
	"testing"
)

func TestRendererProducesExactRGBFrame(t *testing.T) {
	if _, err := FindFont(""); err != nil {
		t.Skipf("no system font: %v", err)
	}
	config := Defaults()
	width, height := 320, 240
	fontSize := 14
	config.Video.Width, config.Video.Height = &width, &height
	config.Video.FPS = 10
	config.Video.Duration = 1
	config.Video.IntroDuration = .1
	config.Video.OutroDuration = .1
	config.Editor.FontSize = &fontSize
	config.Audio.Enabled = false
	renderer, err := NewRenderer("hello.py", "def hello():\n\tprint('Привет')\n", "Python", config)
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	defer renderer.Close()
	frame, err := renderer.FrameRGB(5)
	if err != nil {
		t.Fatalf("FrameRGB() error = %v", err)
	}
	if len(frame) != width*height*3 {
		t.Fatalf("frame length = %d, want %d", len(frame), width*height*3)
	}
	if layout := renderer.Layout(); layout.VisibleLines < 1 || layout.CodeRight <= layout.CodeLeft {
		t.Fatalf("invalid layout: %+v", layout)
	}
}

func TestHexColorParser(t *testing.T) {
	value := hex("#ff5f57")
	if value.R != 0xff || value.G != 0x5f || value.B != 0x57 || value.A != 0xff {
		t.Fatalf("hex color = %#v", value)
	}
}
