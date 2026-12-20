package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Glint is bright runs ("comets") lapping a box's border clockwise. Border
// cells are numbered clockwise from the top-left corner of a box W cells
// wide, corners included, around H inner rows.
type Glint struct {
	W, H  int
	Frame int
	// Lap is roughly the frames one lap takes.
	Lap int
	// Len is each comet's length in cells.
	Len int
	// Comets are spread evenly round the border; zero means one.
	Comets int
}

func (g Glint) perimeter() int { return 2*g.W + 2*g.H }

// Lit reports whether border cell i is under a comet.
func (g Glint) Lit(i int) bool {
	p := g.perimeter()
	if p <= 0 {
		return false
	}
	n := max(g.Comets, 1)
	head := g.Frame * max(p/max(g.Lap, 1), 1) % p
	for c := range n {
		h := (head + c*p/n) % p
		if ((h-i)%p+p)%p < g.Len {
			return true
		}
	}
	return false
}

// Top, Right, Bottom and Left give a border cell's index: x counts from
// the left corner, y from the first inner row.
func (g Glint) Top(x int) int    { return x }
func (g Glint) Right(y int) int  { return g.W + y }
func (g Glint) Bottom(x int) int { return 2*g.W + g.H - 1 - x }
func (g Glint) Left(y int) int   { return 2*g.W + 2*g.H - 1 - y }

// Paint draws glyphs, the n-th at border cell index(n), in base or lit,
// one style run at a time.
func (g Glint) Paint(glyphs string, index func(int) int, base, lit lipgloss.Style) string {
	runes := []rune(glyphs)
	var b strings.Builder
	for start := 0; start < len(runes); {
		on := g.Lit(index(start))
		end := start + 1
		for end < len(runes) && g.Lit(index(end)) == on {
			end++
		}
		style := base
		if on {
			style = lit
		}
		b.WriteString(style.Render(string(runes[start:end])))
		start = end
	}
	return b.String()
}

// Box draws rows, each W-2 cells wide, inside border, with the comets.
func (g Glint) Box(rows []string, border lipgloss.Border, base, lit lipgloss.Style) string {
	cell := func(glyph string, i int) string { return g.Paint(glyph, func(int) int { return i }, base, lit) }
	out := make([]string, 0, len(rows)+2)
	out = append(out, g.Paint(border.TopLeft+strings.Repeat(border.Top, g.W-2)+border.TopRight, g.Top, base, lit))
	for y, row := range rows {
		out = append(out, cell(border.Left, g.Left(y))+row+cell(border.Right, g.Right(y)))
	}
	out = append(out, g.Paint(border.BottomLeft+strings.Repeat(border.Bottom, g.W-2)+border.BottomRight, g.Bottom, base, lit))
	return strings.Join(out, "\n")
}
