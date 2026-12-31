package ui

import (
	"os"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"
)

var (
	// Brand is a darker cut of #ff541f, which glares as text on a terminal.
	Brand   = lipgloss.AdaptiveColor{Light: "#b5330a", Dark: "#db4312"}
	Sea     = lipgloss.AdaptiveColor{Light: "#2468a8", Dark: "#5aa9e6"}
	Success = lipgloss.AdaptiveColor{Light: "#15803d", Dark: "#22c55e"}
	Warning = lipgloss.AdaptiveColor{Light: "#a16207", Dark: "#f59e0b"}
	Error   = lipgloss.AdaptiveColor{Light: "#b91c1c", Dark: "#ef4444"}
	Muted   = lipgloss.AdaptiveColor{Light: "#6b6560", Dark: "#8d8782"}
	Faint   = lipgloss.AdaptiveColor{Light: "#cfc8c2", Dark: "#4a4541"}

	BrandStyle   = lipgloss.NewStyle().Foreground(Brand).Bold(true)
	SeaStyle     = lipgloss.NewStyle().Foreground(Sea)
	SuccessStyle = lipgloss.NewStyle().Foreground(Success)
	ErrorStyle   = lipgloss.NewStyle().Foreground(Error)
	WarningStyle = lipgloss.NewStyle().Foreground(Warning)
	MutedStyle   = lipgloss.NewStyle().Foreground(Muted)
	FaintStyle   = lipgloss.NewStyle().Foreground(Faint)
	BoldStyle    = lipgloss.NewStyle().Bold(true)
)

// Check is a pass or fail mark. It is a function because rendering an adaptive
// color can query the terminal, which must not happen while the program loads.
func Check(ok bool) string {
	if ok {
		return SuccessStyle.Render("✓")
	}
	return ErrorStyle.Render("✗")
}

// Arrow marks a step that is starting.
func Arrow() string { return BrandStyle.Render("→") }

// Interactive reports whether a person is at a terminal that can animate. When
// it is false, output is plain lines suited to pipes, CI and log files.
func Interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb"
}

// hasColor is false under NO_COLOR, where the freighter would be unreadable blocks.
func hasColor() bool { return lipgloss.ColorProfile() != termenv.Ascii }

// Width is the usable terminal width.
func Width() int {
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		return w
	}
	return 80
}

// Sanitize removes control characters so generated or remote text cannot drive
// the terminal (for example, to hide lines of a file under review).
func Sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s)
}

// cleanLine makes one line of remote output safe to show in a live view.
func cleanLine(s string) string {
	return strings.TrimRight(strings.ReplaceAll(Sanitize(ansi.Strip(s)), "\t", "    "), " ")
}

// indent prefixes every line of a block.
func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
