package video

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestScanFiltersAndSortsSources(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{
		"b.py": "print('b')", "A.go": "package main", ".hidden/x.go": "package x", "swap.go.swp": "x", "note.txt": "x",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	config := Defaults()
	config.InputDir = root
	config.OutputDir = filepath.Join(root, "OUT")
	files, err := Scan(config)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if len(files) != 2 || files[0].RelativePath != "A.go" || files[1].RelativePath != "b.py" {
		t.Fatalf("Scan() = %+v", files)
	}
}

func TestReadTextRejectsBinary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary.go")
	if err := os.WriteFile(path, []byte{'a', 0, 'b'}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadText(path); err == nil {
		t.Fatal("ReadText() accepted binary file")
	}
}

func TestScanNonRecursiveIncludeExcludeAndOutputTree(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{
		"top.go": "package top", "top_test.go": "package top", "nested/child.go": "package nested", "OUT/generated.go": "package generated",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	config := Defaults()
	config.InputDir, config.OutputDir = root, filepath.Join(root, "OUT")
	config.Scan.Recursive = false
	config.Scan.Include = "*.go"
	config.Scan.Exclude = "*_test.go"
	files, err := Scan(config)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].RelativePath != "top.go" {
		t.Fatalf("filtered files = %+v", files)
	}
	output, err := OutputPath(config, filepath.Join(root, "nested", "child.go"))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "OUT", "nested", "child.mov")
	if output != want {
		t.Fatalf("OutputPath() = %q, want %q", output, want)
	}
}

func TestReadTextSupportsBOMAndWindows1251(t *testing.T) {
	directory := t.TempDir()
	bomPath := filepath.Join(directory, "bom.go")
	if err := os.WriteFile(bomPath, append([]byte{0xef, 0xbb, 0xbf}, []byte("package main")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, err := ReadText(bomPath); err != nil || text != "package main" {
		t.Fatalf("BOM text = %q, %v", text, err)
	}
	legacyPath := filepath.Join(directory, "legacy.py")
	encoded, err := charmap.Windows1251.NewEncoder().Bytes([]byte("# привет\nprint(1)"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := ReadText(legacyPath)
	if err != nil || !strings.Contains(text, "привет") {
		t.Fatalf("Windows-1251 text = %q, %v", text, err)
	}
}
