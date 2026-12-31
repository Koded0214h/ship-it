package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Tug is Ship's mascot: a small tugboat that hauls your app into port. It is
// drawn in pixels, two per character cell, using half blocks.

// Mood picks Tug's expression.
type Mood int

const (
	Idle Mood = iota
	Blink
	Happy
	Sad
)

const (
	tugWidth    = 15
	dockWidth   = 7
	sceneHeight = 10 // pixels; five terminal lines
	seaRow      = 8
	minVoyage   = tugWidth + dockWidth + 6
)

// Tug faces right, toward the dock: bow and eyes ahead, funnel behind. Each
// letter is a color in pixelColors; a dot is transparent.
var tugBody = []string{
	"..KK.WWWWWWW...",
	"..FF.WWWWWWW...",
	"..FF.WWWWWWW.HH",
	"HHHHHHHHHHHHHHH",
	".HHHHHHHHHHHHH.",
	"..DDDDDDDDDDD..",
}

// Faces are drawn over the wheelhouse, starting at its second row.
var tugFaces = map[Mood][]string{
	Idle:  {"..E..E.", "..E..E."},
	Blink: {".......", "..E..E."},
	Happy: {"..E..E.", ".P.EE.P"},
	Sad:   {".......", "..E..E."},
}

// The dock is the server Tug is sailing to.
var dockBody = []string{
	"SSSSSS.",
	"SSSsss.",
	"SSSSSS.",
	"SSSsss.",
	"SSSSSS.",
	"BBBBBBB",
}

var pixelColors = map[byte]lipgloss.TerminalColor{
	'W': lipgloss.Color("#ffe3c9"),                                 // wheelhouse
	'E': lipgloss.Color("#2a1005"),                                 // eyes
	'P': lipgloss.Color("#ff9a8a"),                                 // cheeks
	'K': lipgloss.Color("#6b3a2a"),                                 // funnel cap
	'F': lipgloss.Color("#a8300a"),                                 // funnel
	'H': lipgloss.Color("#db4312"),                                 // hull
	'D': lipgloss.Color("#8f2707"),                                 // hull below the rail
	'~': lipgloss.Color("#3b8fd9"),                                 // sea
	'-': lipgloss.Color("#2468a8"),                                 // sea, deeper
	'^': lipgloss.Color("#a9d6f5"),                                 // foam
	'o': lipgloss.AdaptiveColor{Light: "#b9b2ac", Dark: "#8d8782"}, // smoke
	'S': lipgloss.AdaptiveColor{Light: "#8b93a1", Dark: "#5b6472"}, // server
	's': lipgloss.AdaptiveColor{Light: "#5d6573", Dark: "#39404b"}, // server vents
	'B': lipgloss.Color("#7a5c43"),                                 // pier
	'G': lipgloss.Color("#22c55e"),                                 // server light, on
	'R': lipgloss.Color("#ef4444"),                                 // server light, failed
	'Y': lipgloss.Color("#f5b83d"),                                 // server light, waiting
}

type canvas [][]byte

func newCanvas(width, height int) canvas {
	c := make(canvas, height)
	for y := range c {
		c[y] = []byte(strings.Repeat(".", width))
	}
	return c
}

func (c canvas) set(x, y int, p byte) {
	if p != '.' && y >= 0 && y < len(c) && x >= 0 && x < len(c[y]) {
		c[y][x] = p
	}
}

func (c canvas) draw(x, y int, sprite []string) {
	for dy, row := range sprite {
		for dx := range len(row) {
			c.set(x+dx, y+dy, row[dx])
		}
	}
}

// String renders two pixel rows per line, leaving transparent pixels to the
// terminal's own background.
func (c canvas) String() string {
	var lines []string
	for y := 0; y+1 < len(c); y += 2 {
		var line strings.Builder
		for x := 0; x < len(c[y]); {
			top, bottom := c[y][x], c[y+1][x]
			run := x
			for run < len(c[y]) && c[y][run] == top && c[y+1][run] == bottom {
				run++
			}
			line.WriteString(halfBlocks(top, bottom, run-x))
			x = run
		}
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}

func halfBlocks(top, bottom byte, n int) string {
	style := lipgloss.NewStyle()
	switch {
	case top == '.' && bottom == '.':
		return strings.Repeat(" ", n)
	case top == '.':
		return style.Foreground(pixelColors[bottom]).Render(strings.Repeat("▄", n))
	case bottom == '.':
		return style.Foreground(pixelColors[top]).Render(strings.Repeat("▀", n))
	case top == bottom:
		return style.Foreground(pixelColors[top]).Render(strings.Repeat("█", n))
	}
	return style.Foreground(pixelColors[top]).Background(pixelColors[bottom]).Render(strings.Repeat("▀", n))
}

func (c canvas) drawSea(frame int) {
	for x := range c[seaRow] {
		p := byte('~')
		if (x+frame/2)%9 == 0 {
			p = '^'
		}
		c.set(x, seaRow, p)
		if (x+frame/3)%4 != 0 {
			c.set(x, seaRow+1, '-')
		}
	}
}

func (c canvas) drawTug(x int, mood Mood, frame int, underway bool) {
	y := 2
	if mood == Sad {
		y = 3 // riding low
	}
	c.draw(x, y, tugBody)
	c.draw(x+5, y+1, tugFaces[mood])
	if !underway {
		return
	}
	// Puffs leave the funnel and trail behind.
	for puff := range 2 {
		age := (frame/3 + puff*3) % 6
		px := x + 2 - age
		c.set(px, 1-age/3, 'o')
		if age > 0 && age < 5 {
			c.set(px+1, 1-age/3, 'o')
		}
	}
}

// Tug draws the mascot on a strip of sea. Frame advances the animation.
func Tug(mood Mood, frame int) string {
	c := newCanvas(tugWidth+4, sceneHeight)
	c.drawSea(frame)
	c.drawTug(3, mood, frame, mood != Sad)
	return c.String()
}

// Voyage draws Tug on its way to the server. Progress runs from 0 to 1.
func Voyage(width int, progress float64, mood Mood, frame int) string {
	width = max(width, minVoyage)
	c := newCanvas(width, sceneHeight)
	c.drawSea(frame)

	dock := width - dockWidth
	c.draw(dock, seaRow-len(dockBody), dockBody)
	light := byte('Y')
	switch {
	case mood == Sad:
		light = 'R'
	case progress >= 1:
		light = 'G'
	case frame/6%2 == 0:
		light = 'S'
	}
	c.set(dock+1, 3, light)
	c.set(dock+1, 5, light)

	const start = 3 // room for the smoke
	travel := dock - tugWidth - 1 - start
	x := start + int(min(max(progress, 0), 1)*float64(travel)+0.5)
	c.drawTug(x, mood, frame, mood != Sad && progress < 1)
	return c.String()
}
