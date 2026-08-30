package video

import (
	"math/rand"
	"sort"
	"strings"
)

// Timeline contains expanded runes and normalized reveal thresholds.
type Timeline struct {
	Runes      []rune
	Thresholds []float64
	Intro      float64
	Typing     float64
	FrameStep  float64
}

// NewTimeline expands tabs and creates a deterministic reveal schedule.
func NewTimeline(text string, config Config) Timeline {
	expanded := []rune(ExpandTabs(text, config.Editor.TabSize))
	thresholds := make([]float64, len(expanded))
	if len(expanded) == 0 {
		return Timeline{Runes: expanded, Thresholds: thresholds, Intro: config.Video.IntroDuration, Typing: config.TypingDuration(), FrameStep: 1 / config.Video.FPS}
	}
	random := rand.New(rand.NewSource(config.Typing.Seed))
	total := 0.0
	for index, character := range expanded {
		weight := 1.0
		if config.Typing.NaturalTyping {
			weight = .82 + random.Float64()*.36
			switch character {
			case ',':
				weight *= 1.6
			case '.':
				weight *= 1.8
			case ':', ';':
				weight *= 1.7
			case ')', ']', '}':
				weight *= 1.35
			case '\n':
				weight *= 2.1
			}
		}
		total += weight
		thresholds[index] = total
	}
	for index := range thresholds {
		thresholds[index] /= total
	}
	return Timeline{Runes: expanded, Thresholds: thresholds, Intro: config.Video.IntroDuration, Typing: config.TypingDuration(), FrameStep: 1 / config.Video.FPS}
}

// VisibleAt returns the count of runes visible at the supplied video time.
func (t Timeline) VisibleAt(seconds float64) int {
	if seconds < t.Intro || len(t.Runes) == 0 {
		return 0
	}
	progress := (seconds - t.Intro) / t.Typing
	if seconds+t.FrameStep >= t.Intro+t.Typing {
		return len(t.Runes)
	}
	if progress >= 1 {
		return len(t.Runes)
	}
	if progress <= 0 {
		return 0
	}
	return sort.Search(len(t.Thresholds), func(index int) bool { return t.Thresholds[index] > progress })
}

// ExpandTabs replaces tabs with spaces up to the next tab stop.
func ExpandTabs(text string, tabSize int) string {
	if tabSize <= 0 {
		tabSize = 4
	}
	var builder strings.Builder
	column := 0
	for _, character := range text {
		switch character {
		case '\t':
			spaces := tabSize - column%tabSize
			builder.WriteString(strings.Repeat(" ", spaces))
			column += spaces
		case '\n':
			builder.WriteRune(character)
			column = 0
		default:
			builder.WriteRune(character)
			column++
		}
	}
	return builder.String()
}
