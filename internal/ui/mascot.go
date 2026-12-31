package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Tug is Ship's mascot: a small tugboat that hauls your app into port. It is
// drawn in pixels, two per character cell, using half blocks.

const (
	tugWidth    = 15
	dockWidth   = 7
	sceneHeight = 8 // pixels; four terminal lines
	seaRow      = 7
	minVoyage   = tugWidth + dockWidth + 3
)

// Tug faces right, toward the dock: bow and windows ahead, funnel behind. Each
// letter is a color in pixelColors; a dot is transparent.
var tugBody = []string{
	".....WWWWWWW...",
	"..FF.WWEWWEW...",
	"..FF.WWEWWEW.HH",
	"HHHHHHHHHHHHHHH",
	".HHHHHHHHHHHHH.",
	"..DDDDDDDDDDD..",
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
	'W': lipgloss.AdaptiveColor{Light: "#c4bcb1", Dark: "#d8d2ca"}, // wheelhouse
	'E': lipgloss.Color("#2a1005"),                                 // windows
	'F': lipgloss.Color("#a8300a"),                                 // funnel
	'H': lipgloss.Color("#db4312"),                                 // hull
	'D': lipgloss.Color("#8f2707"),                                 // hull below the rail
	'~': lipgloss.AdaptiveColor{Light: "#9fb0c0", Dark: "#3d4c5c"}, // sea
	'^': lipgloss.AdaptiveColor{Light: "#c9d4de", Dark: "#6c8196"}, // light on the water
	'S': lipgloss.AdaptiveColor{Light: "#8b93a1", Dark: "#5b6472"}, // server
	's': lipgloss.AdaptiveColor{Light: "#5d6573", Dark: "#39404b"}, // server vents
	'B': lipgloss.Color("#7a5c43"),                                 // pier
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
		if (x+frame/2)%11 < 2 {
			p = '^'
		}
		c.set(x, seaRow, p)
	}
}

// Tug draws the mascot on a strip of sea.
func Tug() string {
	c := newCanvas(tugWidth+2, sceneHeight)
	c.drawSea(0)
	c.draw(1, seaRow-len(tugBody), tugBody)
	return c.String()
}

// Voyage draws Tug on its way to the server. Progress runs from 0 to 1, and
// frame advances the animation.
func Voyage(width int, progress float64, frame int) string {
	width = max(width, minVoyage)
	c := newCanvas(width, sceneHeight)
	c.drawSea(frame)

	dock := width - dockWidth
	c.draw(dock, seaRow-len(dockBody), dockBody)
	if frame/6%2 == 0 {
		c.set(dock+1, 2, 'Y')
		c.set(dock+1, 4, 'Y')
	}

	travel := dock - tugWidth - 1
	x := int(min(max(progress, 0), 1)*float64(travel) + 0.5)
	c.draw(x, seaRow-len(tugBody), tugBody)
	return c.String()
}
