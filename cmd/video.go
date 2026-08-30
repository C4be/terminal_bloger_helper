package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/C4be/terminal_bloger_helper/internal/app"
	"github.com/C4be/terminal_bloger_helper/internal/video"
)

type videoFlags struct {
	configPath                                                                 string
	inputDir, outputDir, resolution, codec, quality, theme, fontPath, language string
	audioPath, include, exclude                                                string
	logFile                                                                    string
	width, height, fontSize, minFontSize, maxFontSize, tabSize, cursorWidth    int
	fps, duration, intro, outro, lineHeight, blink, volume, maxFileSize        float64
	seed                                                                       int64
	overwrite, skipExisting, failFast, autoFont, lineNumbers, wrapLines        bool
	windowFrame, naturalTyping, cursorEnabled, audioEnabled, recursive         bool
	mute, noMute, uniformTyping, noCursor, noAutoFont, noLineNumbers           bool
	noWrapLines, noWindowFrame, noRecursive, verbose, debug                    bool
}

func newVideoCommand(application application) *cobra.Command {
	flags := &videoFlags{}
	command := &cobra.Command{
		Use:   "video",
		Short: "Create a MOV video that types source code with keyboard sound",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := flags.load(command)
			if err != nil {
				return err
			}
			return application.Video(command.Context(), app.VideoOptions{Action: app.VideoInteractive, Config: config, Verbose: flags.verbose, Debug: flags.debug, LogFile: flags.logFile})
		},
	}
	flags.bind(command)
	command.AddCommand(
		videoActionCommand(application, flags, "render-all", "Render every supported source under input-dir", app.VideoRenderAll, 0, 0),
		videoActionCommand(application, flags, "render-file PATH", "Render one source file", app.VideoRenderFile, 1, 1),
		videoActionCommand(application, flags, "list-files", "List files selected for batch rendering", app.VideoListFiles, 0, 0),
		videoActionCommand(application, flags, "list-themes", "List editor themes", app.VideoListThemes, 0, 0),
		videoActionCommand(application, flags, "list-resolutions", "List video resolution presets", app.VideoListSizes, 0, 0),
		videoActionCommand(application, flags, "validate [PATH]", "Validate dependencies, config and optional source", app.VideoValidate, 0, 1),
	)
	return command
}

func videoActionCommand(application application, flags *videoFlags, use, short string, action app.VideoAction, minimumArgs, maximumArgs int) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.RangeArgs(minimumArgs, maximumArgs),
		RunE: func(command *cobra.Command, args []string) error {
			config, err := flags.load(command)
			if err != nil {
				return err
			}
			path := ""
			if len(args) > 0 {
				path = args[0]
			}
			if action == app.VideoRenderFile && flags.configPath == "" && !command.Flags().Changed("input-dir") {
				config.InputDir = filepath.Dir(path)
			}
			return application.Video(command.Context(), app.VideoOptions{Action: action, Path: path, Config: config, Verbose: flags.verbose, Debug: flags.debug, LogFile: flags.logFile})
		},
	}
}

func (f *videoFlags) bind(command *cobra.Command) {
	p := command.PersistentFlags()
	defaults := video.Defaults()
	p.StringVar(&f.configPath, "config", "", "strict YAML video configuration")
	p.StringVarP(&f.inputDir, "input-dir", "i", defaults.InputDir, "batch input directory")
	p.StringVarP(&f.outputDir, "output-dir", "o", defaults.OutputDir, "MOV output directory")
	p.BoolVar(&f.overwrite, "overwrite", defaults.Overwrite, "atomically replace existing output")
	p.BoolVar(&f.skipExisting, "skip-existing", defaults.SkipExisting, "skip existing output when overwrite is false")
	p.BoolVar(&f.failFast, "fail-fast", defaults.FailFast, "stop batch rendering on first error")
	p.StringVar(&f.language, "language", defaults.Language, "force syntax language")
	p.StringVar(&f.resolution, "resolution", defaults.Video.Resolution, "named resolution preset")
	p.IntVar(&f.width, "width", 0, "custom even width (requires height)")
	p.IntVar(&f.height, "height", 0, "custom even height (requires width)")
	p.Float64Var(&f.fps, "fps", defaults.Video.FPS, "frames per second")
	p.Float64Var(&f.duration, "duration", defaults.Video.Duration, "total duration in seconds")
	p.Float64Var(&f.intro, "intro", defaults.Video.IntroDuration, "intro duration in seconds")
	p.Float64Var(&f.intro, "intro-duration", defaults.Video.IntroDuration, "intro duration in seconds")
	p.Float64Var(&f.outro, "outro", defaults.Video.OutroDuration, "outro duration in seconds")
	p.Float64Var(&f.outro, "outro-duration", defaults.Video.OutroDuration, "outro duration in seconds")
	p.StringVar(&f.codec, "codec", defaults.Video.Codec, "h264 or prores")
	p.StringVar(&f.quality, "quality", defaults.Video.Quality, "preview, standard or high")
	p.StringVar(&f.theme, "theme", defaults.Editor.Theme, "dark or light")
	p.StringVar(&f.fontPath, "font-path", defaults.Editor.FontPath, "TTF/TTC monospace font")
	p.IntVar(&f.fontSize, "font-size", 0, "explicit font size")
	p.BoolVar(&f.autoFont, "auto-font-size", defaults.Editor.AutoFontSize, "automatically fit font size")
	p.BoolVar(&f.noAutoFont, "no-auto-font-size", false, "disable automatic font sizing")
	p.IntVar(&f.minFontSize, "min-font-size", defaults.Editor.MinFontSize, "minimum auto font size")
	p.IntVar(&f.maxFontSize, "max-font-size", defaults.Editor.MaxFontSize, "maximum auto font size")
	p.Float64Var(&f.lineHeight, "line-height", defaults.Editor.LineHeight, "line-height multiplier")
	p.BoolVar(&f.lineNumbers, "line-numbers", defaults.Editor.LineNumbers, "draw line numbers")
	p.BoolVar(&f.noLineNumbers, "no-line-numbers", false, "hide line numbers")
	p.IntVar(&f.tabSize, "tab-size", defaults.Editor.TabSize, "spaces per tab stop")
	p.BoolVar(&f.wrapLines, "wrap-lines", defaults.Editor.WrapLines, "wrap long lines")
	p.BoolVar(&f.noWrapLines, "no-wrap-lines", false, "disable long-line wrapping")
	p.BoolVar(&f.windowFrame, "window-frame", defaults.Editor.WindowFrame, "draw editor window chrome")
	p.BoolVar(&f.noWindowFrame, "no-window-frame", false, "hide editor window chrome")
	p.BoolVar(&f.naturalTyping, "natural-typing", defaults.Typing.NaturalTyping, "add deterministic punctuation pauses")
	p.BoolVar(&f.uniformTyping, "uniform-typing", false, "use uniform character timing")
	p.Int64Var(&f.seed, "seed", defaults.Typing.Seed, "natural typing random seed")
	p.BoolVar(&f.cursorEnabled, "cursor", defaults.Typing.CursorEnabled, "draw typing cursor")
	p.BoolVar(&f.noCursor, "no-cursor", false, "hide typing cursor")
	p.Float64Var(&f.blink, "cursor-blink", defaults.Typing.CursorBlinkInterval, "cursor blink interval")
	p.Float64Var(&f.blink, "cursor-blink-interval", defaults.Typing.CursorBlinkInterval, "cursor blink interval")
	p.IntVar(&f.cursorWidth, "cursor-width", defaults.Typing.CursorWidth, "cursor width in pixels")
	p.BoolVar(&f.audioEnabled, "audio", defaults.Audio.Enabled, "add keyboard audio")
	p.StringVar(&f.audioPath, "sound", defaults.Audio.Path, "keyboard audio file; default uses embedded sound")
	p.StringVar(&f.audioPath, "keyboard-sound", defaults.Audio.Path, "keyboard audio file; default uses embedded sound")
	p.BoolVar(&f.mute, "mute", false, "disable keyboard audio")
	p.BoolVar(&f.noMute, "no-mute", false, "enable keyboard audio")
	p.Float64Var(&f.volume, "volume", defaults.Audio.Volume, "keyboard volume from 0 to 2")
	p.Float64Var(&f.volume, "keyboard-volume", defaults.Audio.Volume, "keyboard volume from 0 to 2")
	p.BoolVar(&f.recursive, "recursive", defaults.Scan.Recursive, "scan subdirectories")
	p.BoolVar(&f.noRecursive, "no-recursive", false, "scan only direct children")
	p.StringVar(&f.include, "include", defaults.Scan.Include, "include glob over relative POSIX path")
	p.StringVar(&f.exclude, "exclude", defaults.Scan.Exclude, "exclude glob over relative POSIX path")
	p.Float64Var(&f.maxFileSize, "max-file-size", defaults.Scan.MaxFileSizeMB, "maximum source size in MiB")
	p.Float64Var(&f.maxFileSize, "max-file-size-mb", defaults.Scan.MaxFileSizeMB, "maximum source size in MiB")
	p.BoolVarP(&f.verbose, "verbose", "v", false, "show detailed informational progress")
	p.BoolVar(&f.debug, "debug", false, "show merged configuration and debug details")
	p.StringVar(&f.logFile, "log-file", "", "duplicate UTF-8 video log to a file")
}

func (f *videoFlags) load(command *cobra.Command) (video.Config, error) {
	config, err := video.LoadConfig(f.configPath)
	if err != nil {
		return video.Config{}, err
	}
	changed := command.Flags().Changed
	if changed("input-dir") {
		config.InputDir = f.inputDir
	}
	if changed("output-dir") {
		config.OutputDir = f.outputDir
	}
	if changed("overwrite") {
		config.Overwrite = f.overwrite
	}
	if changed("skip-existing") {
		config.SkipExisting = f.skipExisting
	}
	if changed("fail-fast") {
		config.FailFast = f.failFast
	}
	if changed("language") {
		config.Language = f.language
	}
	if changed("resolution") {
		config.Video.Resolution = f.resolution
	}
	if changed("width") {
		config.Video.Width = intPointer(f.width)
	}
	if changed("height") {
		config.Video.Height = intPointer(f.height)
	}
	if changed("fps") {
		config.Video.FPS = f.fps
	}
	if changed("duration") {
		config.Video.Duration = f.duration
	}
	if changed("intro") || changed("intro-duration") {
		config.Video.IntroDuration = f.intro
	}
	if changed("outro") || changed("outro-duration") {
		config.Video.OutroDuration = f.outro
	}
	if changed("codec") {
		config.Video.Codec = f.codec
	}
	if changed("quality") {
		config.Video.Quality = f.quality
	}
	if changed("theme") {
		config.Editor.Theme = f.theme
	}
	if changed("font-path") {
		config.Editor.FontPath = f.fontPath
	}
	if changed("font-size") {
		config.Editor.FontSize = intPointer(f.fontSize)
		config.Editor.AutoFontSize = false
	}
	if changed("auto-font-size") {
		config.Editor.AutoFontSize = f.autoFont
	}
	if changed("no-auto-font-size") {
		config.Editor.AutoFontSize = !f.noAutoFont
	}
	if changed("min-font-size") {
		config.Editor.MinFontSize = f.minFontSize
	}
	if changed("max-font-size") {
		config.Editor.MaxFontSize = f.maxFontSize
	}
	if changed("line-height") {
		config.Editor.LineHeight = f.lineHeight
	}
	if changed("line-numbers") {
		config.Editor.LineNumbers = f.lineNumbers
	}
	if changed("no-line-numbers") {
		config.Editor.LineNumbers = !f.noLineNumbers
	}
	if changed("tab-size") {
		config.Editor.TabSize = f.tabSize
	}
	if changed("wrap-lines") {
		config.Editor.WrapLines = f.wrapLines
	}
	if changed("no-wrap-lines") {
		config.Editor.WrapLines = !f.noWrapLines
	}
	if changed("window-frame") {
		config.Editor.WindowFrame = f.windowFrame
	}
	if changed("no-window-frame") {
		config.Editor.WindowFrame = !f.noWindowFrame
	}
	if changed("natural-typing") {
		config.Typing.NaturalTyping = f.naturalTyping
	}
	if changed("uniform-typing") {
		config.Typing.NaturalTyping = !f.uniformTyping
	}
	if changed("seed") {
		config.Typing.Seed = f.seed
	}
	if changed("cursor") {
		config.Typing.CursorEnabled = f.cursorEnabled
	}
	if changed("no-cursor") {
		config.Typing.CursorEnabled = !f.noCursor
	}
	if changed("cursor-blink") || changed("cursor-blink-interval") {
		config.Typing.CursorBlinkInterval = f.blink
	}
	if changed("cursor-width") {
		config.Typing.CursorWidth = f.cursorWidth
	}
	if changed("audio") {
		config.Audio.Enabled = f.audioEnabled
	}
	if changed("mute") {
		config.Audio.Enabled = !f.mute
	}
	if changed("no-mute") {
		config.Audio.Enabled = f.noMute
	}
	if changed("sound") || changed("keyboard-sound") {
		config.Audio.Path = f.audioPath
	}
	if changed("volume") || changed("keyboard-volume") {
		config.Audio.Volume = f.volume
	}
	if changed("recursive") {
		config.Scan.Recursive = f.recursive
	}
	if changed("no-recursive") {
		config.Scan.Recursive = !f.noRecursive
	}
	if changed("include") {
		config.Scan.Include = f.include
	}
	if changed("exclude") {
		config.Scan.Exclude = f.exclude
	}
	if changed("max-file-size") || changed("max-file-size-mb") {
		config.Scan.MaxFileSizeMB = f.maxFileSize
	}
	if err := config.Validate(); err != nil {
		return video.Config{}, fmt.Errorf("validate video options: %w", err)
	}
	return config, nil
}

func intPointer(value int) *int { return &value }
