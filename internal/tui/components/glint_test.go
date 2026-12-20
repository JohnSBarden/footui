package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func lit(g Glint) []int {
	var on []int
	for i := range 2*g.W + 2*g.H {
		if g.Lit(i) {
			on = append(on, i)
		}
	}
	return on
}

func TestGlintLapsClockwise(t *testing.T) {
	g := Glint{W: 10, H: 2, Lap: 24, Len: 3}
	if got := lit(g); len(got) != 3 || got[0] != 0 || got[1] != 22 || got[2] != 23 {
		t.Errorf("frame 0 lights %v, want the head at 0 trailing round the corner", got)
	}
	g.Frame = 5
	if got := lit(g); len(got) != 3 || got[2] != 5 {
		t.Errorf("frame 5 lights %v", got)
	}
	g.Comets = 2
	if got := lit(g); len(got) != 6 {
		t.Errorf("two comets light %v", got)
	}
}

func TestGlintBoxIsAPlainBoxWithoutColour(t *testing.T) {
	g := Glint{W: 6, H: 2, Lap: 10, Len: 2}
	box := ansi.Strip(g.Box([]string{"abcd", "efgh"}, lipgloss.RoundedBorder(), lipgloss.NewStyle(), lipgloss.NewStyle()))
	want := strings.Join([]string{"╭────╮", "│abcd│", "│efgh│", "╰────╯"}, "\n")
	if box != want {
		t.Errorf("box:\n%s\nwant:\n%s", box, want)
	}
}
