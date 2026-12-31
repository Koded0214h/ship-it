package ui

import (
	"fmt"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// swell is Ship's spinner: a wave rolling past.
var swell = []string{"▁▂▃", "▂▃▄", "▃▄▅", "▄▅▄", "▅▄▃", "▄▃▂", "▃▂▁", "▂▁▂"}

func swellFrame(i int) string { return SeaStyle.Render(swell[i%len(swell)]) }

type spinner struct {
	mu     sync.Mutex
	label  string
	start  time.Time
	paused bool
	stop   chan struct{}
	done   chan struct{}
}

var (
	activeMu sync.Mutex
	active   *spinner
)

const (
	eraseLine  = "\r\x1b[2K"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// Spin runs fn while a wave rolls next to the label. It prints no result, so
// the caller can say what happened.
func Spin[T any](label string, fn func() (T, error)) (T, error) {
	if !Interactive() {
		return fn()
	}
	s := &spinner{label: label, start: time.Now(), stop: make(chan struct{}), done: make(chan struct{})}
	activeMu.Lock()
	active = s
	activeMu.Unlock()
	go s.loop()

	defer func() {
		activeMu.Lock()
		active = nil
		activeMu.Unlock()
		close(s.stop)
		<-s.done
	}()
	return fn()
}

func (s *spinner) loop() {
	defer close(s.done)
	tick := time.NewTicker(110 * time.Millisecond)
	defer tick.Stop()
	fmt.Print(hideCursor)
	for i := 0; ; i++ {
		s.draw(i)
		select {
		case <-s.stop:
			fmt.Print(eraseLine + showCursor)
			return
		case <-tick.C:
		}
	}
}

func (s *spinner) draw(i int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused {
		return
	}
	line := "  " + swellFrame(i) + " " + s.label + "…"
	if d := time.Since(s.start); d >= 2*time.Second {
		line += MutedStyle.Render("  (" + Elapsed(d) + " · ctrl+c to stop)")
	}
	fmt.Print(eraseLine + ansi.Truncate(line, Width()-1, "…"))
}

// pauseSpinner clears the running spinner, if any, and returns how to resume it.
func pauseSpinner() (resume func()) {
	activeMu.Lock()
	s := active
	activeMu.Unlock()
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	s.paused = true
	fmt.Print(eraseLine + showCursor)
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		s.paused = false
		fmt.Print(hideCursor)
		s.mu.Unlock()
	}
}

// Elapsed formats a duration the way people say it: 0.4s, 42s, 3m 07s.
func Elapsed(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return fmt.Sprintf("%.1fs", d.Seconds())
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm %02ds", int(d.Minutes()), int(d.Seconds())%60)
}
