package scorestrip

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/JohnSBarden/footui/internal/data/models"
	"github.com/JohnSBarden/footui/internal/tui/components"
	"github.com/JohnSBarden/footui/internal/tui/styles"
)

// Lines is the height of a non-empty strip.
const Lines = 4

// Tile geometry; edge leaves room for the scroll arrows.
const (
	minTile = 17
	maxTile = 24
	sep     = " │ "
	edge    = 2
)

// Strip is a row of games, one tile each, scrolled sideways.
type Strip struct {
	// Matches are in kickoff order.
	Matches []models.Match
	Teams   map[string]models.Team
	Comps   map[string]models.Competition
	Colors  map[string]models.TeamColors
	// ShowComp names each tile's competition.
	ShowComp bool
	// Highlight picks out a team's name when it reports true.
	Highlight func(teamID string) bool
	// Now is what "today" and "in play" are measured against.
	Now time.Time
	// LiveBorders boxes each live game's tile, with a comet lapping the
	// box at Frame.
	LiveBorders bool
	Frame       int

	// first is the leftmost tile, used only once scrolled.
	first    int
	scrolled bool
}

// Empty reports whether there is nothing to draw.
func (s Strip) Empty() bool { return len(s.Matches) == 0 }

// Height is the lines the strip takes, none when it's empty, and a line
// more for the bottom edge of a live tile's box.
func (s Strip) Height() int {
	switch {
	case s.Empty():
		return 0
	case s.boxed():
		return Lines + 1
	}
	return Lines
}

func fit(width int) (n, tile int) {
	room, gap := width-2*edge, lipgloss.Width(sep)
	n = max((room+gap)/(minTile+gap), 1)
	tile = (room - gap*(n-1)) / n
	return n, min(max(tile, 8), maxTile)
}

// start is the leftmost tile for n tiles. Unscrolled, games in play and
// to come fill the right third, from the first live one when there is
// one, so stale data can't push it off the edge.
func (s Strip) start(n int) int {
	last := max(len(s.Matches)-n, 0)
	if s.scrolled {
		return min(s.first, last)
	}
	pivot := len(s.Matches)
	for i, m := range s.Matches {
		if m.Live(s.Now) {
			pivot = i
			break
		}
		if pivot == len(s.Matches) && current(m, s.Now) {
			pivot = i
		}
	}
	ahead := min(len(s.Matches)-pivot, max((n+1)/3, 1))
	return min(max(pivot+ahead-n, 0), last)
}

// Scroll moves the strip a page of tiles left (dir < 0) or right.
func (s *Strip) Scroll(dir, width int) {
	n, _ := fit(width)
	first := s.start(n) + dir*n
	s.first = min(max(first, 0), max(len(s.Matches)-n, 0))
	s.scrolled = true
}

// HandleKey scrolls the strip on < and > (or , and .), reporting whether
// the key was one of those.
func (s *Strip) HandleKey(key string, width int) bool {
	switch key {
	case "<", ",":
		s.Scroll(-1, width)
	case ">", ".":
		s.Scroll(1, width)
	default:
		return false
	}
	return true
}

// View draws the strip width columns wide, or nothing when it's empty.
func (s Strip) View(th styles.Theme, width int) string {
	if s.Empty() {
		return ""
	}
	n, tile := fit(width)
	first := s.start(n)
	shown := s.Matches[first:min(first+n, len(s.Matches))]

	cells := make([][]string, len(shown))
	prevDay := ""
	for i, m := range shown {
		day := s.day(m.Kickoff)
		label := ""
		if i == 0 || day != prevDay {
			label = day
		}
		prevDay = day
		cells[i] = []string{s.dayCell(th, label, tile), s.stateLine(th, m, tile),
			s.side(th, m, m.HomeTeamID, tile), s.side(th, m, m.AwayTeamID, tile)}
	}
	b := s.liveBoxes(th, shown, tile)

	rows := Lines
	if s.boxed() {
		rows++
	}
	last := len(shown) - 1
	out := make([]string, rows)
	for r := range rows {
		var line strings.Builder
		if r == 2 && first > 0 {
			line.WriteString(th.Accent.Render("‹"))
		} else {
			line.WriteString(" ")
		}
		line.WriteString(b.side(r, -1, 0))
		for i := range shown {
			if i > 0 {
				line.WriteString(b.fill(r, i-1, b.start[i-1]+tile))
				if b.live[i-1] || b.live[i] {
					line.WriteString(b.side(r, i-1, i))
				} else if r == 0 || r >= Lines {
					line.WriteString(" ")
				} else {
					line.WriteString(th.Faint.Render("│"))
				}
				line.WriteString(b.fill(r, i, 1))
			}
			line.WriteString(b.cell(r, i, cells[i], tile))
		}
		line.WriteString(b.side(r, last, -1))
		if r == 2 && first+len(shown) < len(s.Matches) {
			line.WriteString(th.Accent.Render("›"))
		}
		out[r] = strings.TrimRight(line.String(), " ")
	}
	return strings.Join(out, "\n")
}

// A live tile's comet laps its box in about liveLap frames.
const (
	liveLap = 30
	liveLen = 4
)

// boxed reports whether a live tile needs the strip's extra bottom row.
// It looks past the shown tiles, so scrolling doesn't change the height.
func (s Strip) boxed() bool {
	if !s.LiveBorders {
		return false
	}
	for _, m := range s.Matches {
		if m.Live(s.Now) {
			return true
		}
	}
	return false
}

// boxes draws the border round each live tile. A box's left side is the
// column before its tile (the margin, or the separator's line), so two
// live neighbours share a side.
type boxes struct {
	live  []bool
	glint []components.Glint
	// start is the x of a tile's first cell within its box.
	start     []int
	base, lit lipgloss.Style
}

func (s Strip) liveBoxes(th styles.Theme, shown []models.Match, tile int) boxes {
	b := boxes{
		live:  make([]bool, len(shown)),
		glint: make([]components.Glint, len(shown)),
		start: make([]int, len(shown)),
		base:  lipgloss.NewStyle().Foreground(th.Palette.Border),
		lit:   lipgloss.NewStyle().Foreground(th.Palette.Accent).Bold(true),
	}
	for i, m := range shown {
		b.start[i] = 2
		if i == 0 {
			b.start[i] = 1
		}
		if !s.LiveBorders || !m.Live(s.Now) {
			continue
		}
		w := b.start[i] + tile + 2
		if i == len(shown)-1 {
			w--
		}
		b.live[i] = true
		b.glint[i] = components.Glint{W: w, H: Lines - 1, Frame: s.Frame, Lap: liveLap, Len: liveLen}
	}
	return b
}

// index is the border cell at x on row r of tile i's box; row 0 is the
// top edge and row Lines the bottom.
func (b boxes) index(r, i, x int) int {
	g := b.glint[i]
	switch {
	case r == 0:
		return g.Top(x)
	case r >= Lines:
		return g.Bottom(x)
	case x == 0:
		return g.Left(r - 1)
	}
	return g.Right(r - 1)
}

func (b boxes) paint(glyph string, on bool) string {
	if on {
		return b.lit.Render(glyph)
	}
	return b.base.Render(glyph)
}

// side is the column between tiles left and right (-1 for a margin): the
// right side of left's box, the left side of right's, or both.
func (b boxes) side(r, left, right int) string {
	l := left >= 0 && b.live[left]
	rt := right >= 0 && b.live[right]
	if !l && !rt {
		return " "
	}
	on := l && b.glint[left].Lit(b.index(r, left, b.glint[left].W-1)) ||
		rt && b.glint[right].Lit(b.index(r, right, 0))
	glyph := "│"
	switch {
	case r == 0 && l && rt:
		glyph = "┬"
	case r == 0 && l:
		glyph = "╮"
	case r == 0:
		glyph = "╭"
	case r >= Lines && l && rt:
		glyph = "┴"
	case r >= Lines && l:
		glyph = "╯"
	case r >= Lines:
		glyph = "╰"
	}
	return b.paint(glyph, on)
}

// fill is the separator's space at x in tile i's box: an edge on a live
// box's top and bottom rows.
func (b boxes) fill(r, i, x int) string {
	if !b.live[i] || r != 0 && r < Lines {
		return " "
	}
	return b.paint("─", b.glint[i].Lit(b.index(r, i, x)))
}

// cell is tile i's row r. A live tile's day label sits in its top edge.
func (b boxes) cell(r, i int, cells []string, tile int) string {
	text := ""
	if r < Lines {
		text = cells[r]
	}
	if !b.live[i] || r != 0 && r < Lines {
		return pad(text, tile)
	}
	used := lipgloss.Width(text)
	if used > 0 && used < tile {
		text += " "
		used++
	}
	edge := strings.Repeat("─", max(tile-used, 0))
	at := b.start[i] + used
	return text + b.glint[i].Paint(edge, func(n int) int { return b.index(r, i, at+n) }, b.base, b.lit)
}

// day is "Today", "Yesterday", "Tomorrow", or "Sat 17 Oct".
func (s Strip) day(t time.Time) string {
	date := func(t time.Time) time.Time {
		y, m, d := t.Local().Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	today, k := date(s.Now), date(t)
	switch {
	case k.Equal(today):
		return "Today"
	case k.Equal(today.AddDate(0, 0, -1)):
		return "Yesterday"
	case k.Equal(today.AddDate(0, 0, 1)):
		return "Tomorrow"
	}
	return t.Local().Format("Mon 2 Jan")
}

func (s Strip) dayCell(th styles.Theme, label string, tile int) string {
	if label == "Today" {
		return th.Accent.Bold(true).Render(label)
	}
	return th.Label.Render(components.Truncate(label, tile))
}

// stateLine is the competition on the left and the state on the right.
func (s Strip) stateLine(th styles.Theme, m models.Match, tile int) string {
	state, style := s.state(th, m)
	comp := ""
	if s.ShowComp {
		c, ok := s.Comps[m.CompetitionID]
		if !ok {
			c = models.Competition{ID: m.CompetitionID, Name: m.CompetitionID}
		}
		comp = components.Truncate(c.Abbrev(), max(tile-lipgloss.Width(state)-1, 1))
	}
	gap := max(tile-lipgloss.Width(comp)-lipgloss.Width(state), 1)
	return th.Muted.Render(comp) + strings.Repeat(" ", gap) + style.Render(state)
}

func (s Strip) state(th styles.Theme, m models.Match) (string, lipgloss.Style) {
	switch m.Status {
	case models.MatchPostponed:
		return "PPD", th.Muted
	case models.MatchCancelled:
		return "CANC", th.Muted
	case models.MatchInPlay:
		return "● LIVE", th.Accent.Bold(true)
	case models.MatchAET:
		return "AET", th.Muted
	case models.MatchPens:
		if m.HomePens != nil && m.AwayPens != nil {
			return "PENS " + strconv.Itoa(*m.HomePens) + "–" + strconv.Itoa(*m.AwayPens), th.Muted
		}
		return "PENS", th.Muted
	}
	switch {
	case m.Finished():
		return "FT", th.Muted
	case !m.Kickoff.After(s.Now):
		// Kicked off, but no result is stored yet: a refresh brings it.
		return "awaiting", th.Faint
	}
	return m.Kickoff.Local().Format("15:04"), th.TableCell
}

// side is one team's line on a tile.
func (s Strip) side(th styles.Theme, m models.Match, teamID string, tile int) string {
	team, ok := s.Teams[teamID]
	name := teamID
	if ok {
		name = team.ShortName
		if name == "" {
			name = team.Name
		}
	}
	goals := ""
	if scored, _, _ := m.For(teamID); scored != nil && m.Status != models.MatchPostponed && m.Status != models.MatchCancelled {
		goals = strconv.Itoa(*scored)
	}
	style := th.TableCell
	switch m.Result(teamID) {
	case "W":
		style = th.TableCell.Bold(true)
	case "L":
		style = th.Muted
	}
	if m.Status == models.MatchPens && m.Result(teamID) == "D" && m.HomePens != nil && m.AwayPens != nil {
		ours, theirs := *m.HomePens, *m.AwayPens
		if teamID == m.AwayTeamID {
			ours, theirs = theirs, ours
		}
		if ours > theirs {
			style = th.TableCell.Bold(true)
		} else {
			style = th.Muted
		}
	}
	scoreStyle := style
	if m.Status == models.MatchInPlay {
		scoreStyle = th.Accent.Bold(true)
	}
	nameStyle := style
	if s.Highlight != nil && s.Highlight(teamID) {
		nameStyle = th.Accent.Bold(true)
	}
	name = shorten(name, tile-2-1-max(lipgloss.Width(goals), 2))
	return components.Dot(th, s.Colors[teamID].PrimaryHex) + " " +
		nameStyle.Render(name) + strings.Repeat(" ", max(tile-2-lipgloss.Width(name)-lipgloss.Width(goals), 1)) +
		scoreStyle.Render(goals)
}

// shorten cuts leading words to initials before truncating, so "M. United"
// and "M. City" stay distinct.
func shorten(name string, room int) string {
	words := strings.Fields(name)
	for i := 0; lipgloss.Width(name) > room && i < len(words)-1; i++ {
		words[i] = string([]rune(words[i])[:1]) + "."
		name = strings.Join(words, " ")
	}
	return components.Truncate(name, room)
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(width-lipgloss.Width(s), 0))
}
