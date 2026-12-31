package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Heading starts a section of output.
func Heading(title, note string) string {
	s := BrandStyle.Render("●") + " " + BoldStyle.Render(title)
	if note != "" {
		s += MutedStyle.Render("  " + note)
	}
	return s
}

// Detail is a line that belongs to the one above it.
func Detail(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lead := "    "
		if i == 0 {
			lead = "  └ "
		}
		lines[i] = MutedStyle.Render(lead) + lines[i]
	}
	return strings.Join(lines, "\n")
}

// Wrap breaks long text to fit the terminal beside an indent.
// Piped output is left alone.
func Wrap(s string) string {
	if !Interactive() {
		return s
	}
	s = strings.TrimSpace(strings.ReplaceAll(s, "\t", "    "))
	return ansi.Wrap(s, max(Width()-10, 20), "")
}

// Rows lines up labels and values.
func Rows(pairs ...[2]string) string {
	width := 0
	for _, p := range pairs {
		width = max(width, lipgloss.Width(p[0]))
	}
	lines := make([]string, len(pairs))
	for i, p := range pairs {
		lines[i] = MutedStyle.Render(p[0]+strings.Repeat(" ", width-lipgloss.Width(p[0]))) + "  " + p[1]
	}
	return strings.Join(lines, "\n")
}

// File shows a generated file with line numbers. The text itself is never cut
// or reflowed: this is what the user reviews before a deploy.
func File(name, note, content string) string {
	lines := strings.Split(strings.TrimRight(Sanitize(content), "\n"), "\n")
	digits := len(fmt.Sprint(len(lines)))
	var b strings.Builder
	b.WriteString(Heading(name, note))
	for i, line := range lines {
		fmt.Fprintf(&b, "\n  %s  %s", FaintStyle.Render(fmt.Sprintf("%*d", digits, i+1)), highlight(line))
	}
	return b.String()
}

var (
	yamlKey     = regexp.MustCompile(`^(\s*(?:- )?)([A-Za-z_][\w.-]*)(:(?:\s.*)?)$`)
	instruction = regexp.MustCompile(`^(\s*)([A-Z]{2,}|[a-z_]+)(\s.*)$`)
)

// highlight tints comments and the leading word of a Dockerfile, YAML or nginx
// line. It only adds color; the characters stay the same.
func highlight(line string) string {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return MutedStyle.Render(line)
	}
	for _, re := range []*regexp.Regexp{yamlKey, instruction} {
		if m := re.FindStringSubmatch(line); m != nil {
			return m[1] + SeaStyle.Render(m[2]) + m[3]
		}
	}
	return line
}

// Welcome is the screen shown by a bare "ship".
type Welcome struct {
	Version string
	Dir     string
	Status  string      // what Ship knows about this project
	Next    [2]string   // the command to run next, and why
	Tips    [][2]string // other commands
}

func (w Welcome) Render(width int) string {
	width = min(width-2, 92)
	const leftWidth = 36

	left := []string{BoldStyle.Render("Your app, on a server you own."), ""}
	if hasColor() {
		left = append(left, Freighter(Arrived), "")
	}
	left = append(left, MutedStyle.Render(ansi.TruncateLeft(w.Dir, max(0, lipgloss.Width(w.Dir)-leftWidth+4), "…")), w.Status)

	right := BrandStyle.Render("Next") + "\n" +
		BoldStyle.Render(w.Next[0]) + "\n" + MutedStyle.Render(w.Next[1]) + "\n\n" +
		BrandStyle.Render("Commands") + "\n" + commandList(w.Tips)

	center := lipgloss.NewStyle().Align(lipgloss.Center)
	var body string
	if width >= 78 {
		leftBlock := center.Width(leftWidth).Render(strings.Join(left, "\n"))
		height := max(lipgloss.Height(leftBlock), lipgloss.Height(right))
		rule := FaintStyle.Render(strings.TrimSuffix(strings.Repeat("│\n", height), "\n"))
		body = lipgloss.JoinHorizontal(lipgloss.Top, leftBlock, " ", rule, "  ", right)
	} else {
		body = center.Width(max(width-4, 24)).Render(strings.Join(left, "\n")) + "\n\n" + right
	}
	return titledBox("Ship "+w.Version, body, width)
}

func commandList(tips [][2]string) string {
	width := 0
	for _, t := range tips {
		width = max(width, len(t[0]))
	}
	lines := make([]string, len(tips))
	for i, t := range tips {
		lines[i] = fmt.Sprintf("%-*s", width, t[0]) + MutedStyle.Render("  "+t[1])
	}
	return strings.Join(lines, "\n")
}

// titledBox draws a rounded box with its title set into the top edge.
func titledBox(title, body string, width int) string {
	edge := lipgloss.NewStyle().Foreground(Brand)
	inner := max(width-2, lipgloss.Width(body)+2)
	fill := max(inner-lipgloss.Width(title)-3, 0)

	lines := []string{edge.Render("╭─ ") + BrandStyle.Render(title) + edge.Render(" "+strings.Repeat("─", fill)+"╮")}
	for _, line := range strings.Split("\n"+body+"\n", "\n") {
		pad := max(inner-lipgloss.Width(line)-1, 0)
		lines = append(lines, edge.Render("│")+" "+line+strings.Repeat(" ", pad)+edge.Render("│"))
	}
	return strings.Join(append(lines, edge.Render("╰"+strings.Repeat("─", inner)+"╯")), "\n")
}

// BesideShip puts text next to the freighter, or alone when color is off.
func BesideShip(state State, text string) string {
	if !hasColor() || Width() < 80 {
		return indent(text, "  ")
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, indent(Freighter(state), "  "), "   ", text)
}
