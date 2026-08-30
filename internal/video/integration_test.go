package video

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFFmpegIntegrationCreatesVideoAndAudioStreams(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobePath, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	config := Defaults()
	width, height := 320, 240
	config.Video.Width, config.Video.Height = &width, &height
	config.Video.FPS = 5
	config.Video.Duration = 1
	config.Video.IntroDuration = .2
	config.Video.OutroDuration = .2
	config.Video.Quality = "preview"
	audioPath, cleanup, err := resolveAudio(config)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	output := filepath.Join(t.TempDir(), "integration.mov")
	frame := bytes.Repeat([]byte{20, 30, 40}, width*height)
	err = (FFmpeg{Binary: ffmpegPath}).Encode(context.Background(), config, audioPath, output, func(int) ([]byte, error) {
		return frame, nil
	}, nil)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	info, err := os.Stat(output)
	if err != nil || info.Size() == 0 {
		t.Fatalf("invalid output: info=%v err=%v", info, err)
	}
	probe := exec.Command(ffprobePath, "-v", "error", "-show_entries", "stream=codec_type,width,height,r_frame_rate:format=duration", "-of", "json", output)
	probeOutput, err := probe.Output()
	if err != nil {
		t.Fatalf("ffprobe: %v", err)
	}
	var metadata struct {
		Streams []struct {
			CodecType  string `json:"codec_type"`
			Width      int    `json:"width"`
			Height     int    `json:"height"`
			RFrameRate string `json:"r_frame_rate"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(probeOutput, &metadata); err != nil {
		t.Fatal(err)
	}
	videoFound, audioFound := false, false
	for _, stream := range metadata.Streams {
		if stream.CodecType == "video" {
			videoFound = true
			if stream.Width != width || stream.Height != height || !strings.HasPrefix(stream.RFrameRate, "5/") {
				t.Fatalf("unexpected video stream: %+v", stream)
			}
		}
		if stream.CodecType == "audio" {
			audioFound = true
		}
	}
	duration, err := strconv.ParseFloat(metadata.Format.Duration, 64)
	if err != nil {
		t.Fatal(err)
	}
	if !videoFound || !audioFound || math.Abs(duration-config.Video.Duration) > .2 {
		t.Fatalf("ffprobe metadata = %+v", metadata)
	}
}
