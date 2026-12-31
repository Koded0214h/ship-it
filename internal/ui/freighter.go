package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Ship's mark is a container freighter bound for your server. It is drawn in
// pixels, two per character cell, using half blocks. Its ten containers light
// up as a deploy moves through its steps.

// State is what the freighter is doing.
type State int

const (
	Underway State = iota
	Arrived
	Failed
)

const (
	sceneHeight = 8 // pixels; four terminal lines
	seaRow      = 7
	hullWidth   = 24
	dockWidth   = 7
	minVoyage   = hullWidth + dockWidth + 3

	stacks     = 5 // containers side by side, two high
	firstStack = 6
	lampX      = 2
)

// The bow is on the right, toward the dock. Each letter is a color in
// pixelColors; a dot is transparent.
var hull = []string{
	".WWW....................",
	".WVW....................",
	".WWWW..................H",
	"HHHHHHHHHHHHHHHHHHHHHHHH",
	".HHHHHHHHHHHHHHHHHHHHHH.",
	"..DDDDDDDDDDDDDDDDDDDD..",
}

// The dock is the server the freighter is bound for.
var dock = []string{
	"SSSSSS.",
	"SSSsss.",
	"SSSSSS.",
	"SSSsss.",
	"SSSSSS.",
	"BBBBBBB",
}

var pixelColors = map[byte]lipgloss.TerminalColor{
	'W': lipgloss.AdaptiveColor{Light: "#8a8278", Dark: "#d8d2ca"}, // bridge
	'V': lipgloss.Color("#39352f"),                                 // bridge windows
	'H': lipgloss.Color("#db4312"),                                 // hull
	'D': lipgloss.Color("#8f2707"),                                 // hull at the waterline
	'T': lipgloss.AdaptiveColor{Light: "#a39a8f", Dark: "#c4bcb1"}, // container, upper tier
	't': lipgloss.AdaptiveColor{Light: "#7d756b", Dark: "#948c82"}, // container, lower tier
	'x': lipgloss.AdaptiveColor{Light: "#ddd6cf", Dark: "#38332f"}, // container still to come
	'~': lipgloss.AdaptiveColor{Light: "#9fb0c0", Dark: "#3d4c5c"}, // sea
	'^': lipgloss.AdaptiveColor{Light: "#c9d4de", Dark: "#6c8196"}, // light on the water
	'S': lipgloss.AdaptiveColor{Light: "#8b93a1", Dark: "#4d5561"}, // server
	's': lipgloss.AdaptiveColor{Light: "#5d6573", Dark: "#2f353d"}, // server vents
	'B': lipgloss.AdaptiveColor{Light: "#8a8278", Dark: "#5c564f"}, // quay
	'g': lipgloss.Color("#22c55e"),                                 // lamp, arrived
	'r': lipgloss.Color("#ef4444"),                                 // lamp, failed
	'y': lipgloss.Color("#f5b83d"),                                 // lamp, underway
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
		if (x+frame/2)%11 < 2 {
			p = '^'
		}
		c.set(x, seaRow, p)
	}
}

func (c canvas) drawShip(x int, progress float64, state State, frame int) {
	c.draw(x, seaRow-len(hull), hull)
	loaded := int(min(max(progress, 0), 1)*2*stacks + 0.5)
	for i := range 2 * stacks {
		tier, stack := i/stacks, i%stacks // fill the lower tier first
		p := byte("tT"[tier])
		if i >= loaded {
			p = 'x'
		}
		for dx := range 2 {
			c.set(x+firstStack+stack*3+dx, seaRow-4-tier, p)
		}
	}
	c.set(x+lampX, 0, lamp(state, frame))
}

// lamp is the color of the masthead and server lights. It blinks underway.
func lamp(state State, frame int) byte {
	switch {
	case state == Arrived:
		return 'g'
	case state == Failed:
		return 'r'
	case frame/6%2 == 0:
		return 'y'
	}
	return '.'
}

// Freighter draws the ship on a strip of sea, fully loaded unless it failed.
func Freighter(state State) string {
	c := newCanvas(hullWidth+2, sceneHeight)
	c.drawSea(0)
	progress := 1.0
	if state == Failed {
		progress = 0
	}
	c.drawShip(1, progress, state, 0)
	return c.String()
}

// Voyage draws the ship on its way to the server. Progress runs from 0 to 1.
func Voyage(width int, progress float64, state State, frame int) string {
	width = max(width, minVoyage)
	c := newCanvas(width, sceneHeight)
	c.drawSea(frame)

	quay := width - dockWidth
	c.draw(quay, seaRow-len(dock), dock)
	light := lamp(state, frame)
	c.set(quay+1, 2, light)
	c.set(quay+1, 4, light)

	travel := quay - hullWidth - 1
	c.drawShip(int(min(max(progress, 0), 1)*float64(travel)+0.5), progress, state, frame)
	return c.String()
}
