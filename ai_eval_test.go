package main

import (
	"math/rand"
	"testing"
	"time"
)

type aiEvaluationStats struct {
	Hands              int
	Tricks             int
	Plays              int
	HeuristicFallbacks int
	Team0Wins          int
	Team1Wins          int
	Team0TotalScore    int
	Team1TotalScore    int
	Elapsed            time.Duration
}

func TestAIEvaluationBaseline(t *testing.T) {
	stats := runAIEvaluation(t, 24, 20260521)
	if stats.Hands != 24 {
		t.Fatalf("expected 24 evaluated hands, got %d", stats.Hands)
	}
	if stats.Tricks == 0 || stats.Plays == 0 {
		t.Fatalf("expected non-zero tricks and plays, got tricks=%d plays=%d", stats.Tricks, stats.Plays)
	}
	t.Logf("AI eval: hands=%d tricks=%d plays=%d heuristicFallbacks=%d team0Wins=%d team1Wins=%d avgTeam0Score=%.1f avgTeam1Score=%.1f elapsed=%s",
		stats.Hands,
		stats.Tricks,
		stats.Plays,
		stats.HeuristicFallbacks,
		stats.Team0Wins,
		stats.Team1Wins,
		float64(stats.Team0TotalScore)/float64(stats.Hands),
		float64(stats.Team1TotalScore)/float64(stats.Hands),
		stats.Elapsed)
}

func runAIEvaluation(t *testing.T, hands int, seed int64) aiEvaluationStats {
	t.Helper()
	start := time.Now()
	rand.Seed(seed)
	rng := rand.New(rand.NewSource(seed))
	stats := aiEvaluationStats{}

	g := &Game{
		Level: [2]Rank{Rank3, Rank3},
		rng:   rng,
	}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, false)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)

	for hand := 0; hand < hands; hand++ {
		g.Dealer = PlayerPosition(rng.Intn(4))
		g.Deal()
		g.RunBiddingPhase()
		if g.TrumpSuit == SuitJoker && g.CurrentBid == nil && len(g.BottomCards) > 0 && !g.BottomCards[0].IsJoker() {
			g.TrumpSuit = g.BottomCards[0].Suit
		}
		g.DiscardBottom()

		g.TrickCount = 0
		g.TeamScore = [2]int{0, 0}
		leadPlayer := g.Dealer
		var lastWinningPlay []Card

		for g.allPlayersHaveCards() {
			level := g.DealerLevel()
			trick := NewTrick(leadPlayer, g.TrumpSuit, level)
			g.CurrentTrick = trick

			currentPlayer := leadPlayer
			for i := 0; i < 4; i++ {
				player := g.Players[currentPlayer]
				cards := aiEvaluationCandidate(player, trick, g)

				leadCards := []Card(nil)
				if trick.PlayerCount() > 0 {
					leadCards = trick.LeadCards()
				}
				otherHands := g.otherHands(player.Position)
				if !ValidatePlay(cards, leadCards, player.Hand, otherHands, g.TrumpSuit, level) {
					stats.HeuristicFallbacks++
					cards = findFirstValidPlay(player.Hand, leadCards, otherHands, g.TrumpSuit, level)
					if len(cards) == 0 {
						cards = aiSafePlay(player, trick, g.TrumpSuit, level)
					}
				}
				if !ValidatePlay(cards, leadCards, player.Hand, otherHands, g.TrumpSuit, level) {
					t.Fatalf("invalid AI play after fallback: hand=%d trick=%d player=%s cards=%v lead=%v trump=%s level=%s",
						hand, g.TrickCount+1, formatPosition(player.Position), cards, leadCards, g.TrumpSuit.String(), LevelDisplayName(level))
				}

				trick.AddPlay(currentPlayer, cards)
				player.RemoveCards(cards)
				stats.Plays++
				currentPlayer = currentPlayer.Next()
			}

			winner := trick.Winner()
			points := trick.Points()
			g.TrickWinner = winner
			g.TeamScore[PlayerTeam(winner)] += points
			lastWinningPlay = append(lastWinningPlay[:0], trick.Plays[winner]...)
			g.TrickCount++
			stats.Tricks++
			leadPlayer = winner
		}

		g.HandleBottomScore(lastWinningPlay)
		stats.Hands++
		stats.Team0TotalScore += g.TeamScore[Team0]
		stats.Team1TotalScore += g.TeamScore[Team1]
		if g.TeamScore[Team0] > g.TeamScore[Team1] {
			stats.Team0Wins++
		} else if g.TeamScore[Team1] > g.TeamScore[Team0] {
			stats.Team1Wins++
		}
	}

	stats.Elapsed = time.Since(start)
	return stats
}

func aiEvaluationCandidate(player *Player, trick *Trick, game *Game) []Card {
	level := game.DealerLevel()
	if trick.PlayerCount() == 0 {
		return aiLead(player, game.TrumpSuit, level, game)
	}
	return aiFollow(player, trick, game.TrumpSuit, level, game)
}
