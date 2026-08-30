package video

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Layout exposes the calculated editor geometry for tests and diagnostics.
type Layout struct {
	Width, Height       int
	Margin              int
	HeaderHeight        int
	CodeTop, CodeBottom int
	CodeLeft, CodeRight int
	GutterWidth         int
	FontSize            int
	LineHeight          int
	VisibleLines        int
	CharacterWidth      int
}

type theme struct {
	window, editor, titleBar, tab, muted, lineNumber, activeLineNumber  color.RGBA
	cursor, text, separator, scrollbar, filename                        color.RGBA
	comments, keywords, functions, classes, strings, numbers, operators color.RGBA
}

// Renderer draws editor frames and converts them to packed RGB24.
type Renderer struct {
	config    Config
	filename  string
	language  string
	timeline  Timeline
	layout    Layout
	colors    theme
	codeFace  font.Face
	titleFace font.Face
	lexer     chroma.Lexer
	static    *image.RGBA
	frame     *image.RGBA
	rgb       []byte
	scroll    float64
	closed    bool
}

// NewRenderer prepares reusable layout, font and static editor chrome.
func NewRenderer(sourcePath, text, language string, config Config) (*Renderer, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	fontPath, err := FindFont(config.Editor.FontPath)
	if err != nil {
		return nil, err
	}
	fontData, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("read font %s: %w", fontPath, err)
	}
	collection, err := opentype.ParseCollection(fontData)
	if err != nil {
		return nil, fmt.Errorf("parse TTF/TTC font %s: %w", fontPath, err)
	}
	fontObject, err := collection.Font(0)
	if err != nil {
		return nil, fmt.Errorf("read first font from %s: %w", fontPath, err)
	}

	timeline := NewTimeline(text, config)
	width, height, _ := config.Dimensions()
	fontSize, err := selectFontSize(fontObject, timeline.Runes, width, height, config)
	if err != nil {
		return nil, err
	}
	codeFace, err := opentype.NewFace(fontObject, &opentype.FaceOptions{Size: float64(fontSize), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, fmt.Errorf("create code font: %w", err)
	}
	margin, header := baseGeometry(width, height, config.Editor.WindowFrame)
	lineHeight := maxInt(1, int(math.Round(float64(fontSize)*config.Editor.LineHeight)))
	digits := len(fmt.Sprintf("%d", strings.Count(string(timeline.Runes), "\n")+1))
	gutter := 12
	if config.Editor.LineNumbers {
		gutter = font.MeasureString(codeFace, strings.Repeat("9", digits)).Ceil() + maxInt(28, fontSize)
	}
	codeTop := margin + header
	codeBottom := height - margin
	codeLeft := margin + gutter + maxInt(12, fontSize/2)
	codeRight := width - margin - 24
	layout := Layout{
		Width: width, Height: height, Margin: margin, HeaderHeight: header,
		CodeTop: codeTop, CodeBottom: codeBottom, CodeLeft: codeLeft, CodeRight: codeRight,
		GutterWidth: gutter, FontSize: fontSize, LineHeight: lineHeight,
		VisibleLines:   maxInt(1, (codeBottom-codeTop-16)/lineHeight),
		CharacterWidth: maxInt(1, font.MeasureString(codeFace, "M").Ceil()),
	}
	titleSize := clampInt(int(math.Round(float64(header)*.34)), 16, 48)
	titleFace, err := opentype.NewFace(fontObject, &opentype.FaceOptions{Size: float64(titleSize), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		_ = codeFace.Close()
		return nil, fmt.Errorf("create title font: %w", err)
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Match(filepath.Base(sourcePath))
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	renderer := &Renderer{
		config: config, filename: filepath.Base(sourcePath), language: language,
		timeline: timeline, layout: layout, colors: themeFor(config.Editor.Theme),
		codeFace: codeFace, titleFace: titleFace, lexer: chroma.Coalesce(lexer),
	}
	renderer.static = renderer.drawStaticFrame()
	renderer.frame = image.NewRGBA(renderer.static.Bounds())
	renderer.rgb = make([]byte, width*height*3)
	return renderer, nil
}

// Layout returns the chosen immutable layout.
func (r *Renderer) Layout() Layout { return r.layout }

// Close releases font resources.
func (r *Renderer) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	first := r.codeFace.Close()
	second := r.titleFace.Close()
	if first != nil {
		return first
	}
	return second
}

// FrameRGB returns one exact width*height*3 RGB24 frame.
func (r *Renderer) FrameRGB(frameIndex int) ([]byte, error) {
	if r.closed {
		return nil, fmt.Errorf("renderer is closed")
	}
	seconds := float64(frameIndex) / r.config.Video.FPS
	visible := r.timeline.VisibleAt(seconds)
	text := string(r.timeline.Runes[:visible])
	logicalLines := strings.Split(text, "\n")
	visualLines := r.visualLines(logicalLines)
	currentRow := len(visualLines) - 1
	target := math.Max(0, float64(currentRow-int(math.Floor(float64(r.layout.VisibleLines)*.72))))
	r.scroll += (target - r.scroll) * math.Min(1, 10/r.config.Video.FPS)
	if visible == len(r.timeline.Runes) && seconds >= r.config.Video.IntroDuration+r.config.TypingDuration() {
		lastStart := maxInt(0, len(visualLines)-r.layout.VisibleLines)
		target = float64(lastStart)
		r.scroll += (target - r.scroll) * math.Min(1, 10/r.config.Video.FPS)
	}

	frame := r.frame
	draw.Draw(frame, frame.Bounds(), r.static, image.Point{}, draw.Src)
	r.drawCode(frame, visualLines, currentRow, seconds)
	rgbaToRGB(r.rgb, frame)
	return r.rgb, nil
}

type visualLine struct {
	text       string
	lineNumber int
}

func (r *Renderer) visualLines(lines []string) []visualLine {
	if !r.config.Editor.WrapLines {
		result := make([]visualLine, len(lines))
		for index, line := range lines {
			result[index] = visualLine{text: line, lineNumber: index + 1}
		}
		return result
	}
	capacity := maxInt(1, (r.layout.CodeRight-r.layout.CodeLeft)/r.layout.CharacterWidth)
	var result []visualLine
	for lineIndex, line := range lines {
		runes := []rune(line)
		if len(runes) == 0 {
			result = append(result, visualLine{lineNumber: lineIndex + 1})
			continue
		}
		for start := 0; start < len(runes); start += capacity {
			end := minInt(len(runes), start+capacity)
			result = append(result, visualLine{text: string(runes[start:end]), lineNumber: lineIndex + 1})
		}
	}
	return result
}

func (r *Renderer) drawStaticFrame() *image.RGBA {
	layout, colors := r.layout, r.colors
	frame := image.NewRGBA(image.Rect(0, 0, layout.Width, layout.Height))
	draw.Draw(frame, frame.Bounds(), &image.Uniform{C: colors.window}, image.Point{}, draw.Src)
	windowRect := image.Rect(layout.Margin, layout.Margin, layout.Width-layout.Margin, layout.Height-layout.Margin)
	draw.Draw(frame, windowRect, &image.Uniform{C: colors.editor}, image.Point{}, draw.Src)
	titleRect := image.Rect(windowRect.Min.X, windowRect.Min.Y, windowRect.Max.X, windowRect.Min.Y+layout.HeaderHeight)
	draw.Draw(frame, titleRect, &image.Uniform{C: colors.titleBar}, image.Point{}, draw.Src)
	draw.Draw(frame, image.Rect(titleRect.Min.X, titleRect.Max.Y-1, titleRect.Max.X, titleRect.Max.Y), &image.Uniform{C: colors.separator}, image.Point{}, draw.Src)

	left := titleRect.Min.X + 24
	if r.config.Editor.WindowFrame {
		radius := maxInt(6, int(math.Round(float64(minInt(layout.Width, layout.Height))*.006)))
		centerY := titleRect.Min.Y + layout.HeaderHeight/2
		for index, value := range []color.RGBA{hex("#ff5f57"), hex("#febc2e"), hex("#28c840")} {
			fillCircle(frame, left+index*(radius*3), centerY, radius, value)
		}
		left += radius * 10
	}
	tabRect := image.Rect(left, titleRect.Min.Y+2, titleRect.Max.X-8, titleRect.Max.Y)
	draw.Draw(frame, tabRect, &image.Uniform{C: colors.tab}, image.Point{}, draw.Src)
	marker := colors.classes
	if strings.EqualFold(filepath.Ext(r.filename), ".py") {
		marker = hex("#3572a5")
	}
	name := shortenFilename(r.filename, r.titleFace, maxInt(20, tabRect.Dx()-64))
	nameWidth := font.MeasureString(r.titleFace, name).Ceil()
	markerRadius := 5
	groupWidth := markerRadius*2 + 10 + nameWidth
	groupX := tabRect.Min.X + (tabRect.Dx()-groupWidth)/2
	baseline := tabRect.Min.Y + (tabRect.Dy()+r.titleFace.Metrics().Ascent.Ceil()-r.titleFace.Metrics().Descent.Ceil())/2
	fillCircle(frame, groupX+markerRadius, baseline-r.titleFace.Metrics().Ascent.Ceil()/3, markerRadius, marker)
	drawer := font.Drawer{Dst: frame, Src: image.NewUniform(colors.filename), Face: r.titleFace, Dot: fixed.P(groupX+markerRadius*2+10, baseline)}
	drawer.DrawString(name)

	if r.config.Editor.LineNumbers {
		separatorX := layout.CodeLeft - maxInt(12, layout.FontSize/2)
		draw.Draw(frame, image.Rect(separatorX, layout.CodeTop, separatorX+1, layout.CodeBottom), &image.Uniform{C: colors.separator}, image.Point{}, draw.Src)
	}
	if r.config.Editor.WindowFrame {
		radius := maxInt(8, int(math.Round(float64(minInt(layout.Width, layout.Height))*.012)))
		clipRoundedCorners(frame, windowRect, radius, colors.window)
	}
	return frame
}

func (r *Renderer) drawCode(frame *image.RGBA, lines []visualLine, currentRow int, seconds float64) {
	layout, colors := r.layout, r.colors
	start := maxInt(0, int(math.Floor(r.scroll)))
	fraction := r.scroll - math.Floor(r.scroll)
	baseY := layout.CodeTop + 12 + r.codeFace.Metrics().Ascent.Ceil() - int(math.Round(fraction*float64(layout.LineHeight)))
	codeClip := frame.SubImage(image.Rect(layout.CodeLeft, layout.CodeTop, layout.CodeRight, layout.CodeBottom)).(*image.RGBA)
	for row := start; row < len(lines) && row <= start+layout.VisibleLines; row++ {
		y := baseY + (row-start)*layout.LineHeight
		if y < layout.CodeTop-r.layout.LineHeight || y > layout.CodeBottom+r.layout.LineHeight {
			continue
		}
		line := lines[row]
		if r.config.Editor.LineNumbers {
			numberColor := colors.lineNumber
			if row == currentRow {
				numberColor = colors.activeLineNumber
			}
			number := fmt.Sprintf("%d", line.lineNumber)
			numberWidth := font.MeasureString(r.codeFace, number).Ceil()
			drawer := font.Drawer{Dst: frame, Src: image.NewUniform(numberColor), Face: r.codeFace, Dot: fixed.P(layout.CodeLeft-maxInt(24, layout.FontSize)-numberWidth, y)}
			drawer.DrawString(number)
		}
		x := layout.CodeLeft
		if !r.config.Editor.WrapLines && row == currentRow {
			lineWidth := font.MeasureString(r.codeFace, line.text).Ceil()
			available := layout.CodeRight - layout.CodeLeft
			if lineWidth > available {
				x -= lineWidth - available + 2*layout.CharacterWidth
			}
		}
		r.drawHighlightedLine(codeClip, line.text, x, y)
	}

	if r.cursorVisible(seconds) && currentRow >= start && currentRow <= start+layout.VisibleLines {
		line := lines[currentRow].text
		x := layout.CodeLeft + font.MeasureString(r.codeFace, line).Ceil()
		if !r.config.Editor.WrapLines {
			available := layout.CodeRight - layout.CodeLeft
			if lineWidth := font.MeasureString(r.codeFace, line).Ceil(); lineWidth > available {
				x -= lineWidth - available + 2*layout.CharacterWidth
			}
		}
		yBottom := baseY + (currentRow-start)*layout.LineHeight + r.codeFace.Metrics().Descent.Ceil()
		yTop := yBottom - maxInt(1, r.codeFace.Metrics().Height.Ceil())
		draw.Draw(codeClip, image.Rect(x, yTop, x+r.config.Typing.CursorWidth, yBottom), &image.Uniform{C: colors.cursor}, image.Point{}, draw.Src)
	}

	if len(lines) > layout.VisibleLines {
		trackTop, trackBottom := layout.CodeTop+8, layout.CodeBottom-8
		trackHeight := trackBottom - trackTop
		thumbHeight := maxInt(20, int(float64(trackHeight)*float64(layout.VisibleLines)/float64(len(lines))))
		progress := 0.0
		if len(lines) > layout.VisibleLines {
			progress = math.Min(1, r.scroll/float64(len(lines)-layout.VisibleLines))
		}
		thumbTop := trackTop + int(progress*float64(trackHeight-thumbHeight))
		draw.Draw(frame, image.Rect(layout.CodeRight+8, thumbTop, layout.CodeRight+13, thumbTop+thumbHeight), &image.Uniform{C: colors.scrollbar}, image.Point{}, draw.Src)
	}
}

func (r *Renderer) drawHighlightedLine(destination draw.Image, line string, x, baseline int) {
	iterator, err := r.lexer.Tokenise(nil, line)
	if err != nil {
		drawer := font.Drawer{Dst: destination, Src: image.NewUniform(r.colors.text), Face: r.codeFace, Dot: fixed.P(x, baseline)}
		drawer.DrawString(line)
		return
	}
	drawer := font.Drawer{Dst: destination, Face: r.codeFace, Dot: fixed.P(x, baseline)}
	for token := iterator(); token != chroma.EOF; token = iterator() {
		drawer.Src = image.NewUniform(r.tokenColor(token.Type))
		drawer.DrawString(token.Value)
	}
}

func (r *Renderer) tokenColor(tokenType chroma.TokenType) color.RGBA {
	switch {
	case tokenType.InCategory(chroma.Comment):
		return r.colors.comments
	case tokenType.InCategory(chroma.Keyword):
		return r.colors.keywords
	case tokenType.InSubCategory(chroma.NameFunction):
		return r.colors.functions
	case tokenType.InSubCategory(chroma.NameClass), tokenType.InSubCategory(chroma.NameBuiltin):
		return r.colors.classes
	case tokenType.InSubCategory(chroma.LiteralString):
		return r.colors.strings
	case tokenType.InSubCategory(chroma.LiteralNumber):
		return r.colors.numbers
	case tokenType.InCategory(chroma.Operator):
		return r.colors.operators
	default:
		return r.colors.text
	}
}

func (r *Renderer) cursorVisible(seconds float64) bool {
	if !r.config.Typing.CursorEnabled {
		return false
	}
	typingStart := r.config.Video.IntroDuration
	typingEnd := typingStart + r.config.TypingDuration()
	if seconds >= typingStart && seconds < typingEnd {
		return true
	}
	return int(seconds/r.config.Typing.CursorBlinkInterval)%2 == 0
}

// FindFont resolves the explicit font or the first supported system font.
func FindFont(explicit string) (string, error) {
	if strings.TrimSpace(explicit) != "" {
		info, err := os.Stat(explicit)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("font file does not exist: %s", explicit)
		}
		return explicit, nil
	}
	for _, candidate := range []string{
		"assets/fonts/JetBrainsMono-Regular.ttf",
		"/System/Library/Fonts/SFNSMono.ttf",
		"/System/Library/Fonts/Menlo.ttc",
		"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
		"C:/Windows/Fonts/consola.ttf",
	} {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no monospace TTF/TTC font found; specify one with --font-path")
}

func selectFontSize(fontObject *opentype.Font, runes []rune, width, height int, config Config) (int, error) {
	if config.Editor.FontSize != nil {
		return *config.Editor.FontSize, nil
	}
	if !config.Editor.AutoFontSize {
		return clampInt(32, config.Editor.MinFontSize, config.Editor.MaxFontSize), nil
	}
	margin, header := baseGeometry(width, height, config.Editor.WindowFrame)
	availableHeight := height - margin - (margin + header) - 16
	lines := strings.Split(string(runes), "\n")
	targetLines := minInt(maxInt(8, len(lines)), 28)
	longest := ""
	for _, line := range lines {
		if utf8.RuneCountInString(line) > utf8.RuneCountInString(longest) {
			longest = line
		}
	}
	low, high, best := config.Editor.MinFontSize, config.Editor.MaxFontSize, config.Editor.MinFontSize
	for low <= high {
		candidate := (low + high) / 2
		face, err := opentype.NewFace(fontObject, &opentype.FaceOptions{Size: float64(candidate), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return 0, fmt.Errorf("measure font: %w", err)
		}
		fitsHeight := int(float64(targetLines)*float64(candidate)*config.Editor.LineHeight) <= availableHeight
		fitsWidth := true
		if !config.Editor.WrapLines {
			preliminaryGutter := 18
			if config.Editor.LineNumbers {
				preliminaryGutter = 38 + len(fmt.Sprintf("%d", len(lines)))*22
			}
			availableWidth := width - 2*margin - preliminaryGutter - maxInt(12, candidate/2) - 24
			fitsWidth = font.MeasureString(face, longest).Ceil() <= availableWidth
		}
		_ = face.Close()
		if fitsHeight && fitsWidth {
			best, low = candidate, candidate+1
		} else {
			high = candidate - 1
		}
	}
	return best, nil
}

func baseGeometry(width, height int, windowFrame bool) (int, int) {
	margin := maxInt(12, int(math.Round(float64(minInt(width, height))*.035)))
	if windowFrame {
		return margin, maxInt(58, int(math.Round(float64(height)*.07)))
	}
	return margin, maxInt(44, int(math.Round(float64(height)*.045)))
}

func rgbaToRGB(result []byte, source *image.RGBA) {
	width, height := source.Bounds().Dx(), source.Bounds().Dy()
	output := 0
	for y := 0; y < height; y++ {
		row := source.Pix[y*source.Stride : y*source.Stride+width*4]
		for x := 0; x < len(row); x += 4 {
			result[output], result[output+1], result[output+2] = row[x], row[x+1], row[x+2]
			output += 3
		}
	}
}

func shortenFilename(name string, face font.Face, available int) string {
	if font.MeasureString(face, name).Ceil() <= available {
		return name
	}
	extension := filepath.Ext(name)
	stem := []rune(strings.TrimSuffix(name, extension))
	for len(stem) > 1 {
		stem = stem[:len(stem)-1]
		candidate := string(stem) + "…" + extension
		if font.MeasureString(face, candidate).Ceil() <= available {
			return candidate
		}
	}
	return "…" + extension
}

func fillCircle(target draw.Image, centerX, centerY, radius int, value color.Color) {
	for y := -radius; y <= radius; y++ {
		half := int(math.Sqrt(float64(radius*radius - y*y)))
		draw.Draw(target, image.Rect(centerX-half, centerY+y, centerX+half+1, centerY+y+1), &image.Uniform{C: value}, image.Point{}, draw.Src)
	}
}

func clipRoundedCorners(target draw.Image, rectangle image.Rectangle, radius int, outside color.Color) {
	centers := []image.Point{
		{X: rectangle.Min.X + radius, Y: rectangle.Min.Y + radius},
		{X: rectangle.Max.X - radius - 1, Y: rectangle.Min.Y + radius},
		{X: rectangle.Min.X + radius, Y: rectangle.Max.Y - radius - 1},
		{X: rectangle.Max.X - radius - 1, Y: rectangle.Max.Y - radius - 1},
	}
	areas := []image.Rectangle{
		image.Rect(rectangle.Min.X, rectangle.Min.Y, rectangle.Min.X+radius, rectangle.Min.Y+radius),
		image.Rect(rectangle.Max.X-radius, rectangle.Min.Y, rectangle.Max.X, rectangle.Min.Y+radius),
		image.Rect(rectangle.Min.X, rectangle.Max.Y-radius, rectangle.Min.X+radius, rectangle.Max.Y),
		image.Rect(rectangle.Max.X-radius, rectangle.Max.Y-radius, rectangle.Max.X, rectangle.Max.Y),
	}
	for index, area := range areas {
		center := centers[index]
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				dx, dy := x-center.X, y-center.Y
				if dx*dx+dy*dy > radius*radius {
					target.Set(x, y, outside)
				}
			}
		}
	}
}

func themeFor(name string) theme {
	if name == "light" {
		return theme{
			window: hex("#e6e6e6"), editor: hex("#ffffff"), titleBar: hex("#dddddd"), tab: hex("#ffffff"), muted: hex("#6e6e6e"),
			lineNumber: hex("#787878"), activeLineNumber: hex("#333333"), cursor: hex("#000000"), text: hex("#001080"), separator: hex("#d4d4d4"),
			scrollbar: hex("#8a8a8a"), filename: hex("#333333"), comments: hex("#008000"), keywords: hex("#af00db"), functions: hex("#795e26"),
			classes: hex("#267f99"), strings: hex("#a31515"), numbers: hex("#098658"), operators: hex("#000000"),
		}
	}
	return theme{
		window: hex("#111318"), editor: hex("#1e1e1e"), titleBar: hex("#181818"), tab: hex("#1e1e1e"), muted: hex("#858585"),
		lineNumber: hex("#858585"), activeLineNumber: hex("#c6c6c6"), cursor: hex("#aeafad"), text: hex("#d4d4d4"), separator: hex("#2b2b2b"),
		scrollbar: hex("#797979"), filename: hex("#ffffff"), comments: hex("#6a9955"), keywords: hex("#c586c0"), functions: hex("#dcdcaa"),
		classes: hex("#4ec9b0"), strings: hex("#ce9178"), numbers: hex("#b5cea8"), operators: hex("#d4d4d4"),
	}
}

func hex(value string) color.RGBA {
	value = strings.TrimPrefix(value, "#")
	var red, green, blue uint8
	_, _ = fmt.Sscanf(value, "%02x%02x%02x", &red, &green, &blue)
	return color.RGBA{R: red, G: green, B: blue, A: 255}
}

func clampInt(value, minimum, maximum int) int { return maxInt(minimum, minInt(maximum, value)) }
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
