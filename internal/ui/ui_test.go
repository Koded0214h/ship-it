package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func withColor(t *testing.T) {
	t.Helper()
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
}

func TestSpritesAreRectangular(t *testing.T) {
	for _, sprite := range [][]string{hull, dock} {
		for _, row := range sprite {
			if len(row) != len(sprite[0]) {
				t.Errorf("row %q is %d wide, want %d", row, len(row), len(sprite[0]))
			}
			for i := range len(row) {
				if _, ok := pixelColors[row[i]]; !ok && row[i] != '.' {
					t.Errorf("row %q uses %q, which has no color", row, row[i])
				}
			}
		}
	}
}

func TestVoyageLoadsOneContainerPerTenth(t *testing.T) {
	for done := range 11 {
		c := newCanvas(minVoyage, sceneHeight)
		c.drawShip(0, float64(done)/10, Underway, 0)
		waiting := 0
		for _, row := range c {
			waiting += strings.Count(string(row), "x")
		}
		if want := (10 - done) * 2; waiting != want {
			t.Errorf("%d of 10 steps: %d dim pixels, want %d", done, waiting, want)
		}
	}
}

func TestVoyageKeepsItsSize(t *testing.T) {
	withColor(t)
	for _, width := range []int{0, 30, 72} {
		want := max(width, minVoyage)
		for _, progress := range []float64{-1, 0, 0.5, 1, 2} {
			for frame := range 40 {
				lines := strings.Split(Voyage(width, progress, Underway, frame), "\n")
				if len(lines) != sceneHeight/2 {
					t.Fatalf("%d lines, want %d", len(lines), sceneHeight/2)
				}
				for _, line := range lines {
					if got := lipgloss.Width(line); got != want {
						t.Fatalf("width %d progress %v frame %d: line is %d wide, want %d", width, progress, frame, got, want)
					}
				}
			}
		}
	}
}

// The user approves a deploy based on this text, so styling must not alter it.
func TestFileShowsContentVerbatim(t *testing.T) {
	withColor(t)
	content := "# note\nFROM python:3.12-slim\nservices:\n  app:\n    - \"80:80\"\n\tlisten 80;\n" + strings.Repeat("x", 300)
	got := strings.Split(ansi.Strip(File("Dockerfile", "", content)), "\n")[1:]
	for i, want := range strings.Split(content, "\n") {
		if got[i] != fmt.Sprintf("  %d  %s", i+1, want) {
			t.Errorf("line %d: got %q, want %q", i+1, got[i], want)
		}
	}
}

func TestCleanLineDropsTerminalControl(t *testing.T) {
	if got := cleanLine("\x1b[2K\x1b[31mred\x1b[0m\x1b]0;title\x07 a\tb\u202e  "); got != "red a    b" {
		t.Fatalf("got %q", got)
	}
}

func TestElapsed(t *testing.T) {
	for d, want := range map[time.Duration]string{
		400 * time.Millisecond: "0.4s", 42 * time.Second: "42s", 187 * time.Second: "3m 07s",
	} {
		if got := Elapsed(d); got != want {
			t.Errorf("Elapsed(%v) = %q, want %q", d, got, want)
		}
	}
}

func update(m progressModel, msgs ...tea.Msg) progressModel {
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(progressModel)
	}
	return m
}

func TestProgressQueuesStepsInOrder(t *testing.T) {
	// While the first print is in flight, later steps wait their turn.
	m := update(newProgressModel("x", 4, nil), stepMsg("one"), stepMsg("two"), stepMsg("three"), stepMsg("four"))
	if !m.printing || len(m.queue) != 2 || !strings.Contains(m.queue[0], "two") || !strings.Contains(m.queue[1], "three") {
		t.Fatalf("printing=%v queue=%q", m.printing, m.queue)
	}
	next, cmd := m.Update(printedMsg{})
	if m = next.(progressModel); cmd == nil || len(m.queue) != 0 {
		t.Fatalf("the queue was not printed: %q", m.queue)
	}
	// The view must not quit before everything is printed.
	next, _ = m.Update(doneMsg{})
	if m = next.(progressModel); len(m.queue) != 1 {
		t.Fatalf("last step lost: %q", m.queue)
	}
}

func TestProgressFailureShowsOutputAndNotices(t *testing.T) {
	m := newProgressModel("x", 1, nil)
	m.printing = true // keep the record in the queue
	m = update(m, stepMsg("Build images"), noticeMsg("kept .env"), outputMsg{"ERROR: no such package"}, doneMsg{errors.New("build failed")})
	got := strings.Join(m.queue, "\n")
	for _, want := range []string{"✗ Build images", "kept .env", "ERROR: no such package", "build failed"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestProgressCtrlC(t *testing.T) {
	cancelled := 0
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}
	m := update(newProgressModel("x", 1, func() { cancelled++ }), stepMsg("Build images"), ctrlC)
	if cancelled != 1 || !m.stopping || m.finishing {
		t.Fatalf("first ctrl+c: cancelled=%d stopping=%v finishing=%v", cancelled, m.stopping, m.finishing)
	}
	if m = update(m, ctrlC); !m.finishing || !errors.Is(m.err, ErrAborted) {
		t.Fatalf("second ctrl+c: finishing=%v err=%v", m.finishing, m.err)
	}
}

func TestProgressViewFitsTheTerminal(t *testing.T) {
	withColor(t)
	for _, size := range [][2]int{{100, 40}, {60, 20}, {30, 10}} {
		for _, expanded := range []bool{false, true} {
			m := update(newProgressModel("Deploying app to host", 10, nil), tea.WindowSizeMsg{Width: size[0], Height: size[1]}, stepMsg("Build images"))
			m.expanded = expanded
			for range 60 {
				m = update(m, outputMsg{strings.Repeat("long ", 60)})
			}
			view := m.View()
			if h := lipgloss.Height(view); h > size[1] {
				t.Errorf("%v expanded=%v: view is %d lines tall", size, expanded, h)
			}
			if w := lipgloss.Width(view); w > size[0] {
				t.Errorf("%v expanded=%v: view is %d wide", size, expanded, w)
			}
		}
	}
}

func TestProgressWriteJoinsPartialLines(t *testing.T) {
	var got []string
	p := &Progress{send: func(m tea.Msg) {
		if lines, ok := m.(outputMsg); ok {
			got = append(got, lines...)
		}
	}}
	fmt.Fprint(p, "hel")
	fmt.Fprint(p, "lo\nwor")
	fmt.Fprint(p, "ld")
	p.flush()
	if strings.Join(got, "|") != "hello|world" {
		t.Fatalf("got %q", got)
	}
}

func TestCurrentFirst(t *testing.T) {
	options := huh.NewOptions("a", "b", "c")
	var got []string
	for _, o := range CurrentFirst("c", options) {
		got = append(got, o.Value)
	}
	if strings.Join(got, "") != "cab" || options[0].Value != "a" {
		t.Fatalf("got %v, input now starts with %q", got, options[0].Value)
	}
	if CurrentFirst("missing", options)[0].Value != "a" {
		t.Fatal("an unknown value changed the order")
	}
}

func TestQuestionKeys(t *testing.T) {
	key := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	enter, down := tea.KeyMsg{Type: tea.KeyEnter}, tea.KeyMsg{Type: tea.KeyDown}
	for _, c := range []struct {
		name          string
		def           bool
		keys          []tea.KeyMsg
		yes, answered bool
	}{
		{"enter keeps a no default", false, []tea.KeyMsg{enter}, false, true},
		{"enter keeps a yes default", true, []tea.KeyMsg{enter}, true, true},
		{"moving changes the answer", false, []tea.KeyMsg{down, enter}, true, true},
		{"y answers", false, []tea.KeyMsg{key("y")}, true, true},
		{"n answers", true, []tea.KeyMsg{key("n")}, false, true},
		{"moving alone does not answer", false, []tea.KeyMsg{down}, true, false},
		{"ctrl+c does not answer", true, []tea.KeyMsg{{Type: tea.KeyCtrlC}}, true, false},
	} {
		var m tea.Model = questionModel{Question: Question{Title: "Deploy?", Yes: "Yes, deploy it", No: "No"}, yes: c.def, width: 80}
		for _, k := range c.keys {
			m, _ = m.Update(k)
		}
		if got := m.(questionModel); got.yes != c.yes || got.answered != c.answered {
			t.Errorf("%s: yes=%v answered=%v", c.name, got.yes, got.answered)
		}
	}
}
