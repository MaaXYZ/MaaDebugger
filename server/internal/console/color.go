package console

import (
	"fmt"
	"io"
	"os"
	"sync/atomic"

	"github.com/mattn/go-colorable"
	"github.com/mattn/go-isatty"
)

// ANSI color codes
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Italic  = "\033[3m"
	Underln = "\033[4m"

	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
)

// enabled controls whether ANSI escape codes are emitted.
var enabled atomic.Bool

func init() {
	enabled.Store(detect(os.Stdout))
}

func detect(w *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if v := os.Getenv("FORCE_COLOR"); v != "" && v != "0" {
		return true
	}
	if v := os.Getenv("CLICOLOR_FORCE"); v != "" && v != "0" {
		return true
	}
	if os.Getenv("TERM") == "dumb" || os.Getenv("CLICOLOR") == "0" {
		return false
	}
	if w == nil {
		return false
	}
	return isatty.IsTerminal(w.Fd()) || isatty.IsCygwinTerminal(w.Fd())
}

// SetEnabled enables or disables ANSI output.
func SetEnabled(v bool) {
	enabled.Store(v)
}

// Enabled reports whether ANSI output is enabled.
func Enabled() bool {
	return enabled.Load()
}

// Stdout is a colorable stdout writer for Windows compatibility.
var Stdout io.Writer = colorable.NewColorableStdout()

// Stderr is a colorable stderr writer for Windows compatibility.
var Stderr io.Writer = colorable.NewColorableStderr()

// Styled wraps text with the given ANSI style when ANSI output is enabled.
func Styled(style, text string) string {
	if style == "" || !enabled.Load() {
		return text
	}
	return style + text + Reset
}

// Infof prints an info-styled message (blue).
func Infof(format string, a ...any) {
	fmt.Fprintln(Stdout, Styled(Blue, fmt.Sprintf(format, a...)))
}

// Successf prints a success-styled message (green).
func Successf(format string, a ...any) {
	fmt.Fprintln(Stdout, Styled(Green, fmt.Sprintf(format, a...)))
}

// Warnf prints a warning-styled message (yellow).
func Warnf(format string, a ...any) {
	fmt.Fprintln(Stdout, Styled(Yellow, fmt.Sprintf(format, a...)))
}

// Errorf prints an error-styled message (red) to stderr.
func Errorf(format string, a ...any) {
	fmt.Fprintln(Stderr, Styled(Red, fmt.Sprintf(format, a...)))
}

// ColorableStdout returns the colorable stdout writer (for use with zerolog ConsoleWriter).
func ColorableStdout() io.Writer {
	return Stdout
}
