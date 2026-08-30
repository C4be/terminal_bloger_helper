package video

import (
	"reflect"
	"testing"
)

func TestTimelineShowsAllTextEvenAtLowFPS(t *testing.T) {
	config := Defaults()
	config.Video.Duration = 3
	config.Video.IntroDuration = 1
	config.Video.OutroDuration = 1
	timeline := NewTimeline("Привет\tмир", config)
	if timeline.VisibleAt(.9) != 0 {
		t.Fatal("intro unexpectedly revealed text")
	}
	if got := timeline.VisibleAt(2.1); got != len(timeline.Runes) {
		t.Fatalf("outro visible runes = %d, want %d", got, len(timeline.Runes))
	}
}

func TestNaturalTimelineIsDeterministic(t *testing.T) {
	config := Defaults()
	config.Typing.NaturalTyping = true
	first := NewTimeline("a,b.\n", config)
	second := NewTimeline("a,b.\n", config)
	if !reflect.DeepEqual(first.Thresholds, second.Thresholds) {
		t.Fatal("same seed produced different thresholds")
	}
}

func TestExpandTabsUsesTabStops(t *testing.T) {
	if got := ExpandTabs("a\tb\n\tx", 4); got != "a   b\n    x" {
		t.Fatalf("ExpandTabs() = %q", got)
	}
}

func TestTimelineRevealsEverythingOnLastFrameWithoutOutro(t *testing.T) {
	config := Defaults()
	config.Video.FPS = 5
	config.Video.Duration = 1
	config.Video.IntroDuration = 0
	config.Video.OutroDuration = 0
	timeline := NewTimeline("abcdef", config)
	lastFrameTime := float64(config.FrameCount()-1) / config.Video.FPS
	if got := timeline.VisibleAt(lastFrameTime); got != len(timeline.Runes) {
		t.Fatalf("last frame contains %d/%d runes", got, len(timeline.Runes))
	}
}
