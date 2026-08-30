package video

import (
	"strings"
	"testing"
)

func TestFFmpegArgsContainRawVideoAudioAndCodec(t *testing.T) {
	config := Defaults()
	args, err := (FFmpeg{}).Args(config, "/tmp/keyboard.mp3", "/tmp/output.mov")
	if err != nil {
		t.Fatalf("Args() error = %v", err)
	}
	joined := strings.Join(args, " ")
	for _, expected := range []string{"-f rawvideo", "-pix_fmt rgb24", "-stream_loop -1", "adelay=2000:all=1", "-c:v libx264", "-c:a aac", "-f mov /tmp/output.mov"} {
		if !strings.Contains(joined, expected) {
			t.Errorf("args do not contain %q: %s", expected, joined)
		}
	}
}

func TestFFmpegArgsForMutedProRes(t *testing.T) {
	config := Defaults()
	config.Audio.Enabled = false
	config.Video.Codec = "prores"
	config.Video.Quality = "high"
	args, err := (FFmpeg{}).Args(config, "", "out.mov")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-an -c:v prores_ks -profile:v 3") || strings.Contains(joined, "-c:a") {
		t.Fatalf("unexpected ProRes args: %s", joined)
	}
}
