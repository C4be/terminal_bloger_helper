package video

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

// FrameSource generates a single RGB24 frame on demand.
type FrameSource func(frameIndex int) ([]byte, error)

// FFmpeg streams raw frames to one FFmpeg process.
type FFmpeg struct {
	Binary string
}

// Args returns deterministic arguments for the configured video and audio.
func (f FFmpeg) Args(config Config, audioPath, outputPath string) ([]string, error) {
	width, height, err := config.Dimensions()
	if err != nil {
		return nil, err
	}
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", "rgb24",
		"-s", fmt.Sprintf("%dx%d", width, height),
		"-r", formatFloat(config.Video.FPS), "-i", "pipe:0",
	}
	if config.Audio.Enabled {
		if strings.TrimSpace(audioPath) == "" {
			return nil, fmt.Errorf("audio is enabled but no audio path was supplied")
		}
		typing := config.TypingDuration()
		fade := minFloat(.08, typing/4)
		fadeOut := typing - fade
		delay := int(config.Video.IntroDuration * 1000)
		filter := fmt.Sprintf(
			"[1:a]atrim=duration=%s,asetpts=PTS-STARTPTS,volume=%s,afade=t=in:st=0:d=%s,afade=t=out:st=%s:d=%s,adelay=%d:all=1,apad,atrim=duration=%s[a]",
			formatFloat(typing), formatFloat(config.Audio.Volume), formatFloat(fade), formatFloat(fadeOut), formatFloat(fade), delay, formatFloat(config.Video.Duration),
		)
		args = append(args, "-stream_loop", "-1", "-i", audioPath, "-filter_complex", filter, "-map", "0:v:0", "-map", "[a]")
	} else {
		args = append(args, "-map", "0:v:0", "-an")
	}
	args = append(args, videoCodecArgs(config)...)
	if config.Audio.Enabled {
		if config.Video.Codec == "prores" {
			args = append(args, "-c:a", "pcm_s16le")
		} else {
			args = append(args, "-c:a", "aac")
		}
	}
	args = append(args,
		"-t", formatFloat(config.Video.Duration),
		"-movflags", "+faststart", "-f", "mov", outputPath,
	)
	return args, nil
}

// Encode starts FFmpeg and writes each frame directly to stdin.
func (f FFmpeg) Encode(ctx context.Context, config Config, audioPath, outputPath string, source FrameSource, progress func(int, int)) error {
	binary := f.Binary
	if binary == "" {
		binary = "ffmpeg"
	}
	args, err := f.Args(config, audioPath, outputPath)
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, binary, args...)
	stderr := &tailBuffer{limit: 2000}
	command.Stderr = stderr
	stdin, err := command.StdinPipe()
	if err != nil {
		return fmt.Errorf("open FFmpeg stdin: %w", err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start FFmpeg: %w", err)
	}

	width, height, _ := config.Dimensions()
	expected := width * height * 3
	total := config.FrameCount()
	encodeErr := error(nil)
	for index := 0; index < total; index++ {
		if err := ctx.Err(); err != nil {
			encodeErr = err
			break
		}
		frame, err := source(index)
		if err != nil {
			encodeErr = fmt.Errorf("render frame %d: %w", index, err)
			break
		}
		if len(frame) != expected {
			encodeErr = fmt.Errorf("frame %d has %d RGB bytes, want %d", index, len(frame), expected)
			break
		}
		if err := writeAll(stdin, frame); err != nil {
			encodeErr = fmt.Errorf("write frame %d to FFmpeg: %w", index, err)
			break
		}
		if progress != nil {
			progress(index+1, total)
		}
	}
	if closeErr := stdin.Close(); encodeErr == nil && closeErr != nil {
		encodeErr = fmt.Errorf("close FFmpeg stdin: %w", closeErr)
	}
	if encodeErr != nil && command.Process != nil {
		_ = command.Process.Kill()
	}
	waitErr := command.Wait()
	if encodeErr != nil {
		if detail := strings.TrimSpace(stderr.String()); detail != "" {
			return fmt.Errorf("%w; FFmpeg: %s", encodeErr, detail)
		}
		return encodeErr
	}
	if waitErr != nil {
		return fmt.Errorf("FFmpeg failed: %w: %s", waitErr, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func writeAll(destination io.Writer, data []byte) error {
	for len(data) > 0 {
		written, err := destination.Write(data)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		data = data[written:]
	}
	return nil
}

func videoCodecArgs(config Config) []string {
	if config.Video.Codec == "prores" {
		profile := map[string]string{"preview": "0", "standard": "2", "high": "3"}[config.Video.Quality]
		return []string{"-c:v", "prores_ks", "-profile:v", profile, "-pix_fmt", "yuv422p10le"}
	}
	preset := map[string]string{"preview": "ultrafast", "standard": "medium", "high": "slow"}[config.Video.Quality]
	crf := map[string]string{"preview": "28", "standard": "20", "high": "16"}[config.Video.Quality]
	return []string{"-c:v", "libx264", "-preset", preset, "-crf", crf, "-pix_fmt", "yuv420p"}
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

type tailBuffer struct {
	data  []byte
	limit int
}

func (b *tailBuffer) Write(value []byte) (int, error) {
	original := len(value)
	b.data = append(b.data, value...)
	if len(b.data) > b.limit {
		b.data = bytes.Clone(b.data[len(b.data)-b.limit:])
	}
	return original, nil
}

func (b *tailBuffer) String() string { return string(b.data) }

var _ io.Writer = (*tailBuffer)(nil)
