package scorestrip

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/JohnSBarden/footui/internal/data/models"
	"github.com/JohnSBarden/footui/internal/tui/styles"
)

// now is a Saturday afternoon.
var now = time.Date(2026, 10, 17, 15, 30, 0, 0, time.Local)

func ptr(n int) *int { return &n }

// game is a match id between home and away kicking off at now+at; a
// score makes it a result.
func game(id string, at time.Duration, home, away string, score ...int) models.Match {
	m := models.Match{ID: id, CompetitionID: "eng-premier-league", Kickoff: now.Add(at),
		HomeTeamID: home, AwayTeamID: away, Status: models.MatchScheduled}
	if len(score) == 2 {
		m.Status, m.HomeScore, m.AwayScore = models.MatchFullTime, ptr(score[0]), ptr(score[1])
	}
	return m
}

func ids(ms []models.Match) string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return strings.Join(out, " ")
}

const day = 24 * time.Hour

// A season's strip is the round just played and the one coming, not the
// rounds either side of them.
func TestRoundsAreTheLatestAndTheNext(t *testing.T) {
	ms := []models.Match{
		game("old", -8*day, "a", "b", 1, 0),
		game("fri", -day-20*time.Hour, "c", "d", 2, 2),
		game("sat", -2*time.Hour, "e", "f", 0, 1),
		game("live", -30*time.Minute, "g", "h"),
		game("next", 6*day, "a", "c"),
		game("next2", 7*day, "b", "d"),
		game("later", 13*day, "e", "g"),
	}
	if got := ids(Rounds(ms, now)); got != "fri sat live next next2" {
		t.Errorf("rounds = %q", got)
	}
	// A season that's over keeps its last round.
	if got := ids(Rounds(ms[:3], now.Add(60*day))); got != "fri sat" {
		t.Errorf("ended season = %q", got)
	}
}

// A team's strip is its last two games and its next.
func TestTeamWindow(t *testing.T) {
	ms := []models.Match{ // newest first, the way they're stored
		game("n2", 10*day, "a", "x"),
		game("n1", 3*day, "x", "b"),
		game("p1", -4*day, "x", "c", 1, 1),
		game("p2", -11*day, "d", "x", 0, 2),
		game("p3", -18*day, "x", "e", 3, 0),
	}
	if got := ids(TeamWindow(ms, now)); got != "p2 p1 n1" {
		t.Errorf("window = %q", got)
	}
	if got := ids(Ordered(append(ms, ms[0]))); got != "p3 p2 p1 n1 n2" {
		t.Errorf("ordered = %q, want no repeats", got)
	}
}

func strip(ms ...models.Match) Strip {
	teams := map[string]models.Team{}
	for _, m := range ms {
		for _, id := range []string{m.HomeTeamID, m.AwayTeamID} {
			teams[id] = models.Team{ID: id, Name: strings.ToUpper(id) + " FC", ShortName: strings.ToUpper(id)}
		}
	}
	return Strip{Matches: Ordered(ms), Teams: teams, Now: now, ShowComp: true,
		Comps: map[string]models.Competition{"eng-premier-league": {ID: "eng-premier-league", ShortName: "PL"}}}
}

// The strip opens with what's on now and next at its right, results
// filling the rest, and scrolls a page at a time.
func TestStripOpensOnNowAndScrolls(t *testing.T) {
	var ms []models.Match
	for i := range 10 {
		ms = append(ms, game(string(rune('a'+i)), time.Duration(i-10)*day, "h", "v", 1, 0))
	}
	ms = append(ms, game("next", day, "h", "v"), game("after", 2*day, "h", "v"))
	s := strip(ms...)
	// 120 columns hold five tiles.
	if n, _ := fit(120); n != 5 {
		t.Fatalf("tiles at 120 = %d", n)
	}
	if got := s.start(5); s.Matches[got].ID != "h" {
		t.Errorf("opens on %q, want three results then the two fixtures", s.Matches[got].ID)
	}
	s.Scroll(-1, 120)
	if got := s.start(5); got != 2 {
		t.Errorf("a page left starts at %d", got)
	}
	s.Scroll(-1, 120)
	s.Scroll(-1, 120)
	if got := s.start(5); got != 0 {
		t.Errorf("scrolling stops at the first game, at %d", got)
	}
	s.Scroll(1, 120)
	s.Scroll(1, 120)
	s.Scroll(1, 120)
	if got := s.start(5); got != len(s.Matches)-5 {
		t.Errorf("scrolling stops at the last page, at %d", got)
	}
}

func TestStripView(t *testing.T) {
	live := game("live", -40*time.Minute, "ars", "che")
	live.Status, live.HomeScore, live.AwayScore = models.MatchInPlay, ptr(1), ptr(0)
	pens := game("pens", -day, "liv", "eve", 1, 1)
	pens.Status, pens.HomePens, pens.AwayPens = models.MatchPens, ptr(3), ptr(4)
	s := strip(
		game("ft", -2*day, "mci", "tot", 2, 1),
		pens,
		live,
		game("due", -5*time.Hour, "new", "ful"),
		game("ko", day+4*time.Hour, "bha", "bou"),
	)
	out := ansi.Strip(s.View(styles.Plain(), 120))
	lines := strings.Split(out, "\n")
	if len(lines) != Lines {
		t.Fatalf("%d lines:\n%s", len(lines), out)
	}
	for _, want := range []string{
		"Thu 15 Oct", "Yesterday", "Today", "Tomorrow",
		"PL", "FT", "PENS 3–4", "● LIVE", "awaiting", "19:30",
		"MCI", "TOT", "ARS", "CHE",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	// "Today" heads the first of today's games only.
	if strings.Count(lines[0], "Today") != 1 {
		t.Errorf("day line %q", lines[0])
	}
	if s.Empty() || (Strip{}).Height() != 0 || (Strip{}).View(styles.Plain(), 80) != "" {
		t.Error("an empty strip draws nothing")
	}
}

func TestShorten(t *testing.T) {
	for name, want := range map[string]string{
		"Manchester United":        "M. United",
		"Manchester City":          "M. City",
		"D.C. United":              "D.C. United",
		"Wolverhampton Wanderers":  "W. Wanderers",
		"Borussia Mönchengladbach": "B. Möncheng…",
	} {
		if got := shorten(name, 12); got != want {
			t.Errorf("shorten(%q) = %q, want %q", name, got, want)
		}
	}
}

// More games than fit get arrows on the side they're off.
func TestStripArrows(t *testing.T) {
	var ms []models.Match
	for i := range 8 {
		ms = append(ms, game(string(rune('a'+i)), time.Duration(i-4)*day, "h", "v", 1, 0))
	}
	s := strip(ms...)
	out := ansi.Strip(s.View(styles.Plain(), 60))
	if !strings.Contains(out, "‹") || strings.Contains(out, "›") {
		t.Errorf("opened at the latest, so only the left arrow:\n%s", out)
	}
	s.Scroll(-1, 60)
	s.Scroll(-1, 60)
	s.Scroll(-1, 60)
	out = ansi.Strip(s.View(styles.Plain(), 60))
	if strings.Contains(out, "‹") || !strings.Contains(out, "›") {
		t.Errorf("at the start, only the right arrow:\n%s", out)
	}
}

// column is the rune offset of glyph in line, -1 if absent.
func column(line, glyph string, nth int) int {
	runes := []rune(line)
	for i, r := range runes {
		if string(r) == glyph {
			if nth == 0 {
				return i
			}
			nth--
		}
	}
	return -1
}

// A live game's tile is boxed: its day in the top edge, its sides on the
// separators, and a bottom row the strip grows for it.
func TestLiveTilesAreBoxed(t *testing.T) {
	live := game("live", -40*time.Minute, "ars", "che")
	live.Status, live.HomeScore, live.AwayScore = models.MatchInPlay, ptr(1), ptr(0)
	s := strip(game("ft", -2*day, "mci", "tot", 2, 1), live, game("ko", day, "bha", "bou"))
	if s.Height() != Lines {
		t.Fatal("boxes are only drawn when asked for")
	}
	s.LiveBorders = true
	if s.Height() != Lines+1 {
		t.Fatalf("height %d: a box needs a bottom row", s.Height())
	}
	out := ansi.Strip(s.View(styles.Plain(), 120))
	lines := strings.Split(out, "\n")
	if len(lines) != Lines+1 {
		t.Fatalf("%d lines:\n%s", len(lines), out)
	}
	left, right := column(lines[0], "╭", 0), column(lines[0], "╮", 0)
	if left < 0 || right <= left || !strings.Contains(lines[0], "Today ─") {
		t.Fatalf("top edge %q", lines[0])
	}
	for y := 1; y < Lines; y++ {
		if column(lines[y], "│", 0) != left || column(lines[y], "│", 1) != right {
			t.Errorf("row %d sides don't line up with the corners:\n%s", y, out)
		}
	}
	if column(lines[Lines], "╰", 0) != left || column(lines[Lines], "╯", 0) != right {
		t.Errorf("bottom edge %q", lines[Lines])
	}
	if strings.Count(out, "╭") != 1 {
		t.Errorf("only the live game is boxed:\n%s", out)
	}
}

// Two live games side by side share a side.
func TestNeighbouringLiveTilesShareASide(t *testing.T) {
	a := game("a", -40*time.Minute, "ars", "che")
	b := game("b", -20*time.Minute, "liv", "eve")
	s := strip(a, b)
	s.LiveBorders = true
	out := ansi.Strip(s.View(styles.Plain(), 120))
	lines := strings.Split(out, "\n")
	if !strings.Contains(lines[0], "┬") || !strings.Contains(lines[Lines], "┴") {
		t.Errorf("no shared side:\n%s", out)
	}
	if column(lines[0], "╭", 0) != 1 {
		t.Errorf("the first tile's box sits in the margin:\n%s", out)
	}
}

// A game that kicked off long ago without a result isn't boxed.
func TestStaleGamesAreNotBoxed(t *testing.T) {
	s := strip(game("due", -5*time.Hour, "new", "ful"))
	s.LiveBorders = true
	if s.Height() != Lines || strings.Contains(ansi.Strip(s.View(styles.Plain(), 120)), "╭") {
		t.Error("a game five hours past kickoff is over")
	}
}

// A game stuck "in play" from yesterday doesn't hide one on now.
func TestStripOpensOnTheLiveGame(t *testing.T) {
	stuck := game("stuck", -day, "a", "b")
	stuck.Status = models.MatchInPlay
	ms := []models.Match{stuck}
	for i := range 6 {
		ms = append(ms, game(string(rune('c'+i)), time.Duration(i-8)*time.Hour, "h", "v", 1, 0))
	}
	ms = append(ms, game("live", -20*time.Minute, "x", "y"), game("next", day, "h", "v"))
	s := strip(ms...)
	n, _ := fit(120)
	first := s.start(n)
	shown := ids(s.Matches[first:min(first+n, len(s.Matches))])
	if !strings.Contains(shown, "live") {
		t.Errorf("shows %q, missing the live game", shown)
	}
}
