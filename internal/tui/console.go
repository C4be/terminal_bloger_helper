package tui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	labelStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	successStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
)

// Console provides a small, testable terminal wizard with Charm styling.
type Console struct {
	input  io.Reader
	reader *bufio.Reader
	output io.Writer
}

// PushWriter duplicates subsequent output to writer until the returned
// restore function is called.
func (c *Console) PushWriter(writer io.Writer) func() {
	previous := c.output
	c.output = io.MultiWriter(previous, writer)
	return func() { c.output = previous }
}

// NewConsole creates a console over the supplied streams.
func NewConsole(input io.Reader, output io.Writer) *Console {
	return &Console{input: input, reader: bufio.NewReader(input), output: output}
}

// Header prints the current application mode and model.
func (c *Console) Header(mode, model string) {
	fmt.Fprintln(c.output, titleStyle.Render("terminal-bloger-helper"))
	fmt.Fprintf(c.output, "%s %s  %s %s\n\n", mutedStyle.Render("режим:"), mode, mutedStyle.Render("модель:"), model)
}

// Info prints a neutral status line.
func (c *Console) Info(message string) {
	fmt.Fprintln(c.output, mutedStyle.Render(message))
}

// Warn prints a warning line.
func (c *Console) Warn(message string) {
	fmt.Fprintln(c.output, warningStyle.Render(message))
}

// Success prints a success line.
func (c *Console) Success(message string) {
	fmt.Fprintln(c.output, successStyle.Render(message))
}

// Confirm asks a yes/no question. Pressing Enter accepts defaultValue.
func (c *Console) Confirm(ctx context.Context, label string, defaultValue bool) (bool, error) {
	defaultLabel := "y/N"
	if defaultValue {
		defaultLabel = "Y/n"
	}
	for {
		fmt.Fprintf(c.output, "%s [%s]: ", labelStyle.Render(label), defaultLabel)
		value, err := c.readLine(ctx)
		if err != nil {
			return false, err
		}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "":
			return defaultValue, nil
		case "y", "yes", "д", "да":
			return true, nil
		case "n", "no", "н", "нет":
			return false, nil
		default:
			c.Warn("Введите y/yes или n/no.")
		}
	}
}

// Select asks the user to choose one option by number. Pressing Enter selects
// preferred when it is present, otherwise the first option.
func (c *Console) Select(ctx context.Context, label string, options []string, preferred string) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no options available for %s", label)
	}

	defaultIndex := 0
	for index, option := range options {
		if option == preferred {
			defaultIndex = index
			break
		}
	}

	fmt.Fprintln(c.output, labelStyle.Render(label))
	for index, option := range options {
		marker := " "
		if index == defaultIndex {
			marker = "*"
		}
		fmt.Fprintf(c.output, "  %s %d. %s\n", marker, index+1, option)
	}

	for {
		fmt.Fprintf(c.output, "Выбор [%d]: ", defaultIndex+1)
		value, err := c.readLine(ctx)
		if err != nil {
			return "", err
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return options[defaultIndex], nil
		}

		choice, err := strconv.Atoi(value)
		if err == nil && choice >= 1 && choice <= len(options) {
			return options[choice-1], nil
		}
		c.Warn(fmt.Sprintf("Введите число от 1 до %d.", len(options)))
	}
}

// Ask collects one answer. Multiline input ends with a line containing only a
// period, which makes pasted code and source lists possible.
func (c *Console) Ask(ctx context.Context, label, hint string, required, multiline bool) (string, error) {
	for {
		fmt.Fprintln(c.output, "\n"+labelStyle.Render(label))
		if hint != "" {
			fmt.Fprintln(c.output, mutedStyle.Render(hint))
		}

		var value string
		var err error
		if multiline {
			fmt.Fprintln(c.output, mutedStyle.Render("Введите несколько строк; завершите отдельной строкой с точкой (.)"))
			value, err = c.readMultiline(ctx)
		} else {
			fmt.Fprint(c.output, "> ")
			value, err = c.readLine(ctx)
		}
		if err != nil {
			return "", err
		}
		value = strings.TrimSpace(value)
		if value != "" || !required {
			return value, nil
		}
		c.Warn("Это поле обязательно.")
	}
}

// ReadSecret reads a key without echo when stdin is a terminal.
func (c *Console) ReadSecret(ctx context.Context, label string) (string, error) {
	fmt.Fprint(c.output, labelStyle.Render(label)+": ")
	if file, ok := c.input.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		type result struct {
			value []byte
			err   error
		}
		resultChannel := make(chan result, 1)
		go func() {
			value, err := term.ReadPassword(int(file.Fd()))
			resultChannel <- result{value: value, err: err}
		}()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case read := <-resultChannel:
			fmt.Fprintln(c.output)
			if read.err != nil {
				return "", fmt.Errorf("read secret: %w", read.err)
			}
			return strings.TrimSpace(string(read.value)), nil
		}
	}

	value, err := c.readLine(ctx)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

// Response prints generated Markdown as terminal text.
func (c *Console) Response(content string) {
	fmt.Fprintln(c.output, "\n"+titleStyle.Render("Ответ модели"))
	fmt.Fprintln(c.output, content)
}

func (c *Console) readMultiline(ctx context.Context) (string, error) {
	var lines []string
	for {
		line, err := c.readLine(ctx)
		if err != nil {
			if errors.Is(err, io.EOF) && len(lines) > 0 {
				break
			}
			return "", err
		}
		if strings.TrimSpace(line) == "." {
			break
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func (c *Console) readLine(ctx context.Context) (string, error) {
	type result struct {
		value string
		err   error
	}
	resultChannel := make(chan result, 1)
	go func() {
		value, err := c.reader.ReadString('\n')
		if errors.Is(err, io.EOF) && value != "" {
			err = nil
		}
		resultChannel <- result{value: strings.TrimRight(value, "\r\n"), err: err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case read := <-resultChannel:
		return read.value, read.err
	}
}
