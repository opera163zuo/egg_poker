package main

import (
	"math/rand"
	"testing"
	"time"

	baseui "github.com/opera163zuo/egg_poker/ui"
)

type autoplayProbeUI struct {
	view       baseui.TableView
	err        error
	actions    int
	maxActions int
}

func (a *autoplayProbeUI) Init() error           { return nil }
func (a *autoplayProbeUI) Run(loop func()) error { loop(); return nil }
func (a *autoplayProbeUI) Close() error          { return nil }
func (a *autoplayProbeUI) ClearMessage()         { a.view.Message = ""; a.view.Buttons = nil }
func (a *autoplayProbeUI) Render(view baseui.TableView) {
	a.view = view
}
func (a *autoplayProbeUI) ShowMessage(msg string, buttons []baseui.ButtonSpec) {
	a.view.Message = msg
	a.view.Buttons = buttons
}
func (a *autoplayProbeUI) SetPhase(phase baseui.UIPhase) {
	a.view.Phase = phase
}
func (a *autoplayProbeUI) SleepForRedraw(time.Duration) {}
func (a *autoplayProbeUI) WaitAction() baseui.UIAction {
	return a.nextAction()
}
func (a *autoplayProbeUI) WaitActionOrTimeout(time.Duration) (baseui.UIAction, bool) {
	return a.nextAction(), false
}
func (a *autoplayProbeUI) nextAction() baseui.UIAction {
	a.actions++
	if a.maxActions > 0 && a.actions > a.maxActions {
		a.err = errAutoplayLimit
		return baseui.UIAction{Type: baseui.ActionRestart}
	}
	action, _, ok := baseui.AutoActionFromView(a.view)
	if !ok {
		a.err = errAutoplayStuck
		return baseui.UIAction{Type: baseui.ActionRestart}
	}
	return action
}

var (
	errAutoplayLimit = testError("autoplay exceeded action limit")
	errAutoplayStuck = testError("autoplay stuck")
)

type testError string

func (e testError) Error() string { return string(e) }

func TestGuandanDeckAndDeal(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 108 {
		t.Fatalf("NewDeck len=%d, want 108", len(deck))
	}

	seen := map[Card]bool{}
	for _, card := range deck {
		if seen[card] {
			t.Fatalf("duplicate physical card: %v copy=%d", card, card.Copy)
		}
		seen[card] = true
	}

	g := NewGame(nil)
	g.rng = rand.New(rand.NewSource(7))
	g.Deal()
	for _, player := range g.Players {
		if len(player.Hand) != 27 {
			t.Fatalf("%s hand=%d, want 27", player.Name, len(player.Hand))
		}
	}
	if len(g.BottomCards) != 0 {
		t.Fatalf("Guandan should not have bottom cards, got %d", len(g.BottomCards))
	}
}

func TestGuandanPlayRecognition(t *testing.T) {
	level := Rank5
	tests := []struct {
		name  string
		cards []Card
		kind  GuandanPlayKind
	}{
		{"single", []Card{{Suit: SuitSpade, Rank: RankA}}, PlaySingle},
		{"pair", []Card{{Suit: SuitSpade, Rank: Rank9, Copy: 0}, {Suit: SuitHeart, Rank: Rank9, Copy: 1}}, PlayPair},
		{"full house", []Card{
			{Suit: SuitSpade, Rank: RankK}, {Suit: SuitHeart, Rank: RankK}, {Suit: SuitClub, Rank: RankK},
			{Suit: SuitSpade, Rank: Rank8}, {Suit: SuitDiamond, Rank: Rank8},
		}, PlayFullHouse},
		{"straight", []Card{
			{Suit: SuitSpade, Rank: Rank6}, {Suit: SuitHeart, Rank: Rank7}, {Suit: SuitClub, Rank: Rank8},
			{Suit: SuitDiamond, Rank: Rank9}, {Suit: SuitSpade, Rank: Rank10},
		}, PlayStraight},
		{"pair straight", []Card{
			{Suit: SuitSpade, Rank: Rank6}, {Suit: SuitHeart, Rank: Rank6},
			{Suit: SuitSpade, Rank: Rank7}, {Suit: SuitHeart, Rank: Rank7},
			{Suit: SuitSpade, Rank: Rank8}, {Suit: SuitHeart, Rank: Rank8},
		}, PlayPairStraight},
		{"steel plate", []Card{
			{Suit: SuitSpade, Rank: RankJ}, {Suit: SuitHeart, Rank: RankJ}, {Suit: SuitClub, Rank: RankJ},
			{Suit: SuitSpade, Rank: RankQ}, {Suit: SuitHeart, Rank: RankQ}, {Suit: SuitClub, Rank: RankQ},
		}, PlayTripleStraight},
		{"bomb", []Card{
			{Suit: SuitSpade, Rank: Rank4}, {Suit: SuitHeart, Rank: Rank4}, {Suit: SuitClub, Rank: Rank4}, {Suit: SuitDiamond, Rank: Rank4},
		}, PlayBomb},
		{"straight flush", []Card{
			{Suit: SuitSpade, Rank: Rank6}, {Suit: SuitSpade, Rank: Rank7}, {Suit: SuitSpade, Rank: Rank8},
			{Suit: SuitSpade, Rank: Rank9}, {Suit: SuitSpade, Rank: Rank10},
		}, PlayStraightFlush},
		{"joker bomb", []Card{
			{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0}, {Suit: SuitJoker, Rank: RankSmallJoker, Copy: 1},
			{Suit: SuitJoker, Rank: RankBigJoker, Copy: 0}, {Suit: SuitJoker, Rank: RankBigJoker, Copy: 1},
		}, PlayJokerBomb},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			play, ok := AnalyzeGuandanPlay(tt.cards, level)
			if !ok {
				t.Fatalf("expected valid play")
			}
			if play.Kind != tt.kind {
				t.Fatalf("kind=%s, want %s", play.Kind, tt.kind)
			}
		})
	}
}

func TestHeartLevelWildcard(t *testing.T) {
	level := Rank7
	wild := Card{Suit: SuitHeart, Rank: Rank7}
	if !IsWildCard(wild, level) {
		t.Fatal("heart level card should be wildcard")
	}

	play, ok := AnalyzeGuandanPlay([]Card{
		{Suit: SuitSpade, Rank: Rank9},
		{Suit: SuitClub, Rank: Rank9},
		wild,
	}, level)
	if !ok || play.Kind != PlayTriple || play.Rank != Rank9 {
		t.Fatalf("wildcard should complete triple 9, got %#v ok=%v", play, ok)
	}

	flush, ok := AnalyzeGuandanPlay([]Card{
		{Suit: SuitSpade, Rank: Rank8},
		{Suit: SuitSpade, Rank: Rank9},
		{Suit: SuitSpade, Rank: Rank10},
		{Suit: SuitSpade, Rank: RankJ},
		wild,
	}, level)
	if !ok || flush.Kind != PlayStraightFlush {
		t.Fatalf("wildcard should complete straight flush, got %#v ok=%v", flush, ok)
	}
}

func TestGuandanComparison(t *testing.T) {
	level := Rank6
	lowPair := []Card{{Suit: SuitSpade, Rank: Rank9}, {Suit: SuitHeart, Rank: Rank9}}
	highPair := []Card{{Suit: SuitSpade, Rank: Rank10}, {Suit: SuitHeart, Rank: Rank10}}
	if !GuandanCanBeat(highPair, lowPair, level) {
		t.Fatal("higher pair should beat lower pair")
	}

	single := []Card{{Suit: SuitSpade, Rank: RankA}}
	bomb := []Card{
		{Suit: SuitSpade, Rank: Rank3}, {Suit: SuitHeart, Rank: Rank3}, {Suit: SuitClub, Rank: Rank3}, {Suit: SuitDiamond, Rank: Rank3},
	}
	if !GuandanCanBeat(bomb, single, level) {
		t.Fatal("bomb should beat a normal play")
	}

	levelSingle := []Card{{Suit: SuitClub, Rank: Rank6}}
	aceSingle := []Card{{Suit: SuitSpade, Rank: RankA}}
	if !GuandanCanBeat(levelSingle, aceSingle, level) {
		t.Fatal("current level rank should beat ace as a single")
	}
}

func TestGuandanUpgradeResults(t *testing.T) {
	g := NewGame(nil)
	g.Dealer = PositionSouth
	g.Level = [2]Rank{Rank2, Rank2}
	g.handsPlayed = 1
	g.finishOrder = []PlayerPosition{PositionSouth, PositionNorth, PositionWest, PositionEast}
	if restarted := g.HandleUpgrade(); restarted {
		t.Fatal("unexpected restart")
	}
	if g.Level[Team0] != Rank5 {
		t.Fatalf("double-up should raise Team0 from 2 to 5, got %s", LevelDisplayName(g.Level[Team0]))
	}
	if g.Dealer != PositionSouth {
		t.Fatalf("next first player should be first finisher, got %s", formatPosition(g.Dealer))
	}
}

func TestGuandanAutoplayFullHand(t *testing.T) {
	ui := &autoplayProbeUI{maxActions: 800}
	g := NewGame(ui)
	g.rng = rand.New(rand.NewSource(20260522))
	g.Dealer = PositionSouth

	if restarted := g.DealAnimated(); restarted {
		t.Fatalf("deal restarted: %v", ui.err)
	}
	if restarted := g.PlayHand(); restarted {
		t.Fatalf("play restarted: %v", ui.err)
	}
	if ui.err != nil {
		t.Fatalf("autoplay failed: %v", ui.err)
	}
	if len(g.finishOrder) != 4 {
		t.Fatalf("finish order len=%d, want 4", len(g.finishOrder))
	}
	if g.CurrentTrick != nil {
		t.Fatalf("current trick should be collected after the hand ends, got %d visible plays", len(g.CurrentTrick.Plays))
	}
	remaining := 0
	for _, player := range g.Players {
		if len(player.Hand) > 0 {
			remaining++
		}
	}
	if remaining > 1 {
		t.Fatalf("only the last player may keep cards, got %d players with cards", remaining)
	}
}
