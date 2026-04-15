package rain

import (
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

// Matrix-style characters: half-width katakana + digits + symbols
var matrixChars = []rune(
	"ｦｱｳｴｵｶｷｹｺｻｼｽｾｿﾀﾂﾃﾅﾆﾇﾈﾊﾋﾎﾏﾐﾑﾒﾓﾔﾕﾗﾘﾜ" +
		"0123456789" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
		":.<>+*=-|{}[]!@#$%",
)

type Drop struct {
	Y     int
	Speed int // ticks between advances
	Tick  int
	Len   int // tail length
	Chars []rune
}

type Column struct {
	Drops []Drop
}

type Rain struct {
	Width   int
	Height  int
	Columns []Column
	frame   int
}

func New(width, height int) *Rain {
	r := &Rain{
		Width:   width,
		Height:  height,
		Columns: make([]Column, width),
	}
	// seed initial drops
	for x := 0; x < width; x++ {
		if rand.Float64() < 0.4 {
			r.Columns[x].Drops = append(r.Columns[x].Drops, r.newDrop())
		}
	}
	return r
}

func (r *Rain) newDrop() Drop {
	length := 5 + rand.Intn(15)
	chars := make([]rune, length)
	for i := range chars {
		chars[i] = matrixChars[rand.Intn(len(matrixChars))]
	}
	return Drop{
		Y:     -rand.Intn(r.Height),
		Speed: 1 + rand.Intn(3),
		Len:   length,
		Chars: chars,
	}
}

func (r *Rain) Resize(w, h int) {
	r.Width = w
	r.Height = h
	if len(r.Columns) < w {
		for i := len(r.Columns); i < w; i++ {
			r.Columns = append(r.Columns, Column{})
		}
	}
	r.Columns = r.Columns[:w]
}

func (r *Rain) Tick() {
	r.frame++
	for x := 0; x < len(r.Columns); x++ {
		col := &r.Columns[x]
		alive := col.Drops[:0]
		for i := range col.Drops {
			d := &col.Drops[i]
			d.Tick++
			if d.Tick >= d.Speed {
				d.Tick = 0
				d.Y++
				// mutate a random char in tail
				if len(d.Chars) > 0 {
					d.Chars[rand.Intn(len(d.Chars))] = matrixChars[rand.Intn(len(matrixChars))]
				}
			}
			if d.Y-d.Len < r.Height {
				alive = append(alive, *d)
			}
		}
		col.Drops = alive

		// spawn new drops
		if rand.Float64() < 0.02 {
			col.Drops = append(col.Drops, r.newDrop())
		}
	}
}

// Render returns the rain as a 2D grid of styled characters.
func (r *Rain) Render() [][]string {
	grid := make([][]string, r.Height)
	for y := range grid {
		grid[y] = make([]string, r.Width)
		for x := range grid[y] {
			grid[y][x] = " "
		}
	}

	for x, col := range r.Columns {
		if x >= r.Width {
			break
		}
		for _, d := range col.Drops {
			for i := 0; i < d.Len; i++ {
				y := d.Y - i
				if y < 0 || y >= r.Height {
					continue
				}
				charIdx := i % len(d.Chars)
				ch := string(d.Chars[charIdx])

				var style lipgloss.Style
				if i == 0 {
					// head: bright white
					style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
				} else if i < 3 {
					// near head: bright green
					style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF41"))
				} else if i < d.Len/2 {
					// mid: medium green
					style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00CC33"))
				} else {
					// tail: dark green
					style = lipgloss.NewStyle().Foreground(lipgloss.Color("#005500"))
				}

				grid[y][x] = style.Render(ch)
			}
		}
	}

	return grid
}
