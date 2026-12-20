package dashboard

import (
	"github.com/JohnSBarden/footui/internal/data/models"
	"github.com/JohnSBarden/footui/internal/tui/core"
)

// live reports whether a card's league or team has a game on now. The
// strip holds every card's current games, live ones included.
func (m *Model) live(c Card) bool {
	if c.Missing {
		return false
	}
	t := now()
	for _, g := range m.strip.Matches {
		if !g.Live(t) {
			continue
		}
		switch {
		case c.Group == GroupLeagues || c.Group == GroupTournaments:
			if g.CompetitionID == c.Competition.ID {
				return true
			}
		case c.Team.ID != "" && g.Involves(c.Team.ID):
			return true
		}
	}
	return false
}

// refreshAll is every card's refresh: each league's table, and a club's,
// player's or nation's games and numbers too, each once.
func (m *Model) refreshAll() []core.RefreshRequest {
	var reqs []core.RefreshRequest
	seen := map[string]bool{}
	add := func(r core.RefreshRequest) {
		if !seen[r.Key()] {
			seen[r.Key()] = true
			reqs = append(reqs, r)
		}
	}
	comp := func(c Card) {
		if c.Competition.ID != "" {
			add(core.RefreshRequest{CompetitionID: c.Competition.ID, Name: c.Competition.Name})
		}
	}
	for _, c := range m.cards {
		switch {
		case c.Missing:
		case c.Group == GroupNations:
			add(core.RefreshRequest{TeamID: c.Team.ID, Name: c.Team.Label()})
		case c.Kind == models.FavoriteCompetition:
			comp(c)
		case c.Kind == models.FavoriteTeam:
			comp(c)
			add(core.RefreshRequest{TeamID: c.Team.ID, Name: c.Team.Name})
		case c.Kind == models.FavoritePlayer:
			comp(c)
			add(core.RefreshRequest{PlayerID: c.Player.ID, Name: c.Player.Name})
		}
	}
	return reqs
}
