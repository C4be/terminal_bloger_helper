// Package app coordinates terminal workflows and infrastructure.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/C4be/terminal_bloger_helper/internal/config"
	"github.com/C4be/terminal_bloger_helper/internal/deps"
	"github.com/C4be/terminal_bloger_helper/internal/llm"
	"github.com/C4be/terminal_bloger_helper/internal/llm/cloudru"
	"github.com/C4be/terminal_bloger_helper/internal/llm/ollama"
	"github.com/C4be/terminal_bloger_helper/internal/output"
	"github.com/C4be/terminal_bloger_helper/internal/prompts"
	"github.com/C4be/terminal_bloger_helper/internal/research"
	"github.com/C4be/terminal_bloger_helper/internal/tui"
	"github.com/C4be/terminal_bloger_helper/internal/video"
)

// RunOptions controls one interactive generation session.
type RunOptions struct {
	Online bool
	Web    bool
}

// VideoAction selects one code-video workflow.
type VideoAction string

const (
	VideoInteractive VideoAction = "interactive"
	VideoRenderFile  VideoAction = "render-file"
	VideoRenderAll   VideoAction = "render-all"
	VideoListFiles   VideoAction = "list-files"
	VideoListThemes  VideoAction = "list-themes"
	VideoListSizes   VideoAction = "list-resolutions"
	VideoValidate    VideoAction = "validate"
)

// VideoOptions contains the fully merged YAML/CLI settings.
type VideoOptions struct {
	Action  VideoAction
	Path    string
	Config  video.Config
	Verbose bool
	Debug   bool
	LogFile string
}

// App is the application layer entry point.
type App struct {
	logger       *slog.Logger
	config       *config.Store
	console      *tui.Console
	httpClient   *http.Client
	research     *research.Client
	dependencies *deps.Manager
	video        *video.Service
	now          func() time.Time
}

// New wires the production application.
func New(logger *slog.Logger) (*App, error) {
	if logger == nil {
		logger = slog.Default()
	}
	store, err := config.NewStore()
	if err != nil {
		return nil, fmt.Errorf("create config store: %w", err)
	}

	httpClient := &http.Client{Timeout: 10 * time.Minute}
	researchClient := &http.Client{Timeout: 30 * time.Second}
	return &App{
		logger:       logger,
		config:       store,
		console:      tui.NewConsole(os.Stdin, os.Stdout),
		httpClient:   httpClient,
		research:     research.NewClient(researchClient),
		dependencies: deps.NewManager(os.Stdin, os.Stdout, os.Stderr),
		video:        video.NewService(),
		now:          time.Now,
	}, nil
}

// Run starts one interactive generation session.
func (a *App) Run(ctx context.Context, options RunOptions) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("application context: %w", err)
	}
	if !options.Online {
		if err := a.ensureDependency(ctx, deps.Ollama()); err != nil {
			return err
		}
	}

	cfg, err := a.config.Load()
	if err != nil {
		return err
	}

	provider, mode, model, err := a.provider(ctx, &cfg, options.Online)
	if err != nil {
		return err
	}
	a.console.Header(mode, model)

	template, err := a.selectTemplate(ctx)
	if err != nil {
		return fmt.Errorf("select prompt scenario: %w", err)
	}
	answers, err := a.collectAnswers(ctx, template)
	if err != nil {
		return fmt.Errorf("collect prompt data: %w", err)
	}

	material := a.researchMaterial(ctx, template, answers, options.Web)
	prompt, err := prompts.Compose(template, answers, material)
	if err != nil {
		return fmt.Errorf("compose prompt: %w", err)
	}

	a.console.Info(fmt.Sprintf("Генерация финального ответа (лимит до %d токенов)…", template.MaxOutputTokens))
	request := llm.Request{
		System:        prompts.SystemInstruction,
		Prompt:        prompt,
		MaxTokens:     template.MaxOutputTokens,
		ContextTokens: cfg.Ollama.ContextLength,
	}
	response, err := provider.Generate(ctx, request)
	if err != nil {
		return fmt.Errorf("generate response: %w", err)
	}
	if validationErr := prompts.ValidateResponse(template, response.Content); validationErr != nil {
		a.console.Warn("Ответ не прошёл проверку: " + validationErr.Error())
		a.console.Info("Повторяю генерацию с обязательной коррекцией…")
		retryRequest := request
		retryRequest.Prompt += prompts.RetryInstruction(validationErr)
		retryResponse, retryErr := provider.Generate(ctx, retryRequest)
		if retryErr != nil {
			a.console.Warn("Повторная генерация завершилась ошибкой; сохраняю первый ответ: " + retryErr.Error())
		} else {
			response = retryResponse
			if retryValidationErr := prompts.ValidateResponse(template, response.Content); retryValidationErr != nil {
				a.console.Warn("Повторный ответ всё ещё не полностью соответствует формату: " + retryValidationErr.Error())
			} else {
				a.console.Success("Повторный ответ прошёл проверку структуры.")
			}
		}
	}

	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolve invocation directory: %w", err)
	}
	path, err := output.Save(directory, a.now(), output.Metadata{
		Template: template.ID,
		Mode:     mode,
		Model:    model,
	}, response.Content)
	if err != nil {
		return fmt.Errorf("save generated response: %w", err)
	}

	a.console.Response(response.Content)
	a.console.Success("Ответ сохранён: " + path)
	a.logger.Debug("response generated", "mode", mode, "model", model, "template", template.ID, "path", path)
	return nil
}

// Doctor checks every external utility used by the application. When install
// is true it offers a platform-appropriate installer for missing tools.
func (a *App) Doctor(ctx context.Context, install bool) error {
	manager := a.dependencyManager()
	missing := false
	for _, tool := range []deps.Tool{deps.Ollama(), deps.FFmpeg()} {
		result := manager.Check(tool)
		if result.Found {
			a.console.Success(fmt.Sprintf("%s: найдено (%s)", tool.Name, strings.Join(result.Paths, ", ")))
			continue
		}
		missing = true
		a.console.Warn(fmt.Sprintf("%s: не найдено (%s)", tool.Name, strings.Join(result.Missing, ", ")))
		if install {
			if err := manager.Ensure(ctx, a.console, tool); err != nil {
				return err
			}
		}
	}
	if fontPath, err := video.FindFont(""); err != nil {
		missing = true
		a.console.Warn("Моноширинный шрифт: " + err.Error())
	} else {
		a.console.Success("Моноширинный шрифт: " + fontPath)
	}
	if missing && !install {
		a.console.Info("Для подтверждаемой установки доступных зависимостей запустите `terminal-bloger-helper doctor --install`.")
	}
	return nil
}

// Video runs one code-typing video workflow.
func (a *App) Video(ctx context.Context, options VideoOptions) error {
	if a.video == nil {
		a.video = video.NewService()
	}
	restoreLog, err := a.startVideoLog(options.LogFile)
	if err != nil {
		return err
	}
	defer restoreLog()
	if options.Debug {
		content, marshalErr := yaml.Marshal(options.Config)
		if marshalErr != nil {
			return fmt.Errorf("display video config: %w", marshalErr)
		}
		a.console.Info("Итоговая video-конфигурация:\n" + string(content))
	}
	switch options.Action {
	case VideoListThemes:
		a.console.Info("dark: фон редактора #1e1e1e, основной текст #d4d4d4")
		a.console.Info("light: фон редактора #ffffff, основной текст #001080")
		return nil
	case VideoListSizes:
		for _, value := range video.Resolutions() {
			a.console.Info(fmt.Sprintf("%s: %dx%d", value.Name, value.Width, value.Height))
		}
		return nil
	case VideoListFiles:
		files, err := video.Scan(options.Config)
		if err != nil {
			return err
		}
		for index, file := range files {
			a.console.Info(fmt.Sprintf("%d. %s  %s  %d строк  %d байт  %s", index+1, filepath.Base(file.Path), file.Language, file.Lines, file.Size, file.RelativePath))
		}
		a.console.Success(fmt.Sprintf("Найдено файлов: %d", len(files)))
		return nil
	case VideoInteractive:
		return a.videoInteractive(ctx, options.Config)
	}

	if err := a.ensureDependency(ctx, deps.FFmpeg()); err != nil {
		return err
	}
	if options.Action == VideoValidate {
		if err := a.video.Validate(options.Config, options.Path); err != nil {
			return err
		}
		fontPath, _ := video.FindFont(options.Config.Editor.FontPath)
		fileCount := 1
		if options.Path == "" {
			files, _ := video.Scan(options.Config)
			fileCount = len(files)
		}
		a.console.Success(fmt.Sprintf("Все проверки пройдены: FFmpeg готов, шрифт %s, исходников %d.", fontPath, fileCount))
		return nil
	}
	if options.Action == VideoRenderFile {
		result, err := a.video.RenderFile(ctx, options.Config, options.Path, a.videoReporter())
		if err != nil {
			return err
		}
		a.printVideoResult(result, options.Config)
		return nil
	}
	if options.Action == VideoRenderAll {
		results, err := a.video.RenderAll(ctx, options.Config, a.videoReporter())
		for _, result := range results {
			a.printVideoResult(result, options.Config)
		}
		if err != nil {
			return err
		}
		a.console.Success(fmt.Sprintf("Пакетный рендер завершён: %d файлов.", len(results)))
		return nil
	}
	return fmt.Errorf("unknown video action %q", options.Action)
}

func (a *App) videoInteractive(ctx context.Context, config video.Config) error {
	a.console.Info("Code Typing Animator — генератор видео печатания кода")
	input, err := a.askDefault(ctx, "Входная директория", "Каталог с файлами исходного кода", config.InputDir)
	if err != nil {
		return err
	}
	config.InputDir = input
	files, err := video.Scan(config)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no supported source files found in %s", config.InputDir)
	}
	a.console.Info(fmt.Sprintf("Найдено файлов: %d", len(files)))
	for index, file := range files {
		a.console.Info(fmt.Sprintf("%d. %-24s %-12s %5d строк  %8d байт  %s", index+1, filepath.Base(file.Path), file.Language, file.Lines, file.Size, file.RelativePath))
	}
	var selected []int
	for {
		value, askErr := a.askDefault(ctx, "Выбор файлов", "Допустимо: 1, 1,3,5, 1-5 или all", "all")
		if askErr != nil {
			return askErr
		}
		selected, err = video.ParseSelection(value, len(files))
		if err == nil {
			break
		}
		a.console.Warn(err.Error())
	}
	resolutionNames := make([]string, 0, len(video.Resolutions()))
	for _, resolution := range video.Resolutions() {
		resolutionNames = append(resolutionNames, resolution.Name)
	}
	config.Video.Resolution, err = a.console.Select(ctx, "Разрешение", resolutionNames, config.Video.Resolution)
	if err != nil {
		return err
	}
	config.Video.Width, config.Video.Height = nil, nil
	config.Editor.Theme, err = a.console.Select(ctx, "Тема", video.Themes(), config.Editor.Theme)
	if err != nil {
		return err
	}
	if config.Video.Duration, err = a.askFloat(ctx, "Общая длительность, секунд", config.Video.Duration); err != nil {
		return err
	}
	if config.Video.FPS, err = a.askFloat(ctx, "FPS", config.Video.FPS); err != nil {
		return err
	}
	if config.OutputDir, err = a.askDefault(ctx, "Выходная директория", "Дерево исходников будет сохранено", config.OutputDir); err != nil {
		return err
	}
	soundDefault := config.Audio.Path
	if !config.Audio.Enabled {
		soundDefault = "mute"
	}
	sound, err := a.askDefault(ctx, "Звук клавиатуры", "Путь к аудио, keyboard.mp3 для встроенного звука или mute", soundDefault)
	if err != nil {
		return err
	}
	if strings.EqualFold(sound, "mute") {
		config.Audio.Enabled = false
	} else {
		config.Audio.Enabled = true
		config.Audio.Path = sound
	}
	if err := config.Validate(); err != nil {
		return err
	}
	content, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	a.console.Info("Итоговая конфигурация:\n" + string(content))
	confirmed, err := a.console.Confirm(ctx, fmt.Sprintf("Запустить рендер %d файлов?", len(selected)), true)
	if err != nil {
		return err
	}
	if !confirmed {
		a.console.Info("Рендер отменён.")
		return nil
	}
	config.Overwrite, err = a.console.Confirm(ctx, "Перезаписывать существующие MOV?", config.Overwrite)
	if err != nil {
		return err
	}
	if err := a.ensureDependency(ctx, deps.FFmpeg()); err != nil {
		return err
	}
	reporter := a.videoReporter()
	var failures []string
	for _, index := range selected {
		result, renderErr := a.video.RenderFile(ctx, config, files[index].Path, reporter)
		if renderErr != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", files[index].RelativePath, renderErr))
			a.console.Warn(failures[len(failures)-1])
			if config.FailFast {
				break
			}
			continue
		}
		a.printVideoResult(result, config)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d file(s) failed", len(failures))
	}
	a.console.Success(fmt.Sprintf("Готово: обработано файлов %d.", len(selected)))
	return nil
}

func (a *App) videoReporter() func(video.Progress) {
	lastStage := ""
	lastPercent := -10
	lastSource := ""
	started := time.Now()
	return func(progress video.Progress) {
		if progress.Source != lastSource {
			lastSource = progress.Source
			lastStage = ""
			lastPercent = -10
			started = time.Now()
		}
		if progress.Stage != "" && progress.Stage != "Рендер кадров" && progress.Stage != lastStage {
			lastStage = progress.Stage
			prefix := filepath.Base(progress.Source)
			if progress.FileTotal > 0 {
				prefix = fmt.Sprintf("[%d/%d] %s", progress.FileIndex, progress.FileTotal, prefix)
			}
			a.console.Info(prefix + ": " + progress.Stage + "…")
		}
		if progress.Total > 0 {
			percent := progress.Frame * 100 / progress.Total
			if percent >= lastPercent+10 || progress.Frame == progress.Total {
				lastPercent = percent
				elapsed := time.Since(started)
				speed := float64(progress.Frame) / maxFloat(elapsed.Seconds(), .001)
				remaining := time.Duration(float64(progress.Total-progress.Frame) / maxFloat(speed, .001) * float64(time.Second))
				a.console.Info(fmt.Sprintf("%s: кадры %d/%d (%d%%), %.1f кадр/с, прошло %s, осталось ~%s", filepath.Base(progress.Source), progress.Frame, progress.Total, percent, speed, elapsed.Round(time.Second), remaining.Round(time.Second)))
			}
		}
	}
}

func (a *App) printVideoResult(result video.Result, config video.Config) {
	if result.Skipped {
		a.console.Info("Пропущен (уже существует): " + result.Output)
		return
	}
	width, height, _ := config.Dimensions()
	size := int64(0)
	if info, err := os.Stat(result.Output); err == nil {
		size = info.Size()
	}
	a.console.Success(fmt.Sprintf("Видео сохранено: %s | %dx%d | %.3g FPS | %.3g с | %d байт | обработка %s", result.Output, width, height, config.Video.FPS, config.Video.Duration, size, result.Elapsed.Round(time.Millisecond)))
}

func (a *App) askDefault(ctx context.Context, label, hint, defaultValue string) (string, error) {
	value, err := a.console.Ask(ctx, label, hint+"; Enter — "+defaultValue, false, false)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(value) == "" {
		return defaultValue, nil
	}
	return strings.TrimSpace(value), nil
}

func (a *App) askFloat(ctx context.Context, label string, defaultValue float64) (float64, error) {
	for {
		value, err := a.askDefault(ctx, label, "Положительное число", strconv.FormatFloat(defaultValue, 'f', -1, 64))
		if err != nil {
			return 0, err
		}
		parsed, parseErr := strconv.ParseFloat(value, 64)
		if parseErr == nil && parsed > 0 {
			return parsed, nil
		}
		a.console.Warn("Введите положительное число.")
	}
}

func (a *App) startVideoLog(path string) (func(), error) {
	if strings.TrimSpace(path) == "" {
		return func() {}, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open video log: %w", err)
	}
	restore := a.console.PushWriter(file)
	return func() { restore(); _ = file.Close() }, nil
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func (a *App) dependencyManager() *deps.Manager {
	if a.dependencies == nil {
		a.dependencies = deps.NewManager(os.Stdin, os.Stdout, os.Stderr)
	}
	return a.dependencies
}

func (a *App) ensureDependency(ctx context.Context, tool deps.Tool) error {
	return a.dependencyManager().Ensure(ctx, a.console, tool)
}

// ConfigPath returns the standard per-user configuration path.
func (a *App) ConfigPath(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("application context: %w", err)
	}
	return a.config.Path(), nil
}

// InitConfig creates a default config when it does not already exist.
func (a *App) InitConfig(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("application context: %w", err)
	}
	return a.config.Ensure()
}

// ConfigSummary returns a redacted configuration display.
func (a *App) ConfigSummary(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("application context: %w", err)
	}
	cfg, err := a.config.Load()
	if err != nil {
		return "", err
	}
	if config.CloudAPIKey(cfg) != "" {
		cfg.CloudRU.APIKey = "configured"
	}
	content, err := config.RedactedYAML(cfg)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("path: %s\n\n%s", a.config.Path(), content), nil
}

// SetupOnline securely collects and persists Cloud.ru settings.
func (a *App) SetupOnline(ctx context.Context, baseURL, model string) error {
	cfg, err := a.config.Load()
	if err != nil {
		return err
	}
	if strings.TrimSpace(baseURL) != "" {
		cfg.CloudRU.BaseURL = strings.TrimSpace(baseURL)
	}
	if strings.TrimSpace(model) != "" {
		cfg.CloudRU.Model = strings.TrimSpace(model)
	}

	key, err := a.console.ReadSecret(ctx, "Cloud.ru API key (Enter — сохранить текущий)")
	if err != nil {
		return err
	}
	if key != "" {
		cfg.CloudRU.APIKey = key
	}
	if config.CloudAPIKey(cfg) == "" {
		return fmt.Errorf("Cloud.ru API key is required")
	}
	if _, err := cloudru.New(a.httpClient, cfg.CloudRU.BaseURL, cfg.CloudRU.Model, config.CloudAPIKey(cfg)); err != nil {
		return fmt.Errorf("validate Cloud.ru settings: %w", err)
	}
	if err := a.config.Save(cfg); err != nil {
		return err
	}
	a.console.Success("Настройки online-режима сохранены в " + a.config.Path())
	return nil
}

// SetOllama persists local Ollama endpoint and context settings.
func (a *App) SetOllama(ctx context.Context, baseURL string, contextLength int) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("application context: %w", err)
	}
	if strings.TrimSpace(baseURL) == "" && contextLength == 0 {
		return fmt.Errorf("at least one Ollama setting is required")
	}
	if contextLength != 0 && contextLength < 2_048 {
		return fmt.Errorf("Ollama context length must be at least 2048")
	}
	cfg, err := a.config.Load()
	if err != nil {
		return err
	}
	if strings.TrimSpace(baseURL) != "" {
		cfg.Ollama.BaseURL = strings.TrimSpace(baseURL)
	}
	if contextLength != 0 {
		cfg.Ollama.ContextLength = contextLength
	}
	if _, err := ollama.New(a.httpClient, cfg.Ollama.BaseURL, cfg.Ollama.Model); err != nil {
		return fmt.Errorf("validate Ollama settings: %w", err)
	}
	if err := a.config.Save(cfg); err != nil {
		return err
	}
	a.console.Success("Настройки Ollama сохранены в " + a.config.Path())
	return nil
}

func (a *App) provider(ctx context.Context, cfg *config.Config, online bool) (llm.Provider, string, string, error) {
	if online {
		key := config.CloudAPIKey(*cfg)
		if key == "" {
			return nil, "", "", fmt.Errorf("online mode requires a Cloud.ru API key; run `terminal-bloger-helper config setup-online` or set CLOUD_API_KEY")
		}
		provider, err := cloudru.New(a.httpClient, cfg.CloudRU.BaseURL, cfg.CloudRU.Model, key)
		if err != nil {
			return nil, "", "", fmt.Errorf("configure Cloud.ru: %w", err)
		}
		return provider, "online", cfg.CloudRU.Model, nil
	}

	discovery, err := ollama.New(a.httpClient, cfg.Ollama.BaseURL, "")
	if err != nil {
		return nil, "", "", fmt.Errorf("configure Ollama: %w", err)
	}
	a.console.Info("Получаю список локальных моделей Ollama…")
	models, err := discovery.Models(ctx)
	if err != nil {
		return nil, "", "", err
	}
	models = ollama.GenerationModels(models)
	if len(models) == 0 {
		return nil, "", "", fmt.Errorf("Ollama has no installed models; install one with `ollama pull <model>`")
	}
	model, err := a.console.Select(ctx, "Выберите локальную модель", models, cfg.Ollama.Model)
	if err != nil {
		return nil, "", "", err
	}
	if model != cfg.Ollama.Model {
		cfg.Ollama.Model = model
		if err := a.config.Save(*cfg); err != nil {
			return nil, "", "", fmt.Errorf("save selected Ollama model: %w", err)
		}
	}
	if warning := modelSuitabilityWarning(model); warning != "" {
		a.console.Warn(warning)
	}
	provider, err := ollama.New(a.httpClient, cfg.Ollama.BaseURL, model)
	if err != nil {
		return nil, "", "", fmt.Errorf("configure Ollama: %w", err)
	}
	return provider, "offline", model, nil
}

func (a *App) selectTemplate(ctx context.Context) (prompts.Template, error) {
	catalog := prompts.Catalog()
	labels := make([]string, 0, len(catalog))
	for _, template := range catalog {
		labels = append(labels, template.Title+" — "+template.Description)
	}
	selected, err := a.console.Select(ctx, "Выберите сценарий", labels, "")
	if err != nil {
		return prompts.Template{}, err
	}
	for index, label := range labels {
		if selected == label {
			return catalog[index], nil
		}
	}
	return prompts.Template{}, fmt.Errorf("selected scenario was not found")
}

func (a *App) collectAnswers(ctx context.Context, template prompts.Template) ([]prompts.Answer, error) {
	answers := make([]prompts.Answer, 0, len(template.Questions))
	for _, question := range template.Questions {
		value, err := a.console.Ask(ctx, question.Label, question.Hint, question.Required, question.Multiline)
		if err != nil {
			return nil, err
		}
		answers = append(answers, prompts.Answer{Question: question, Value: value})
	}
	return answers, nil
}

func (a *App) researchMaterial(ctx context.Context, template prompts.Template, answers []prompts.Answer, enabled bool) string {
	values := make([]string, 0, len(answers))
	for _, answer := range answers {
		values = append(values, answer.Value)
	}
	links := research.ExtractURLs(values...)
	shouldSearch := template.NeedsWebSearch || (template.SearchWhenNoURLs && len(links) == 0)
	if !shouldSearch && len(links) == 0 {
		return ""
	}
	if !enabled {
		a.console.Warn("Веб-исследование отключено флагом --no-web.")
		return "Веб-доступ отключён пользователем. Не утверждай, что актуальные источники были проверены."
	}

	a.console.Info("Начинаю веб-исследование…")
	var queries []string
	if shouldSearch {
		queries = prompts.BuildResearchQueries(template, answers, a.now().Year())
	}
	report := a.research.Gather(ctx, queries, links, a.console.Info)
	return report.Material
}

func modelSuitabilityWarning(model string) string {
	model = strings.ToLower(model)
	var reasons []string
	if strings.Contains(model, "coder") || strings.Contains(model, "code") {
		reasons = append(reasons, "это специализированная coder-модель")
	}
	for _, size := range []string{"0.5b", "0.6b", "1b", "1.5b", "1.7b", "2b", "3b"} {
		if strings.Contains(model, size) {
			reasons = append(reasons, "у неё небольшой размер")
			break
		}
	}
	if len(reasons) == 0 {
		return ""
	}
	return "Предупреждение: " + strings.Join(reasons, " и ") + ". Для длинных русскоязычных сценариев и исследования лучше выбрать instruct-модель от 8B."
}
