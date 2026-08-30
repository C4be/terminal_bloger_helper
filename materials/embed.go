// Package materials embeds the user-authored prompt templates into the binary.
package materials

import "embed"

// promptFiles contains every Markdown prompt in this directory.
//
//go:embed *.md
var promptFiles embed.FS

// ReadPrompt returns an embedded prompt template by file name.
func ReadPrompt(name string) (string, error) {
	content, err := promptFiles.ReadFile(name)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
