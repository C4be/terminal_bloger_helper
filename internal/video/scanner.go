package video

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

var languagesByExtension = map[string]string{
	".py": "Python", ".pyw": "Python",
	".js": "JavaScript", ".jsx": "JavaScript",
	".ts": "TypeScript", ".tsx": "TypeScript",
	".java": "Java", ".kt": "Kotlin", ".kts": "Kotlin",
	".c": "C", ".h": "C", ".cpp": "C++", ".cc": "C++", ".hpp": "C++",
	".cs": "C#", ".go": "Go", ".rs": "Rust", ".sql": "SQL",
	".html": "HTML", ".htm": "HTML", ".css": "CSS",
	".json": "JSON", ".yaml": "YAML", ".yml": "YAML",
	".sh": "Bash", ".bash": "Bash", ".php": "PHP", ".rb": "Ruby",
	".swift": "Swift", ".dart": "Dart", ".md": "Markdown", ".markdown": "Markdown",
}

// SourceFile describes one renderable source discovered during scanning.
type SourceFile struct {
	Path         string
	RelativePath string
	Language     string
	Size         int64
	Lines        int
}

// Scan finds supported source files under Config.InputDir.
func Scan(config Config) ([]SourceFile, error) {
	input, err := filepath.Abs(config.InputDir)
	if err != nil {
		return nil, fmt.Errorf("resolve input directory: %w", err)
	}
	info, err := os.Stat(input)
	if err != nil {
		return nil, fmt.Errorf("inspect input directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("input path is not a directory: %s", input)
	}
	output, err := filepath.Abs(config.OutputDir)
	if err != nil {
		return nil, fmt.Errorf("resolve output directory: %w", err)
	}
	maxSize := int64(config.Scan.MaxFileSizeMB * 1024 * 1024)
	var files []SourceFile

	walkErr := filepath.WalkDir(input, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		relative, err := filepath.Rel(input, path)
		if err != nil {
			return nil
		}
		if relative == "." {
			return nil
		}
		posixRelative := filepath.ToSlash(relative)
		if entry.IsDir() {
			if path == output || hasHiddenComponent(posixRelative) || (!config.Scan.Recursive && strings.Contains(posixRelative, "/")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || hasHiddenComponent(posixRelative) || isTemporaryName(entry.Name()) {
			return nil
		}
		if !config.Scan.Recursive && strings.Contains(posixRelative, "/") {
			return nil
		}
		language, supported := LanguageForPath(path)
		if !supported || !matchesGlob(config.Scan.Include, posixRelative, true) || matchesGlob(config.Scan.Exclude, posixRelative, false) {
			return nil
		}
		info, err := entry.Info()
		if err != nil || info.Size() > maxSize {
			return nil
		}
		content, err := ReadText(path)
		if err != nil {
			return nil
		}
		files = append(files, SourceFile{
			Path: path, RelativePath: posixRelative, Language: language,
			Size: info.Size(), Lines: strings.Count(content, "\n") + 1,
		})
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("scan input directory: %w", walkErr)
	}
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].RelativePath) < strings.ToLower(files[j].RelativePath)
	})
	return files, nil
}

// ReadText safely reads a source file without modifying it.
func ReadText(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read source %s: %w", path, err)
	}
	probe := content
	if len(probe) > 8192 {
		probe = probe[:8192]
	}
	if bytes.IndexByte(probe, 0) >= 0 {
		return "", fmt.Errorf("source is binary (NUL byte found): %s", path)
	}
	content = bytes.TrimPrefix(content, []byte{0xef, 0xbb, 0xbf})
	if utf8.Valid(content) {
		return normalizeNewlines(string(content)), nil
	}

	// Windows-1251 is common in Russian code comments; Windows-1252 covers
	// common Western legacy files. Pick the decoding with fewer control runes.
	decodings := []*charmap.Charmap{charmap.Windows1251, charmap.Windows1252}
	bestScore := -1
	var best string
	for _, encoding := range decodings {
		decoded, err := encoding.NewDecoder().Bytes(content)
		if err != nil || !utf8.Valid(decoded) {
			continue
		}
		text := string(decoded)
		score := textQuality(text)
		if score > bestScore {
			bestScore, best = score, text
		}
	}
	if bestScore < 0 {
		return "", fmt.Errorf("source encoding could not be recognized: %s", path)
	}
	return normalizeNewlines(best), nil
}

// LanguageForPath returns a Chroma-compatible language name.
func LanguageForPath(path string) (string, bool) {
	language, ok := languagesByExtension[strings.ToLower(filepath.Ext(path))]
	return language, ok
}

// SupportedExtensions returns all batch-rendered extensions.
func SupportedExtensions() []string {
	values := make([]string, 0, len(languagesByExtension))
	for extension := range languagesByExtension {
		values = append(values, extension)
	}
	sort.Strings(values)
	return values
}

// OutputPath maps a source to the configured output tree with a .mov suffix.
func OutputPath(config Config, sourcePath string) (string, error) {
	input, err := filepath.Abs(config.InputDir)
	if err != nil {
		return "", err
	}
	source, err := filepath.Abs(sourcePath)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(input, source)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		relative = filepath.Base(source)
	}
	extension := filepath.Ext(relative)
	relative = strings.TrimSuffix(relative, extension) + ".mov"
	return filepath.Join(config.OutputDir, relative), nil
}

func hasHiddenComponent(path string) bool {
	for _, component := range strings.Split(path, "/") {
		if strings.HasPrefix(component, ".") {
			return true
		}
	}
	return false
}

func isTemporaryName(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, "~") || strings.HasSuffix(lower, ".swp") || strings.HasSuffix(lower, ".tmp")
}

func matchesGlob(pattern, path string, emptyResult bool) bool {
	if strings.TrimSpace(pattern) == "" {
		return emptyResult
	}
	matched, err := filepath.Match(filepath.ToSlash(pattern), path)
	return err == nil && matched
}

func textQuality(text string) int {
	score := 0
	for _, character := range text {
		if unicode.IsControl(character) && character != '\n' && character != '\r' && character != '\t' {
			score -= 10
		} else if unicode.IsLetter(character) || unicode.IsDigit(character) || unicode.IsSpace(character) {
			score++
		}
	}
	return score
}

func normalizeNewlines(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
}
