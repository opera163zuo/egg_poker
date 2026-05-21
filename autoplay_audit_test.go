package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type autoplayAuditRecorder struct {
	maxTricks int
	tricks    int
	plays     int
	hands     int
	log       strings.Builder
	problems  []string
}

func TestUIAutoplayAudit300Tricks(t *testing.T) {
	runUIAutoplayAudit(t, 300, 20260521300, filepath.Join("docs", "autoplay_audit_300_tricks.log"))
}

func TestUIAutoplayAudit500Tricks(t *testing.T) {
	runUIAutoplayAudit(t, 500, 20260521500, filepath.Join("docs", "autoplay_audit_500_tricks.log"))
}

func runUIAutoplayAudit(t *testing.T, targetTricks int, seed int64, logPath string) {
	t.Helper()
	rand.Seed(seed)

	audit := &autoplayAuditRecorder{maxTricks: targetTricks}
	audit.log.WriteString(fmt.Sprintf("UI autoplay audit seed=%d target_tricks=%d\n", seed, targetTricks))
	defer audit.writeLog(t, logPath)

	const maxMatches = 5
	const maxHandsPerMatch = 30
	for match := 1; audit.tricks < targetTricks && match <= maxMatches; match++ {
		matchSeed := seed + int64(match-1)
		ui := &autoplayProbeUI{maxActions: 50000}
		g := NewGame(ui)
		g.rng = rand.New(rand.NewSource(matchSeed))
		g.Dealer = PositionSouth
		g.Phase = PhaseDealing
		g.playAudit = audit.recordPlay
		g.trickAudit = audit.recordTrick

		audit.log.WriteString(fmt.Sprintf("MATCH %02d seed=%d\n", match, matchSeed))
		for hand := 1; audit.tricks < targetTricks && g.Phase != PhaseGameOver && hand <= maxHandsPerMatch; hand++ {
			audit.hands++
			if restarted := g.DealAnimated(); restarted {
				t.Fatalf("match %d hand %d deal restarted: %v\n%s", match, hand, ui.err, ui.log.String())
			}
			if restarted := g.DiscardBottom(); restarted {
				t.Fatalf("match %d hand %d discard restarted: %v\n%s", match, hand, ui.err, ui.log.String())
			}
			if restarted := g.PlayHand(); restarted {
				t.Fatalf("match %d hand %d play restarted: %v\n%s", match, hand, ui.err, ui.log.String())
			}
			if ui.err != nil {
				t.Fatalf("match %d hand %d autoplay failed: %v\n%s", match, hand, ui.err, ui.log.String())
			}
		}
	}

	if audit.tricks < targetTricks {
		t.Fatalf("only audited %d/%d tricks in %d hands", audit.tricks, targetTricks, audit.hands)
	}
	if len(audit.problems) > 0 {
		t.Fatalf("autoplay audit found %d rule issues; see %s\n%s", len(audit.problems), logPath, strings.Join(audit.problems, "\n"))
	}
	t.Logf("audited %d tricks / %d plays across %d hands; log written to %s", audit.tricks, audit.plays, audit.hands, logPath)
}

func (a *autoplayAuditRecorder) recordPlay(e playAuditEvent) {
	if a.tricks >= a.maxTricks {
		return
	}
	a.plays++
	issues := auditPlayEvent(e)
	if len(issues) == 0 {
		return
	}
	for _, issue := range issues {
		line := fmt.Sprintf("ISSUE hand=%02d trick=%02d player=%s %s played=%s lead=%s hand=%s",
			e.HandNumber,
			e.TrickNumber,
			formatPosition(e.Player),
			issue,
			cardsAuditString(e.Played),
			cardsAuditString(e.LeadCards),
			cardsAuditString(e.HandBefore),
		)
		a.problems = append(a.problems, line)
		a.log.WriteString(line + "\n")
	}
}

func (a *autoplayAuditRecorder) recordTrick(e trickAuditEvent) {
	if a.tricks >= a.maxTricks {
		return
	}
	a.tricks++
	a.log.WriteString(fmt.Sprintf("TRICK global=%03d hand=%02d trick=%02d trump=%s level=%s lead=%s winner=%s points=%d",
		a.tricks,
		e.HandNumber,
		e.TrickNumber,
		e.TrumpSuit.String(),
		LevelDisplayName(e.Level),
		formatPosition(e.LeadPlayer),
		formatPosition(e.Winner),
		e.Points,
	))
	pos := e.LeadPlayer
	for i := 0; i < 4; i++ {
		cards := e.Plays[pos]
		a.log.WriteString(fmt.Sprintf(" | %s:%s", formatPosition(pos), cardsAuditString(cards)))
		pos = pos.Next()
	}
	a.log.WriteString("\n")
	if issue := auditTrickWinner(e); issue != "" {
		line := fmt.Sprintf("ISSUE hand=%02d trick=%02d %s", e.HandNumber, e.TrickNumber, issue)
		a.problems = append(a.problems, line)
		a.log.WriteString(line + "\n")
	}
}

func (a *autoplayAuditRecorder) writeLog(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("create audit log dir: %v", err)
	}
	summary := fmt.Sprintf("SUMMARY tricks=%d plays=%d hands=%d issues=%d\n", a.tricks, a.plays, a.hands, len(a.problems))
	if err := os.WriteFile(path, []byte(a.log.String()+summary), 0644); err != nil {
		t.Fatalf("write audit log: %v", err)
	}
}

func auditPlayEvent(e playAuditEvent) []string {
	if len(e.LeadCards) == 0 {
		return nil
	}
	var issues []string
	if len(e.Played) != len(e.LeadCards) {
		issues = append(issues, fmt.Sprintf("wrong-card-count want=%d got=%d", len(e.LeadCards), len(e.Played)))
	}
	leadSuit := EffectiveSuit(e.LeadCards[0], e.TrumpSuit, e.Level)
	handLeadSuit := cardsOfEffectiveSuit(e.HandBefore, leadSuit, e.TrumpSuit, e.Level)
	playedLeadSuit := cardsOfEffectiveSuit(e.Played, leadSuit, e.TrumpSuit, e.Level)
	if len(handLeadSuit) > 0 {
		required := min(len(handLeadSuit), len(e.LeadCards))
		if len(playedLeadSuit) < required {
			issues = append(issues, fmt.Sprintf("failed-follow-suit need=%d got=%d", required, len(playedLeadSuit)))
		}
		if len(handLeadSuit) > len(e.LeadCards) && !validateForcedFollowStructure(AnalyzePlay(e.LeadCards, e.TrumpSuit, e.Level), playedLeadSuit, handLeadSuit, e.TrumpSuit, e.Level) {
			issues = append(issues, "failed-forced-shape-priority")
		}
		return issues
	}
	if isAllTrump(e.Played, e.TrumpSuit, e.Level) {
		if !satisfiesTrumpCover(e.Played, e.LeadCards, e.TrumpSuit, e.Level) && hasRequiredTrumpCover(e.HandBefore, e.LeadCards, e.TrumpSuit, e.Level) {
			issues = append(issues, "failed-required-trump-cover-shape")
		}
		return issues
	}
	if hasRequiredTrumpCover(e.HandBefore, e.LeadCards, e.TrumpSuit, e.Level) {
		issues = append(issues, "missed-required-trump-cover")
	}
	return issues
}

func auditTrickWinner(e trickAuditEvent) string {
	leadCards := e.Plays[e.LeadPlayer]
	winnerCards := e.Plays[e.Winner]
	if len(leadCards) == 0 || len(winnerCards) == 0 {
		return "missing lead or winner play"
	}
	if e.Winner == e.LeadPlayer {
		return ""
	}
	leadSuit := EffectiveSuit(leadCards[0], e.TrumpSuit, e.Level)
	leadIsTrump := isAllTrump(leadCards, e.TrumpSuit, e.Level)
	if !playCanTakeTrick(winnerCards, leadSuit, e.TrumpSuit, e.Level) {
		return fmt.Sprintf("winner-cannot-take winner=%s cards=%s", formatPosition(e.Winner), cardsAuditString(winnerCards))
	}
	if !playMatchesLeadStructure(winnerCards, leadCards, leadIsTrump, e.TrumpSuit, e.Level) {
		return fmt.Sprintf("winner-shape-mismatch winner=%s cards=%s lead=%s", formatPosition(e.Winner), cardsAuditString(winnerCards), cardsAuditString(leadCards))
	}
	return ""
}

func cardsOfEffectiveSuit(cards []Card, suit Suit, trumpSuit Suit, level Rank) []Card {
	result := make([]Card, 0)
	for _, c := range cards {
		if EffectiveSuit(c, trumpSuit, level) == suit {
			result = append(result, c)
		}
	}
	return result
}

func cardsAuditString(cards []Card) string {
	if len(cards) == 0 {
		return "[]"
	}
	parts := make([]string, 0, len(cards))
	for _, c := range cards {
		parts = append(parts, c.String())
	}
	return "[" + strings.Join(parts, " ") + "]"
}
