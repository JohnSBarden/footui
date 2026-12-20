package dashboard_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/JohnSBarden/footui/internal/data/models"
	"github.com/JohnSBarden/footui/internal/storage"
	"github.com/JohnSBarden/footui/internal/storage/storagetest"
	"github.com/JohnSBarden/footui/internal/tui/core"
	"github.com/JohnSBarden/footui/internal/tui/styles"
)

// kickOff stores Arsenal v City kicking off 30 minutes before the pinned
// clock, with the given status.
func kickOff(t *testing.T, repos storage.Repositories, status string) {
	t.Helper()
	m := models.Match{ID: "ars-mci", CompetitionID: "eng-premier-league", SeasonID: "eng-premier-league:2025",
		Kickoff: storagetest.Fixed.Add(-30 * time.Minute), Status: status,
		HomeTeamID: "eng-arsenal", AwayTeamID: "eng-manchester-city", Source: "test", UpdatedAt: storagetest.Fixed}
	if status == models.MatchInPlay {
		m.HomeScore, m.AwayScore = new(1), new(0)
	}
	if err := repos.UpsertMatches(ctx, []models.Match{m}); err != nil {
		t.Fatal(err)
	}
}

func reqKeys(reqs []core.RefreshRequest) []string {
	var out []string
	for _, r := range reqs {
		out = append(out, r.Key())
	}
	return out
}

var shiftR = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("R")}

// R asks for every card at once: the league once though three cards come
// from it, the club's games, the player's numbers; not the uncached club.
func TestShiftRRefreshesEveryCard(t *testing.T) {
	_, deps, _ := seed(t)
	m := load(t, deps, 120)
	_, cmd := m.Update(shiftR)
	if cmd == nil {
		t.Fatal("R should queue a refresh")
	}
	msg, ok := cmd().(core.RefreshRequestMsg)
	if !ok {
		t.Fatalf("R sent %T", cmd())
	}
	got := reqKeys(msg.Requests)
	want := []string{"competition:eng-premier-league", "team:eng-arsenal", "player:p-saka"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
	for _, r := range msg.Requests {
		if r.Automatic || r.Name == "" {
			t.Errorf("%+v: asked-for refreshes skip the stale check and are named", r)
		}
	}
	if k := m.Keys().Short; k[len(k)-1].Help().Key != "R" {
		t.Error("the footer should offer R")
	}
}

func TestShiftROnAnEmptyBoardSaysSo(t *testing.T) {
	deps := core.Deps{Ctx: ctx, Repos: storagetest.New(t), Theme: styles.Plain(), Favorites: core.NewFavorites(nil)}
	m := load(t, deps, 120)
	_, cmd := m.Update(shiftR)
	if _, ok := cmd().(core.StatusMsg); !ok {
		t.Error("with no cards R should explain, not queue")
	}
}

// A club's games refreshing shows on its card.
func TestAClubCardShowsItsGamesQueued(t *testing.T) {
	_, deps, _ := seed(t)
	m := load(t, deps, 120)
	s, _ := m.Update(core.RefreshQueueMsg{Pending: []core.RefreshRequest{{TeamID: "eng-arsenal"}}})
	if strings.Count(s.View(), "◌ queued") != 1 {
		t.Errorf("only Arsenal's card is waiting:\n%s", s.View())
	}
}

// Without colour a live card has a double border; the selected card keeps
// its heavy one.
func TestLiveCardsAreFramed(t *testing.T) {
	repos, deps, _ := seed(t)
	if out := load(t, deps, 120).View(); strings.Contains(out, "╔") {
		t.Fatalf("nothing's on, so nothing's framed:\n%s", out)
	}
	kickOff(t, repos, models.MatchInPlay)
	out := load(t, deps, 120).View()
	// The league (selected), Arsenal and Saka are all live.
	if got := strings.Count(out, "╔"); got != 2 {
		t.Errorf("%d live frames besides the selected card, want 2:\n%s", got, out)
	}
	if !strings.Contains(out, "┏") {
		t.Errorf("the selected card keeps its heavy border:\n%s", out)
	}
	if !strings.Contains(out, "╭") || !strings.Contains(out, "╰") {
		t.Errorf("the live game's tile is boxed on the strip:\n%s", out)
	}
}

// Stale data: a kicked-off game with no result yet counts as live, an
// old one doesn't.
func TestAKickedOffFixtureCountsAsLive(t *testing.T) {
	repos, deps, _ := seed(t)
	kickOff(t, repos, models.MatchScheduled)
	if got := strings.Count(load(t, deps, 120).View(), "╔"); got != 2 {
		t.Errorf("%d live frames, want 2", got)
	}
}

// In colour the live frames' comets move on every frame, even ones that
// don't move the selected card's.
func TestLiveFramesAnimate(t *testing.T) {
	repos, deps, _ := seed(t)
	kickOff(t, repos, models.MatchInPlay)
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	deps.Theme = styles.Default()
	var s core.Screen = load(t, deps, 120)
	first := s.View()
	if !strings.Contains(ansi.Strip(first), "╭") {
		t.Fatalf("live cards should have a rounded frame:\n%s", ansi.Strip(first))
	}
	for range 3 {
		s, _ = s.Update(core.FrameMsg{})
	}
	moved := s.View()
	if moved == first {
		t.Error("frames should move the comets")
	}
	if ansi.Strip(moved) != ansi.Strip(first) {
		t.Error("the comets should only recolour borders")
	}
}
