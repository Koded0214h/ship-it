package ui

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ErrAborted is returned when the user stops waiting for a clean shutdown.
var ErrAborted = errors.New("stopped before the current step could finish")

// Progress shows a list of steps running one after another. Finished steps
// scroll up as ordinary lines; the current one stays live below them with the
// end of its output.
type Progress struct {
	Title  string
	Steps  int
	Cancel func() // asks the work to stop, on the first ctrl+c

	send func(tea.Msg)
	mu   sync.Mutex
	part string // an unfinished line of output
}

type (
	stepMsg    string
	outputMsg  []string
	noticeMsg  string
	doneMsg    struct{ err error }
	abortMsg   struct{}
	tickMsg    struct{}
	printedMsg struct{}
)

// Step finishes the current step and starts the next.
func (p *Progress) Step(name string) {
	p.flush()
	p.send(stepMsg(name))
}

// Notice keeps a line under the current step after it finishes.
func (p *Progress) Notice(s string) { p.send(noticeMsg(cleanLine(s))) }

// Write takes the current step's raw output.
func (p *Progress) Write(b []byte) (int, error) {
	p.mu.Lock()
	lines := strings.Split(p.part+strings.ReplaceAll(string(b), "\r", "\n"), "\n")
	p.part = lines[len(lines)-1]
	p.mu.Unlock()
	p.output(lines[:len(lines)-1])
	return len(b), nil
}

func (p *Progress) flush() {
	p.mu.Lock()
	last := p.part
	p.part = ""
	p.mu.Unlock()
	p.output([]string{last})
}

func (p *Progress) output(lines []string) {
	var clean outputMsg
	for _, line := range lines {
		if line = cleanLine(line); line != "" {
			clean = append(clean, line)
		}
	}
	if len(clean) > 0 {
		p.send(clean)
	}
}

// Run shows the view until work returns, and passes on its error.
func (p *Progress) Run(work func() error) error {
	lipgloss.HasDarkBackground() // ask the terminal before the view owns its input
	program := tea.NewProgram(newProgressModel(p.Title, p.Steps, p.Cancel), tea.WithoutSignalHandler())
	p.send = program.Send

	// Restore the terminal before a polite kill ends the process.
	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM)
	defer signal.Stop(term)
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-term:
			program.Send(abortMsg{})
		case <-finished:
		}
	}()

	go func() {
		err := work()
		p.flush()
		program.Send(doneMsg{err})
	}()
	final, err := program.Run()
	if err != nil {
		if p.Cancel != nil {
			p.Cancel()
		}
		return err
	}
	return final.(progressModel).err
}

const (
	keptOutput   = 400
	shortOutput  = 5
	errorOutput  = 30
	tickInterval = 100 * time.Millisecond
)

type progressModel struct {
	title         string
	steps         int
	cancel        func()
	width, height int

	number    int // 1-based number of the current step
	current   string
	started   time.Time
	output    []string
	notices   []string
	expanded  bool
	frame     int
	stopping  bool
	printing  bool     // a print is on its way to the terminal
	queue     []string // finished steps waiting to be printed
	finishing bool
	err       error
}

func newProgressModel(title string, steps int, cancel func()) progressModel {
	return progressModel{title: title, steps: steps, cancel: cancel, width: 80, height: 24}
}

func tick() tea.Cmd {
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m progressModel) Init() tea.Cmd { return tick() }

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		m.frame++
		return m, tick()
	case stepMsg:
		m.record(nil)
		m.number++
		m.current, m.started = string(msg), time.Now()
		m.output, m.notices = nil, nil
		return m.print()
	case printedMsg:
		m.printing = false
		return m.print()
	case outputMsg:
		m.output = append(m.output, msg...)
		if extra := len(m.output) - keptOutput; extra > 0 {
			m.output = append([]string(nil), m.output[extra:]...)
		}
	case noticeMsg:
		m.notices = append(m.notices, string(msg))
	case doneMsg:
		m.record(msg.err)
		m.err, m.finishing = msg.err, true
		return m.print()
	case abortMsg:
		return m.abort()
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+o":
			m.expanded = !m.expanded
		case "ctrl+c":
			if m.stopping {
				return m.abort()
			}
			m.stopping = true
			if m.cancel != nil {
				m.cancel()
			}
		}
	}
	return m, nil
}

func (m progressModel) abort() (tea.Model, tea.Cmd) {
	if m.cancel != nil {
		m.cancel()
	}
	m.err, m.finishing = ErrAborted, true
	return m, tea.Quit
}

// print sends finished steps to the scrollback one batch at a time. Bubble Tea
// runs commands concurrently, so separate prints could land out of order.
func (m progressModel) print() (tea.Model, tea.Cmd) {
	switch {
	case m.printing:
		return m, nil
	case len(m.queue) > 0:
		text := strings.Join(m.queue, "\n")
		m.queue, m.printing = nil, true
		return m, tea.Sequence(tea.Println(text), func() tea.Msg { return printedMsg{} })
	case m.finishing:
		return m, tea.Quit
	}
	return m, nil
}

// record queues the permanent record of the current step.
func (m *progressModel) record(err error) {
	if m.current == "" {
		return
	}
	lines := []string{fmt.Sprintf("  %s %s%s", Check(err == nil), m.current,
		MutedStyle.Render("  "+Elapsed(time.Since(m.started))))}
	for _, n := range m.notices {
		lines = append(lines, indent(Detail(MutedStyle.Render(m.wrap(n))), "  "))
	}
	if err != nil {
		// The output was folded away while it ran; bring back the part that matters.
		if out := tail(m.output, errorOutput); len(out) > 0 {
			lines = append(lines, "", indent(MutedStyle.Render(m.wrap(strings.Join(out, "\n"))), "    "))
		}
		lines = append(lines, "", indent(ErrorStyle.Render(m.wrap(Sanitize(ansi.Strip(err.Error())))), "    "))
	}
	m.queue = append(m.queue, strings.Join(lines, "\n"))
}

func (m progressModel) wrap(s string) string { return ansi.Wrap(s, max(m.width-10, 20), "") }

func (m progressModel) View() string {
	if m.finishing {
		return ""
	}
	scene := hasColor() && m.width >= 44 && m.height >= 18

	var b strings.Builder
	if m.current != "" {
		fmt.Fprintf(&b, "  %s %s%s\n", swellFrame(m.frame), BoldStyle.Render(m.current),
			MutedStyle.Render("  "+Elapsed(time.Since(m.started))))
	}
	room := m.height - 6 - 2*len(m.notices)
	if scene {
		room -= sceneHeight/2 + 1
	}
	show := shortOutput
	if m.expanded {
		show = room
	}
	lines := append([]string(nil), m.notices...)
	lines = append(lines, tail(m.output, min(show, max(room, 0)))...)
	for i := range lines {
		lines[i] = MutedStyle.Render(ansi.Truncate(lines[i], max(m.width-9, 10), "…"))
	}
	if len(lines) > 0 {
		b.WriteString(indent(Detail(strings.Join(lines, "\n")), "  ") + "\n")
	}
	b.WriteString("\n")
	if scene {
		progress := float64(max(m.number-1, 0)) / float64(max(m.steps, 1))
		mood := Idle
		if m.frame%34 < 2 {
			mood = Blink
		}
		b.WriteString(indent(Voyage(min(m.width-4, 72), progress, mood, m.frame), "  ") + "\n\n")
	}
	b.WriteString("  " + ansi.Truncate(m.footer(), max(m.width-3, 10), "…"))
	return b.String()
}

func (m progressModel) footer() string {
	if m.stopping {
		return WarningStyle.Render("Stopping…") + MutedStyle.Render("  press ctrl+c again to leave now")
	}
	s := BoldStyle.Render(m.title)
	if m.number > 0 {
		s += MutedStyle.Render(fmt.Sprintf(" · step %d of %d", m.number, m.steps))
	}
	more := "more"
	if m.expanded {
		more = "less"
	}
	return s + MutedStyle.Render(" · ctrl+o "+more+" output · ctrl+c stop")
}

func tail(lines []string, n int) []string {
	return lines[max(len(lines)-max(n, 0), 0):]
}
