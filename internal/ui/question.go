package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Question is a yes or no question. Yes and No say what each answer does, so
// the choice reads without going back to the title.
type Question struct {
	Title       string
	Description string
	Yes, No     string
	Default     bool // the answer enter gives when nothing was moved
}

// Ask shows the question and leaves the answer on screen. It returns
// huh.ErrUserAborted, like the other prompts, when the user presses ctrl+c.
func Ask(q Question) (bool, error) {
	resume := pauseSpinner()
	defer resume()
	lipgloss.HasDarkBackground() // ask the terminal before the prompt owns its input
	final, err := tea.NewProgram(questionModel{Question: q, yes: q.Default, width: Width()}).Run()
	if err != nil {
		return false, err
	}
	m := final.(questionModel)
	if !m.answered {
		return false, huh.ErrUserAborted
	}
	return m.yes, nil
}

type questionModel struct {
	Question
	yes      bool
	answered bool
	closed   bool
	width    int
}

func (m questionModel) Init() tea.Cmd { return nil }

func (m questionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "down", "left", "right", "tab", "shift+tab", "j", "k", "h", "l":
			m.yes = !m.yes
		case "y", "Y":
			m.yes, m.answered = true, true
		case "n", "N":
			m.yes, m.answered = false, true
		case "enter":
			m.answered = true
		case "ctrl+c", "esc":
			m.closed = true
		}
	}
	if m.answered || m.closed {
		return m, tea.Quit
	}
	return m, nil
}

func (m questionModel) View() string {
	if m.closed {
		return ""
	}
	answer := m.No
	if m.yes {
		answer = m.Yes
	}
	if m.answered {
		return ansi.Truncate(BrandStyle.Render("❯ ")+m.Title+MutedStyle.Render("  "+answer), max(m.width-1, 10), "…") + "\n"
	}

	labels := max(lipgloss.Width(m.Yes), lipgloss.Width(m.No))
	option := func(yes bool, label, key string) string {
		gap := strings.Repeat(" ", labels-lipgloss.Width(label)+3)
		if m.yes == yes {
			return BrandStyle.Render("❯ "+label) + MutedStyle.Render(gap+key)
		}
		return "  " + label + MutedStyle.Render(gap+key)
	}
	body := BoldStyle.Render(m.Title) + "\n" + MutedStyle.Render(m.Description) + "\n\n" +
		option(true, m.Yes, "y") + "\n" + option(false, m.No, "n")
	bar := lipgloss.NewStyle().Border(lipgloss.RoundedBorder(), false, false, false, true).
		BorderForeground(Brand).PaddingLeft(1).Width(max(m.width-2, 20))
	return bar.Render(body) + "\n\n" + "↑/↓" + MutedStyle.Render(" choose • ") + "enter" +
		MutedStyle.Render(" confirm • ") + "y/n" + MutedStyle.Render(" answer directly")
}
