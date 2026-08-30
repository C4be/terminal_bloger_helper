// Package assets embeds runtime media shipped with the application.
package assets

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed keyboard.mp3
var keyboardSound []byte

// MaterializeKeyboardSound writes the embedded keyboard recording to a
// temporary file suitable for FFmpeg. The returned cleanup must be called.
func MaterializeKeyboardSound() (string, func(), error) {
	directory, err := os.MkdirTemp("", "terminal-bloger-helper-audio-*")
	if err != nil {
		return "", nil, fmt.Errorf("create audio temp directory: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(directory) }
	path := filepath.Join(directory, "keyboard.mp3")
	if err := os.WriteFile(path, keyboardSound, 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write embedded keyboard sound: %w", err)
	}
	return path, cleanup, nil
}
