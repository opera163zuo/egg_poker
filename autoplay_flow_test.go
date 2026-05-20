package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"

	baseui "github.com/smallnest/upgrade_poker/ui"
)

type autoplayProbeUI struct {
	view         baseui.TableView
	log          strings.Builder
	err          error
	actionCount  int
	maxActions   int
	lastTrickLog string
	logTricks    bool
	logActions   bool
	lastAction   string
	lastMessage  string
	messageCount int
}

func (a *autoplayProbeUI) Init() error           { return nil }
func (a *autoplayProbeUI) Run(loop func()) error { loop(); return nil }
func (a *autoplayProbeUI) Close() error          { return nil }
func (a *autoplayProbeUI) ClearMessage()         { a.view.Message = ""; a.view.Buttons = nil }
func (a *autoplayProbeUI) SetPhase(phase baseui.UIPhase) {
	a.view.Phase = phase
}
func (a *autoplayProbeUI) SleepForRedraw(time.Duration) {}

func (a *autoplayProbeUI) Render(view baseui.TableView) {
	a.view = view
	a.logCurrentTrick(view)
}

func (a *autoplayProbeUI) ShowMessage(msg string, buttons []baseui.ButtonSpec) {
	a.view.Message = msg
	a.view.Buttons = buttons
	if strings.TrimSpace(msg) != "" {
		line := fmt.Sprintf("MESSAGE phase=%s %s", phaseName(a.view.Phase), oneLine(msg))
		a.log.WriteString(line + "\n")
		if a.view.Phase == baseui.PhasePlaying {
			if line == a.lastMessage {
				a.messageCount++
			} else {
				a.lastMessage = line
				a.messageCount = 1
			}
			if a.messageCount >= 3 && a.err == nil {
				a.err = fmt.Errorf("repeated play error: %s; last action: %s", line, a.lastAction)
			}
		}
	}
}

func (a *autoplayProbeUI) WaitAction() baseui.UIAction {
	return a.nextAction()
}

func (a *autoplayProbeUI) WaitActionOrTimeout(time.Duration) (baseui.UIAction, bool) {
	return a.nextAction(), false
}

func (a *autoplayProbeUI) nextAction() baseui.UIAction {
	if a.err != nil {
		return baseui.UIAction{Type: baseui.ActionRestart}
	}
	a.actionCount++
	if a.maxActions > 0 && a.actionCount > a.maxActions {
		a.err = fmt.Errorf("autoplay exceeded %d actions at %s", a.maxActions, describeView(a.view))
		return baseui.UIAction{Type: baseui.ActionRestart}
	}

	action, desc, ok := baseui.AutoActionFromView(a.view)
	if !ok {
		a.err = fmt.Errorf("autoplay stuck at %s", describeView(a.view))
		return baseui.UIAction{Type: baseui.ActionRestart}
	}

	line := fmt.Sprintf("AUTO phase=%s trick=%02d %s",
		phaseName(a.view.Phase), a.view.TrickCount+1, desc)
	if action.Type == baseui.ActionPlay && len(action.CardIdx) > 0 {
		line += " cards=" + cardsByIndex(a.view.Players[0].HandCards, action.CardIdx)
	}
	a.lastAction = line
	if a.logActions {
		a.log.WriteString(line + "\n")
	}
	return action
}

func (a *autoplayProbeUI) logCurrentTrick(view baseui.TableView) {
	if !a.logTricks {
		return
	}
	if view.Phase != baseui.PhasePlaying || len(view.CurrentTrick) == 0 {
		return
	}
	summary := trickSummary(view)
	if summary == "" || summary == a.lastTrickLog {
		return
	}
	a.lastTrickLog = summary
	a.log.WriteString(fmt.Sprintf("TRICK %02d %s\n", view.TrickCount+1, summary))
}

func TestAutoplayFullHandFlow(t *testing.T) {
	rand.Seed(20260520)
	ui := &autoplayProbeUI{maxActions: 300, logTricks: true, logActions: true}
	g := NewGame(ui)
	g.rng = rand.New(rand.NewSource(20260520))
	g.Dealer = PositionSouth

	if restarted := g.DealAnimated(); restarted {
		t.Fatalf("deal restarted: %v\n%s", ui.err, ui.log.String())
	}
	if ui.err != nil {
		t.Fatalf("deal failed: %v\n%s", ui.err, ui.log.String())
	}

	if restarted := g.DiscardBottom(); restarted {
		t.Fatalf("discard restarted: %v\n%s", ui.err, ui.log.String())
	}
	if ui.err != nil {
		t.Fatalf("discard failed: %v\n%s", ui.err, ui.log.String())
	}

	if restarted := g.PlayHand(); restarted {
		t.Fatalf("play restarted: %v\n%s", ui.err, ui.log.String())
	}
	if ui.err != nil {
		t.Fatalf("play failed: %v\n%s", ui.err, ui.log.String())
	}
	if g.TrickCount <= 0 || g.TrickCount > 52 {
		t.Fatalf("expected 1..52 completed tricks, got %d\n%s", g.TrickCount, ui.log.String())
	}
	for _, player := range g.Players {
		if len(player.Hand) != 0 {
			t.Fatalf("%s still has %d cards after autoplay\n%s", player.Name, len(player.Hand), ui.log.String())
		}
	}
	t.Logf("\n%s", ui.log.String())
	t.Logf("autoplay completed: tricks=%d score=%v dealer=%s trump=%s",
		g.TrickCount, g.TeamScore, formatPosition(g.Dealer), g.TrumpSuit.String())
}

func TestAutoplayFullMatchFlow(t *testing.T) {
	rand.Seed(20260521)
	ui := &autoplayProbeUI{maxActions: 5000}
	g := NewGame(ui)
	g.rng = rand.New(rand.NewSource(20260521))
	g.Dealer = PositionSouth
	g.Phase = PhaseDealing

	const maxHands = 120
	for hand := 1; g.Phase != PhaseGameOver && hand <= maxHands; hand++ {
		startLevel := g.Level
		startDealer := g.Dealer

		if restarted := g.DealAnimated(); restarted {
			t.Fatalf("hand %d deal restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if restarted := g.DiscardBottom(); restarted {
			t.Fatalf("hand %d discard restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if restarted := g.PlayHand(); restarted {
			t.Fatalf("hand %d play restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if ui.err != nil {
			t.Fatalf("hand %d autoplay failed: %v\n%s", hand, ui.err, ui.log.String())
		}

		t.Logf("hand=%02d dealer=%s start=[%s,%s] end=[%s,%s] tricks=%d score=%v nextDealer=%s phase=%v",
			hand,
			formatPosition(startDealer),
			LevelDisplayName(startLevel[Team0]),
			LevelDisplayName(startLevel[Team1]),
			LevelDisplayName(g.Level[Team0]),
			LevelDisplayName(g.Level[Team1]),
			g.TrickCount,
			g.TeamScore,
			formatPosition(g.Dealer),
			g.Phase,
		)
	}

	if g.Phase != PhaseGameOver {
		t.Fatalf("match did not finish within %d hands: levels=[%s,%s] phase=%v\n%s",
			maxHands,
			LevelDisplayName(g.Level[Team0]),
			LevelDisplayName(g.Level[Team1]),
			g.Phase,
			ui.log.String())
	}
	t.Logf("match completed: hands=%d levels=[%s,%s] winnerPhase=%v",
		g.handsPlayed,
		LevelDisplayName(g.Level[Team0]),
		LevelDisplayName(g.Level[Team1]),
		g.Phase)
}

func TestAutoplayFlowTestModeCoversEveryLevel(t *testing.T) {
	rand.Seed(20260522)
	ui := &autoplayProbeUI{maxActions: 2500}
	g := NewGame(ui)
	g.SetFlowTestMode(true)
	g.rng = rand.New(rand.NewSource(20260522))
	g.Dealer = PositionSouth
	g.Phase = PhaseDealing

	seen := map[Rank]bool{}
	const maxHands = 20
	for hand := 1; g.Phase != PhaseGameOver && hand <= maxHands; hand++ {
		seen[g.Level[Team0]] = true
		seen[g.Level[Team1]] = true
		startLevel := g.Level

		if restarted := g.DealAnimated(); restarted {
			t.Fatalf("hand %d deal restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if restarted := g.DiscardBottom(); restarted {
			t.Fatalf("hand %d discard restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if restarted := g.PlayHand(); restarted {
			t.Fatalf("hand %d play restarted: %v\n%s", hand, ui.err, ui.log.String())
		}
		if ui.err != nil {
			t.Fatalf("hand %d autoplay failed: %v\n%s", hand, ui.err, ui.log.String())
		}

		want := NextLevel(startLevel[Team0])
		if g.Level[Team0] != want || g.Level[Team1] != want {
			t.Fatalf("hand %d flow-test levels = [%s,%s], want both %s",
				hand,
				LevelDisplayName(g.Level[Team0]),
				LevelDisplayName(g.Level[Team1]),
				LevelDisplayName(want))
		}
	}

	required := []Rank{
		Rank2, Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9,
		Rank10, RankJ, RankQ, RankK, RankA,
	}
	for _, rank := range required {
		if !seen[rank] {
			t.Fatalf("flow-test did not play level %s; seen=%v", LevelDisplayName(rank), seen)
		}
	}
	if g.Phase != PhaseGameOver {
		t.Fatalf("flow-test match did not finish within %d hands: levels=[%s,%s]",
			maxHands,
			LevelDisplayName(g.Level[Team0]),
			LevelDisplayName(g.Level[Team1]))
	}
}

func phaseName(phase baseui.UIPhase) string {
	switch phase {
	case baseui.PhaseWelcome:
		return "welcome"
	case baseui.PhaseDealing:
		return "dealing"
	case baseui.PhaseBidding:
		return "bidding"
	case baseui.PhaseDiscard:
		return "discard"
	case baseui.PhasePlaying:
		return "playing"
	case baseui.PhaseWaitTrick:
		return "wait_trick"
	case baseui.PhaseHandResult:
		return "hand_result"
	case baseui.PhaseGameOver:
		return "game_over"
	default:
		return fmt.Sprintf("phase_%d", phase)
	}
}

func describeView(view baseui.TableView) string {
	return fmt.Sprintf("phase=%s trick=%d waiting=%v hand=%d bids=%d buttons=%d message=%q current=%s handCards=%s hint=%v",
		phaseName(view.Phase),
		view.TrickCount,
		view.WaitingForHuman,
		len(view.Players[0].HandCards),
		len(view.BidChoices),
		len(view.Buttons),
		oneLine(view.Message),
		trickSummary(view),
		cardLabels(view.Players[0].HandCards),
		view.HintCardIdx,
	)
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func cardsByIndex(cards []baseui.CardView, indices []int) string {
	labels := make([]string, 0, len(indices))
	for _, idx := range indices {
		if idx < 0 || idx >= len(cards) {
			labels = append(labels, fmt.Sprintf("#%d?", idx))
			continue
		}
		labels = append(labels, cards[idx].Label)
	}
	return "[" + strings.Join(labels, " ") + "]"
}

func cardLabels(cards []baseui.CardView) string {
	labels := make([]string, 0, len(cards))
	for _, card := range cards {
		labels = append(labels, card.Label)
	}
	return "[" + strings.Join(labels, " ") + "]"
}

func trickSummary(view baseui.TableView) string {
	parts := make([]string, 0, 4)
	for _, player := range view.Players {
		if player.Position == "" {
			continue
		}
		cards := view.CurrentTrick[player.Position]
		if len(cards) == 0 {
			continue
		}
		labels := make([]string, 0, len(cards))
		for _, card := range cards {
			labels = append(labels, card.Label)
		}
		parts = append(parts, fmt.Sprintf("%s=[%s]", player.Position, strings.Join(labels, " ")))
	}
	return strings.Join(parts, " ")
}
