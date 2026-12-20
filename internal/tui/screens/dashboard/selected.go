package dashboard

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/JohnSBarden/footui/internal/tui/components"
	"github.com/JohnSBarden/footui/internal/tui/styles"
)

// Glints lap a card's border clockwise in about lapFrames. The selected
// card has one; a live card has two chasing each other.
const (
	lapFrames = 40
	glintLen  = 5
	liveLen   = 6
	liveGlint = 2
)

// framedCard draws a selected or live card. Selected stays the loudest: a
// heavy accent border. Live alone is a quiet border with accent comets.
func (m *Model) framedCard(body string, inner int, selected, live bool) string {
	th := m.deps.Theme
	box := lipgloss.NewStyle().Padding(0, 1).Width(inner + 2).Render(body)
	if th.NoColor {
		border := lipgloss.DoubleBorder()
		if selected {
			border = lipgloss.ThickBorder()
		}
		return lipgloss.NewStyle().Border(border).Render(box)
	}
	rows := strings.Split(box, "\n")
	g := components.Glint{W: inner + 4, H: len(rows), Lap: lapFrames}
	if selected {
		for i, row := range rows {
			rows[i] = styles.Shade(row, th.Shade)
		}
		g.Frame, g.Len = m.frame, glintLen
		if live {
			g.Comets = liveGlint
		}
		base := lipgloss.NewStyle().Foreground(th.Palette.Accent)
		lit := lipgloss.NewStyle().Foreground(th.Palette.Text).Bold(true)
		return g.Box(rows, lipgloss.ThickBorder(), base, lit)
	}
	g.Frame, g.Len, g.Comets = m.tick, liveLen, liveGlint
	base := lipgloss.NewStyle().Foreground(th.Palette.Border)
	lit := lipgloss.NewStyle().Foreground(th.Palette.Accent).Bold(true)
	return g.Box(rows, lipgloss.RoundedBorder(), base, lit)
}
