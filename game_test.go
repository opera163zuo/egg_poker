package main

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	baseui "github.com/smallnest/upgrade_poker/ui"
)

type scriptedUI struct {
	actions []baseui.UIAction
	view    baseui.TableView
	message string
	buttons []baseui.ButtonSpec
}

func (s *scriptedUI) Init() error                  { return nil }
func (s *scriptedUI) Run(loop func()) error        { loop(); return nil }
func (s *scriptedUI) Close() error                 { return nil }
func (s *scriptedUI) Render(view baseui.TableView) { s.view = view }
func (s *scriptedUI) ShowMessage(msg string, buttons []baseui.ButtonSpec) {
	s.message = msg
	s.buttons = buttons
}
func (s *scriptedUI) ClearMessage() { s.message = ""; s.buttons = nil }
func (s *scriptedUI) SetPhase(phase baseui.UIPhase) {
	s.view.Phase = phase
}
func (s *scriptedUI) SleepForRedraw(time.Duration) {}
func (s *scriptedUI) WaitAction() baseui.UIAction {
	if len(s.actions) == 0 {
		return baseui.UIAction{Type: baseui.ActionPass}
	}
	action := s.actions[0]
	s.actions = s.actions[1:]
	return action
}
func (s *scriptedUI) WaitActionOrTimeout(time.Duration) (baseui.UIAction, bool) {
	return s.WaitAction(), false
}

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 216 {
		t.Errorf("Expected 216 cards, got %d", len(deck))
	}
}

func TestDeal(t *testing.T) {
	g := NewGame(nil)
	g.Deal()

	totalCards := 0
	for _, p := range g.Players {
		if len(p.Hand) != 52 {
			t.Errorf("Expected 52 cards per player, got %d", len(p.Hand))
		}
		totalCards += len(p.Hand)
	}
	totalCards += len(g.BottomCards)
	if totalCards != 216 {
		t.Errorf("Expected 216 total cards, got %d", totalCards)
	}
	if len(g.BottomCards) != 8 {
		t.Errorf("Expected 8 bottom cards, got %d", len(g.BottomCards))
	}
}

func TestTrumpDetection(t *testing.T) {
	// When playing level 10, heart is trump
	level := Rank10
	trumpSuit := SuitHeart

	// Big joker is always trump
	if !IsTrump(Card{Suit: SuitJoker, Rank: RankBigJoker}, trumpSuit, level) {
		t.Error("Big joker should be trump")
	}
	// Small joker is always trump
	if !IsTrump(Card{Suit: SuitJoker, Rank: RankSmallJoker}, trumpSuit, level) {
		t.Error("Small joker should be trump")
	}
	// Level rank of any suit is trump
	if !IsTrump(Card{Suit: SuitSpade, Rank: Rank10}, trumpSuit, level) {
		t.Error("Level rank of any suit should be trump")
	}
	// 2 is always a permanent trump
	if !IsTrump(Card{Suit: SuitClub, Rank: Rank2}, trumpSuit, level) {
		t.Error("2 should be a permanent trump")
	}
	// Trump suit cards are trump
	if !IsTrump(Card{Suit: SuitHeart, Rank: Rank7}, trumpSuit, level) {
		t.Error("Trump suit cards should be trump")
	}
	// Non-trump suit non-level card is not trump
	if IsTrump(Card{Suit: SuitSpade, Rank: Rank7}, trumpSuit, level) {
		t.Error("Non-trump suit non-level card should not be trump")
	}
}

func TestTrumpOrder(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	bigJoker := Card{Suit: SuitJoker, Rank: RankBigJoker}
	smallJoker := Card{Suit: SuitJoker, Rank: RankSmallJoker}
	mainLevel := Card{Suit: SuitHeart, Rank: Rank10}
	offLevel := Card{Suit: SuitSpade, Rank: Rank10}
	main2 := Card{Suit: SuitHeart, Rank: Rank2}
	off2 := Card{Suit: SuitClub, Rank: Rank2}
	trump2 := Card{Suit: SuitHeart, Rank: Rank2}
	trumpA := Card{Suit: SuitHeart, Rank: RankA}

	cases := []struct {
		a, b     Card
		expected int // 1 if a > b
	}{
		{bigJoker, smallJoker, 1},
		{smallJoker, mainLevel, 1},
		{mainLevel, offLevel, 1},
		{offLevel, main2, 1},
		{main2, off2, 1},
		{off2, trumpA, 1},
		{trump2, trumpA, 1},
	}

	for _, c := range cases {
		result := CompareCards(c.a, c.b, trumpSuit, level, trumpSuit)
		if result != c.expected {
			t.Errorf("CompareCards(%v, %v) = %d, expected %d", c.a, c.b, result, c.expected)
		}
	}
}

func TestCompareNonTrump(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	spadeA := Card{Suit: SuitSpade, Rank: RankA}
	spadeK := Card{Suit: SuitSpade, Rank: RankK}
	clubA := Card{Suit: SuitClub, Rank: RankA}

	// Same suit: A > K
	if CompareCards(spadeA, spadeK, trumpSuit, level, SuitSpade) != 1 {
		t.Error("Spade A should beat Spade K")
	}
	// Different non-trump suits: lead suit wins
	if CompareCards(spadeA, clubA, trumpSuit, level, SuitSpade) != 1 {
		t.Error("Lead suit A should beat off-suit A")
	}
	// Trump beats non-trump
	trumpA := Card{Suit: SuitHeart, Rank: RankA}
	if CompareCards(trumpA, spadeA, trumpSuit, level, SuitSpade) != 1 {
		t.Error("Trump should beat non-trump")
	}
}

func TestCardPoints(t *testing.T) {
	c5 := Card{Rank: Rank5}
	if c5.Points() != 5 {
		t.Error("5 should be 5 points")
	}
	c10 := Card{Rank: Rank10}
	if c10.Points() != 10 {
		t.Error("10 should be 10 points")
	}
	ck := Card{Rank: RankK}
	if ck.Points() != 10 {
		t.Error("K should be 10 points")
	}
	ca := Card{Rank: RankA}
	if ca.Points() != 0 {
		t.Error("A should be 0 points")
	}
}

func TestValidateLeadingPlay(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	// Single card is always valid
	single := []Card{{Suit: SuitSpade, Rank: RankA}}
	if !ValidatePlay(single, nil, single, nil, trumpSuit, level) {
		t.Error("Single card lead should be valid")
	}

	// Cards of different suits are invalid
	mixed := []Card{
		{Suit: SuitSpade, Rank: RankA},
		{Suit: SuitClub, Rank: RankK},
	}
	if ValidatePlay(mixed, nil, mixed, nil, trumpSuit, level) {
		t.Error("Mixed suit lead should be invalid")
	}
}

func TestAIPlayNoCrash(t *testing.T) {
	// Simulate a full game with 4 AI players to ensure no panics
	rng := rand.New(rand.NewSource(42))

	g := &Game{
		Level: [2]Rank{Rank3, Rank3},
		rng:   rng,
	}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, false) // All AI
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)
	g.Dealer = PlayerPosition(rng.Intn(4))

	// Play a few hands
	for hand := 0; hand < 3; hand++ {
		g.Deal()
		g.RunBiddingPhase()
		if g.TrumpSuit == SuitJoker && g.CurrentBid == nil {
			g.TrumpSuit = SuitHeart // fallback for no-trump games in test
		}
		g.DiscardBottom()

		g.TrickCount = 0
		g.TeamScore = [2]int{0, 0}
		leadPlayer := g.Dealer

		for g.allPlayersHaveCards() {
			level := g.DealerLevel()
			trick := NewTrick(leadPlayer, g.TrumpSuit, level)
			g.CurrentTrick = trick

			currentPlayer := leadPlayer
			for i := 0; i < 4; i++ {
				player := g.Players[currentPlayer]
				var cards []Card
				if trick.PlayerCount() == 0 {
					cards = aiLead(player, g.TrumpSuit, level, g)
				} else {
					cards = aiFollow(player, trick, g.TrumpSuit, level, g)
				}

				// Validate
				var leadCards []Card
				if trick.PlayerCount() > 0 {
					leadCards = trick.LeadCards()
				}
				otherHands := make([][]Card, 0, 3)
				for j := range g.Players {
					if j != int(player.Position) {
						otherHands = append(otherHands, g.Players[j].Hand)
					}
				}
				if !ValidatePlay(cards, leadCards, player.Hand, otherHands, g.TrumpSuit, level) {
					cards = aiSafePlay(player, trick, g.TrumpSuit, level)
				}

				trick.AddPlay(currentPlayer, cards)
				player.RemoveCards(cards)
				currentPlayer = currentPlayer.Next()
			}

			winner := trick.Winner()
			points := trick.Points()
			winnerTeam := PlayerTeam(winner)
			g.TeamScore[winnerTeam] += points
			g.TrickCount++
			leadPlayer = winner
		}

		fmt.Printf("Hand %d: Team0=%d Team1=%d\n", hand, g.TeamScore[0], g.TeamScore[1])
	}
}

func TestThrowCards(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	// Player has both copies of A and Q in spades (non-consecutive pairs)
	hand := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 1},
	}

	// Other players have no spades at all
	otherHands := [][]Card{
		{{Suit: SuitClub, Rank: RankA, Copy: 0}},
		{{Suit: SuitDiamond, Rank: RankA, Copy: 0}},
		{},
	}

	// Throw AA pair + QQ pair - both max since no one else has higher spade pairs
	throw := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 1},
	}
	if !ValidatePlay(throw, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Throw AA+QQ should be valid when no one else has higher spade pairs")
	}

	// Other player has both spade Ks - QQ pair is no longer max
	otherHands2 := [][]Card{
		{{Suit: SuitSpade, Rank: RankK, Copy: 0}, {Suit: SuitSpade, Rank: RankK, Copy: 1}},
		{{Suit: SuitDiamond, Rank: RankA, Copy: 0}},
		{},
	}
	if ValidatePlay(throw, nil, hand, otherHands2, trumpSuit, level) {
		t.Error("Throw AA+QQ should be invalid when someone else has KK pair (beats QQ)")
	}

	// Single pair is always valid (no throw check for single group)
	pair := []Card{
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 1},
	}
	if !ValidatePlay(pair, nil, hand, otherHands2, trumpSuit, level) {
		t.Error("Single pair lead should always be valid")
	}

	// Single card is always valid
	single := []Card{{Suit: SuitSpade, Rank: RankA, Copy: 0}}
	if !ValidatePlay(single, nil, hand, otherHands2, trumpSuit, level) {
		t.Error("Single card lead should always be valid")
	}

	// Throw singles: A + Q - both must be max
	throwSingles := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
	}
	// Valid when no one has spade A (player has both) and no one has spade > Q
	if !ValidatePlay(throwSingles, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Throw A+Q singles should be valid when no one has higher")
	}
	// Invalid when someone has spade K (> Q)
	if ValidatePlay(throwSingles, nil, hand, otherHands2, trumpSuit, level) {
		t.Error("Throw A+Q singles should be invalid when someone has K (> Q)")
	}
}

func TestValidateFollowingPair(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart
	lead := []Card{{Suit: SuitSpade, Rank: RankQ, Copy: 0}, {Suit: SuitSpade, Rank: RankQ, Copy: 1}}
	hand := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
		{Suit: SuitSpade, Rank: Rank9, Copy: 0},
		{Suit: SuitClub, Rank: RankA, Copy: 0},
	}
	played := []Card{{Suit: SuitSpade, Rank: Rank7, Copy: 0}, {Suit: SuitSpade, Rank: Rank7, Copy: 1}}
	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected following pair to be a valid play")
	}
}

func TestCanBidIncludesSingleLevel(t *testing.T) {
	player := NewPlayer(PositionWest, false)
	player.Hand = []Card{
		{Suit: SuitHeart, Rank: Rank5},
		{Suit: SuitJoker, Rank: RankBigJoker},
		{Suit: SuitJoker, Rank: RankBigJoker},
		{Suit: SuitSpade, Rank: Rank9},
	}

	bids := CanBid(player, Rank5)
	if len(bids) == 0 {
		t.Fatal("expected a single-level bid to be available")
	}
	found := false
	for _, bid := range bids {
		if bid.Type == BidSingleLevel && bid.Suit == SuitHeart {
			found = true
		}
		if bid.Type == BidPairJoker {
			t.Fatalf("joker no-trump bid should not be offered in forced-trump bidding: %#v", bids)
		}
	}
	if !found {
		t.Fatalf("expected heart single-level bid, got %#v", bids)
	}
}

func TestLevelProgressionStopsAfterA(t *testing.T) {
	sequence := []Rank{
		Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9,
		Rank10, RankJ, RankQ, RankK, RankA, RankGameWon,
	}
	for i := 0; i < len(sequence)-1; i++ {
		if got := NextLevel(sequence[i]); got != sequence[i+1] {
			t.Fatalf("NextLevel(%v) = %v, want %v", sequence[i], got, sequence[i+1])
		}
	}
	if RankLevel(2) != Rank3 {
		t.Fatal("2 is permanent trump, so level 2 should fall back to 3")
	}
	if RankLevel(15) != Rank3 {
		t.Fatal("level 15 is outside the game progression and should fall back to 3")
	}
}

func TestCanBidJokerLevel(t *testing.T) {
	player := NewPlayer(PositionWest, false)
	player.Hand = []Card{
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 1},
		{Suit: SuitHeart, Rank: Rank5},
	}

	bids := CanBid(player, RankSmallJoker)
	if len(bids) == 0 {
		t.Fatal("expected joker-level bids")
	}
	foundPair := false
	for _, bid := range bids {
		if bid.Suit != SuitJoker {
			t.Fatalf("joker-level bids should use joker/no-trump suit, got %#v", bid)
		}
		if bid.Type == BidPairLevel {
			foundPair = true
		}
	}
	if !foundPair {
		t.Fatalf("expected joker pair level bid, got %#v", bids)
	}
}

func TestRunBiddingPhaseSetsDealerAndTrumpFromAIBid(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank5, Rank5}}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, false)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)
	g.Dealer = PositionSouth
	g.TrumpSuit = SuitJoker

	g.Players[PositionSouth].Hand = []Card{{Suit: SuitClub, Rank: Rank9}}
	g.Players[PositionWest].Hand = []Card{{Suit: SuitHeart, Rank: Rank5}}
	g.Players[PositionNorth].Hand = []Card{{Suit: SuitSpade, Rank: Rank8}}
	g.Players[PositionEast].Hand = []Card{{Suit: SuitDiamond, Rank: Rank7}}

	if restarted := g.RunBiddingPhase(); restarted {
		t.Fatal("unexpected restart during bidding")
	}
	if g.CurrentBid == nil {
		t.Fatal("expected AI to make a bid with a single level card")
	}
	if g.CurrentBid.Type != BidSingleLevel {
		t.Fatalf("expected single-level bid, got %v", g.CurrentBid.Type)
	}
	if g.TrumpSuit != SuitHeart {
		t.Fatalf("expected trump suit heart, got %v", g.TrumpSuit)
	}
	if g.Dealer != PositionWest {
		t.Fatalf("expected dealer west, got %v", g.Dealer)
	}
}

func TestRunBiddingPhaseLetsHumanBidBeforeAI(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{
		{Type: baseui.ActionBid, BidType: BidSingleLevel.String(), BidSuit: SuitSpade.String()},
	}}
	g := &Game{Level: [2]Rank{Rank5, Rank5}, ui: ui}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, true)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)
	g.Dealer = PositionWest
	g.TrumpSuit = SuitJoker

	g.Players[PositionSouth].Hand = []Card{{Suit: SuitSpade, Rank: Rank5}}
	g.Players[PositionWest].Hand = []Card{{Suit: SuitHeart, Rank: Rank5}}
	g.Players[PositionNorth].Hand = []Card{{Suit: SuitClub, Rank: Rank9}}
	g.Players[PositionEast].Hand = []Card{{Suit: SuitDiamond, Rank: Rank7}}

	if restarted := g.RunBiddingPhase(); restarted {
		t.Fatal("unexpected restart during bidding")
	}
	if g.CurrentBid == nil {
		t.Fatal("expected human bid to be accepted")
	}
	if g.CurrentBid.Player != PositionSouth {
		t.Fatalf("expected human to bid before AI, got %v", g.CurrentBid.Player)
	}
	if g.TrumpSuit != SuitSpade {
		t.Fatalf("expected spade trump, got %v", g.TrumpSuit)
	}
}

func TestRunBiddingPhaseAICountersUntilQuadLevel(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank5, Rank5}}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, false)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)
	g.Dealer = PositionNorth
	g.TrumpSuit = SuitJoker

	g.Players[PositionWest].Hand = []Card{{Suit: SuitHeart, Rank: Rank5}}
	g.Players[PositionSouth].Hand = []Card{
		{Suit: SuitSpade, Rank: Rank5, Copy: 0},
		{Suit: SuitSpade, Rank: Rank5, Copy: 1},
	}
	g.Players[PositionEast].Hand = []Card{
		{Suit: SuitDiamond, Rank: Rank5, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank5, Copy: 1},
		{Suit: SuitDiamond, Rank: Rank5, Copy: 2},
	}
	g.Players[PositionNorth].Hand = []Card{
		{Suit: SuitClub, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank5, Copy: 1},
		{Suit: SuitClub, Rank: Rank5, Copy: 2},
		{Suit: SuitClub, Rank: Rank5, Copy: 3},
	}

	if restarted := g.RunBiddingPhase(); restarted {
		t.Fatal("unexpected restart during bidding")
	}
	if g.CurrentBid == nil {
		t.Fatal("expected AI bidding chain to end with a bid")
	}
	if g.CurrentBid.Type != BidQuadLevel {
		t.Fatalf("expected quad-level final bid, got %v", g.CurrentBid.Type)
	}
	if g.CurrentBid.Player != PositionNorth {
		t.Fatalf("expected top player to make final quad counter, got %v", g.CurrentBid.Player)
	}
	if g.TrumpSuit != SuitClub {
		t.Fatalf("expected club trump, got %v", g.TrumpSuit)
	}
}

func TestDealTimeBidOnlyPromptsWhenNewCardIsLevel(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{
		{Type: baseui.ActionBid, BidType: BidSingleLevel.String(), BidSuit: SuitSpade.String()},
	}}
	g := &Game{Level: [2]Rank{Rank5, Rank5}, ui: ui, Dealer: PositionSouth, TrumpSuit: SuitJoker}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, true)

	ordinary := Card{Suit: SuitHeart, Rank: Rank9}
	g.Players[PositionSouth].AddCard(ordinary)
	if restarted := g.tryDealTimeBid(PositionSouth, ordinary); restarted {
		t.Fatal("unexpected restart during deal-time bidding")
	}
	if g.CurrentBid != nil {
		t.Fatalf("ordinary newly dealt card should not trigger bidding, got %#v", g.CurrentBid)
	}
	if len(ui.actions) != 1 {
		t.Fatalf("ordinary newly dealt card should not consume a bid action, remaining actions: %d", len(ui.actions))
	}

	levelCard := Card{Suit: SuitSpade, Rank: Rank5}
	g.Players[PositionSouth].AddCard(levelCard)
	if restarted := g.tryDealTimeBid(PositionSouth, levelCard); restarted {
		t.Fatal("unexpected restart during deal-time bidding")
	}
	if g.CurrentBid == nil {
		t.Fatal("expected a newly dealt level card to trigger human bidding")
	}
	if g.CurrentBid.Type != BidSingleLevel || g.CurrentBid.Suit != SuitSpade || g.CurrentBid.Player != PositionSouth {
		t.Fatalf("unexpected deal-time bid: %#v", g.CurrentBid)
	}
}

func TestDealTimeBidAfterOpeningHandSetsTrumpBidOnly(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{
		{Type: baseui.ActionBid, BidType: BidSingleLevel.String(), BidSuit: SuitSpade.String()},
	}}
	g := &Game{
		Level:       [2]Rank{Rank5, Rank5},
		ui:          ui,
		Dealer:      PositionSouth,
		TrumpSuit:   SuitJoker,
		handsPlayed: 1,
	}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, true)

	levelCard := Card{Suit: SuitSpade, Rank: Rank5}
	g.Players[PositionSouth].AddCard(levelCard)
	if restarted := g.tryDealTimeBid(PositionSouth, levelCard); restarted {
		t.Fatal("unexpected restart during later-hand deal")
	}
	if g.CurrentBid == nil {
		t.Fatal("later hands should still allow flipping a trump suit")
	}
	if g.CurrentBid.Type != BidSingleLevel || g.CurrentBid.Suit != SuitSpade || g.CurrentBid.Player != PositionSouth {
		t.Fatalf("unexpected later-hand trump bid: %#v", g.CurrentBid)
	}
	if g.Dealer != PositionSouth {
		t.Fatalf("later-hand trump bid must not change the main player, got %s", formatPosition(g.Dealer))
	}
	if len(ui.actions) != 0 {
		t.Fatalf("later hands should consume the trump bid action, remaining actions: %d", len(ui.actions))
	}
}

func TestFinalizeLaterHandUsesCurrentDealerAndBidTrump(t *testing.T) {
	g := NewGame(nil)
	g.handsPlayed = 1
	g.Dealer = PositionNorth
	g.bidder = PositionWest
	g.TrumpSuit = SuitDiamond
	g.CurrentBid = &Bid{Type: BidQuadLevel, Suit: SuitClub, Player: PositionWest}
	g.BottomCards = []Card{{Suit: SuitHeart, Rank: RankA}}

	g.finalizeBiddingAfterDeal()

	if g.Dealer != PositionNorth {
		t.Fatalf("later hand should keep current dealer as main player, got %s", formatPosition(g.Dealer))
	}
	if g.bidder != PositionWest {
		t.Fatalf("later hand can remember who flipped trump, got %s", formatPosition(g.bidder))
	}
	if g.CurrentBid == nil {
		t.Fatal("later hand should keep the bid that chose trump suit")
	}
	if g.TrumpSuit != SuitClub {
		t.Fatalf("later hand should use the flipped trump suit, got %s", trumpDisplayName(g.TrumpSuit))
	}
}

func TestForceBottomTrumpUsesFirstNonJokerBottomCard(t *testing.T) {
	g := NewGame(nil)
	g.BottomCards = []Card{
		{Suit: SuitHeart, Rank: RankA, Copy: 0},
		{Suit: SuitClub, Rank: RankK, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0},
	}

	g.forceBottomTrump()

	if g.TrumpSuit != SuitHeart {
		t.Fatalf("expected first non-joker bottom card to set heart trump, got %s", trumpDisplayName(g.TrumpSuit))
	}
}

func TestForceBottomTrumpFallsBackToSpadeWhenBottomIsAllJokers(t *testing.T) {
	g := NewGame(nil)
	g.BottomCards = []Card{
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0},
	}

	g.forceBottomTrump()

	if g.TrumpSuit != SuitSpade {
		t.Fatalf("expected all-joker bottom to fall back to spade, got %s", trumpDisplayName(g.TrumpSuit))
	}
}

func TestDealTimeAIBidsAndCountersAsLevelCardsArrive(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank5, Rank5}, Dealer: PositionSouth, TrumpSuit: SuitJoker}
	g.Players[PositionSouth] = NewPlayer(PositionSouth, false)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)

	westCard := Card{Suit: SuitHeart, Rank: Rank5, Copy: 0}
	g.Players[PositionWest].AddCard(westCard)
	if restarted := g.tryDealTimeBid(PositionWest, westCard); restarted {
		t.Fatal("unexpected restart during deal-time bidding")
	}
	if g.CurrentBid == nil || g.CurrentBid.Type != BidSingleLevel || g.CurrentBid.Suit != SuitHeart {
		t.Fatalf("expected left AI to make the first single-level bid, got %#v", g.CurrentBid)
	}

	eastFirst := Card{Suit: SuitDiamond, Rank: Rank5, Copy: 0}
	eastSecond := Card{Suit: SuitDiamond, Rank: Rank5, Copy: 1}
	g.Players[PositionEast].AddCard(eastFirst)
	if restarted := g.tryDealTimeBid(PositionEast, eastFirst); restarted {
		t.Fatal("unexpected restart during deal-time bidding")
	}
	if g.CurrentBid.Type != BidSingleLevel || g.CurrentBid.Suit != SuitHeart {
		t.Fatalf("same-strength level card should not counter, got %#v", g.CurrentBid)
	}
	g.Players[PositionEast].AddCard(eastSecond)
	if restarted := g.tryDealTimeBid(PositionEast, eastSecond); restarted {
		t.Fatal("unexpected restart during deal-time bidding")
	}
	if g.CurrentBid.Type != BidPairLevel || g.CurrentBid.Suit != SuitDiamond || g.CurrentBid.Player != PositionEast {
		t.Fatalf("expected right AI to counter with a pair, got %#v", g.CurrentBid)
	}

	northCards := []Card{
		{Suit: SuitClub, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank5, Copy: 1},
		{Suit: SuitClub, Rank: Rank5, Copy: 2},
		{Suit: SuitClub, Rank: Rank5, Copy: 3},
	}
	for _, card := range northCards {
		g.Players[PositionNorth].AddCard(card)
		if restarted := g.tryDealTimeBid(PositionNorth, card); restarted {
			t.Fatal("unexpected restart during deal-time bidding")
		}
	}
	if g.CurrentBid.Type != BidQuadLevel || g.CurrentBid.Suit != SuitClub || g.CurrentBid.Player != PositionNorth {
		t.Fatalf("expected top AI to keep countering until four level cards, got %#v", g.CurrentBid)
	}
}

func TestBidRevealsShowTheActualDeclaredLevelCards(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank3, Rank3}, Dealer: PositionSouth, TrumpSuit: SuitJoker}
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionWest].Hand = []Card{
		{Suit: SuitHeart, Rank: Rank3, Copy: 0},
		{Suit: SuitHeart, Rank: Rank3, Copy: 1},
		{Suit: SuitHeart, Rank: Rank3, Copy: 2},
		{Suit: SuitSpade, Rank: Rank9, Copy: 0},
	}

	g.applyBid(&Bid{Type: BidTripleLevel, Suit: SuitHeart, Player: PositionWest, Priority: BidPriority(BidTripleLevel)})

	view := g.UISnapshot()
	revealed := view.Players[PositionWest].BidCards
	if len(revealed) != 3 {
		t.Fatalf("expected three revealed bid cards, got %d: %#v", len(revealed), revealed)
	}
	for _, card := range revealed {
		if card.Suit != SuitHeart.Symbol() || card.Rank != Rank3.String() {
			t.Fatalf("expected only heart level cards to be revealed, got %#v", revealed)
		}
	}
}

func TestHandleBottomScoreReturnsRevealResultAndAddsScore(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank3, Rank3}, Dealer: PositionSouth, TrumpSuit: SuitDiamond}
	g.TrickWinner = PositionWest
	g.BottomCards = []Card{
		{Suit: SuitHeart, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank10, Copy: 0},
		{Suit: SuitSpade, Rank: Rank4, Copy: 0},
	}
	winningPlay := []Card{
		{Suit: SuitDiamond, Rank: Rank8, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank8, Copy: 1},
	}

	result := g.HandleBottomScore(winningPlay)

	if !result.Captured {
		t.Fatal("expected bottom to be captured when last trick is won by non-dealer team")
	}
	if result.BasePoints != 15 || result.Multiplier != 2 || result.TotalPoints != 30 {
		t.Fatalf("unexpected bottom result: %#v", result)
	}
	if g.TeamScore[Team1] != 30 {
		t.Fatalf("expected non-dealer team to gain 30 bottom points, got %d", g.TeamScore[Team1])
	}
}

func TestHandleBottomScoreDoesNotRequireTrumpToCaptureBottom(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank5, Rank5}, Dealer: PositionSouth, TrumpSuit: SuitDiamond}
	g.TrickWinner = PositionWest
	g.BottomCards = []Card{{Suit: SuitHeart, Rank: Rank10, Copy: 0}}

	result := g.HandleBottomScore([]Card{{Suit: SuitHeart, Rank: RankA, Copy: 0}})

	if !result.Captured {
		t.Fatalf("non-dealer team should capture bottom even without trump, got %#v", result)
	}
	if g.TeamScore[Team1] == 0 {
		t.Fatal("non-trump last trick should still add bottom score")
	}
}

func TestHandleBottomScoreDoesNotRevealWhenDealerTeamWinsLastTrick(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank3, Rank3}, Dealer: PositionSouth, TrumpSuit: SuitDiamond}
	g.TrickWinner = PositionNorth
	g.BottomCards = []Card{
		{Suit: SuitHeart, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank10, Copy: 0},
	}

	result := g.HandleBottomScore([]Card{{Suit: SuitDiamond, Rank: RankA, Copy: 0}})

	if result.Captured {
		t.Fatalf("dealer team won the last trick, bottom should not be captured: %#v", result)
	}
	if g.TeamScore[Team1] != 0 {
		t.Fatalf("expected no bottom score to be added, got %d", g.TeamScore[Team1])
	}
}

func TestShouldRevealBottomWhenOpponentsReachStageScore(t *testing.T) {
	g := &Game{Level: [2]Rank{Rank3, Rank3}, Dealer: PositionSouth, TrumpSuit: SuitDiamond}
	g.TeamScore[Team1] = 160

	result := BottomScoreResult{Captured: false, Winner: PositionNorth, BasePoints: 25}

	if !g.shouldRevealBottom(result) {
		t.Fatal("expected bottom to reveal when non-dealer team reaches the stage score")
	}
}

func TestHandleUpgradeReturnsToDealingForNextHand(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{{Type: baseui.ActionConfirm}}}
	g := NewGame(ui)
	g.Dealer = PositionSouth
	g.TrumpSuit = SuitDiamond
	g.TeamScore[Team0] = 90
	g.TeamScore[Team1] = 120

	if restarted := g.HandleUpgrade(); restarted {
		t.Fatal("did not expect restart from normal hand result")
	}
	if g.Phase != PhaseDealing {
		t.Fatalf("expected core phase to return to dealing, got %v", g.Phase)
	}
	if ui.view.Phase != baseui.PhaseDealing {
		t.Fatalf("expected UI phase to return to dealing, got %v", ui.view.Phase)
	}
}

func TestHandleUpgradeDealerTeamKeepsDealerTeamWhenDefended(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{{Type: baseui.ActionConfirm}}}
	g := NewGame(ui)
	g.Level = [2]Rank{Rank4, Rank3}
	g.Dealer = PositionSouth
	g.TeamScore = [2]int{280, 120}

	if restarted := g.HandleUpgrade(); restarted {
		t.Fatal("unexpected restart during upgrade")
	}
	if g.Level[Team0] != Rank5 {
		t.Fatalf("dealer team should upgrade from 4 to 5, got %s", LevelDisplayName(g.Level[Team0]))
	}
	if g.Level[Team1] != Rank3 {
		t.Fatalf("opponent level should stay 3, got %s", LevelDisplayName(g.Level[Team1]))
	}
	if g.Dealer != PositionNorth {
		t.Fatalf("dealer team should keep the deal with dealer's partner, got %s", formatPosition(g.Dealer))
	}
}

func TestHandleUpgradeOpponentTakesDealerWhenOnStage(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{{Type: baseui.ActionConfirm}}}
	g := NewGame(ui)
	g.Level = [2]Rank{Rank4, Rank3}
	g.Dealer = PositionSouth
	g.TeamScore = [2]int{240, 160}

	if restarted := g.HandleUpgrade(); restarted {
		t.Fatal("unexpected restart during upgrade")
	}
	if g.Level[Team0] != Rank4 {
		t.Fatalf("dealer team level should stay 4, got %s", LevelDisplayName(g.Level[Team0]))
	}
	if g.Level[Team1] != Rank4 {
		t.Fatalf("opponent team should upgrade from 3 to 4, got %s", LevelDisplayName(g.Level[Team1]))
	}
	if g.Dealer != PositionEast {
		t.Fatalf("opponent team should take the deal at next seat, got %s", formatPosition(g.Dealer))
	}
}

func TestHandleUpgradeOpponentScore200RaisesTwoLevels(t *testing.T) {
	ui := &scriptedUI{actions: []baseui.UIAction{{Type: baseui.ActionConfirm}}}
	g := NewGame(ui)
	g.Level = [2]Rank{Rank4, Rank3}
	g.Dealer = PositionWest
	g.TeamScore = [2]int{200, 200}

	if restarted := g.HandleUpgrade(); restarted {
		t.Fatal("unexpected restart during upgrade")
	}
	if g.Level[Team0] != Rank6 {
		t.Fatalf("opponent score 200 should raise two levels from 4 to 6, got %s", LevelDisplayName(g.Level[Team0]))
	}
	if g.Level[Team1] != Rank3 {
		t.Fatalf("dealer team level should stay 3, got %s", LevelDisplayName(g.Level[Team1]))
	}
	if g.Dealer != PositionSouth {
		t.Fatalf("opponent team should take the deal from west dealer, got %s", formatPosition(g.Dealer))
	}
}

func TestResetForNewMatchPreservesFlowTestMode(t *testing.T) {
	g := NewGame(nil)
	g.SetFlowTestMode(true)

	g.resetForNewMatch()

	if !g.flowTestMode {
		t.Fatal("flow-test mode should survive the match reset used by Run")
	}
}

func TestUISnapshotIncludesHumanDealAnimation(t *testing.T) {
	g := NewGame(nil)
	g.uiPhase = baseui.PhaseDealing
	dealt := Card{Suit: SuitHeart, Rank: Rank5, Copy: 2}
	g.Players[PositionSouth].Hand = []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		dealt,
	}
	g.uiDealCard = dealt
	g.uiDealCardActive = true
	g.uiDealProgress = 0.5

	view := g.UISnapshot()
	if !view.DealAnimation.Active {
		t.Fatal("expected active deal animation in snapshot")
	}
	if view.DealAnimation.Card.Label != dealt.String() {
		t.Fatalf("expected animated card %s, got %s", dealt.String(), view.DealAnimation.Card.Label)
	}
	if view.DealAnimation.HandIndex < 0 {
		t.Fatal("expected animated card to resolve to a hand index")
	}
	if view.DealAnimation.Progress != 0.5 {
		t.Fatalf("expected progress 0.5, got %v", view.DealAnimation.Progress)
	}
}

func TestSortOrderTrumpLast(t *testing.T) {
	// Test that trump cards are sorted to the right (last) in CompareForSort
	// and non-trump suits follow 方块→梅花→红桃→黑桃 order

	// Scenario: level 5, Spade is trump
	level := Rank5
	trumpSuit := SuitSpade

	// Create a mixed hand
	cards := []Card{
		{Suit: SuitHeart, Rank: RankA},        // non-trump, should be middle
		{Suit: SuitClub, Rank: RankK},         // non-trump, should be left of Heart
		{Suit: SuitSpade, Rank: Rank7},        // trump suit, should be rightmost group
		{Suit: SuitDiamond, Rank: RankQ},      // non-trump, should be leftmost group
		{Suit: SuitJoker, Rank: RankBigJoker}, // trump, should be rightmost group
		{Suit: SuitClub, Rank: Rank5},         // level card of non-trump suit, is trump
	}

	SortCards(cards, trumpSuit, level)

	// Expected order by groups (left to right):
	// 方块Q | 梅花K | 红心A | 黑桃7 + 梅花5(级牌) + 大王
	// In each group: small to large

	// Find the first trump card index
	firstTrumpIdx := -1
	for i, c := range cards {
		if IsTrump(c, trumpSuit, level) {
			firstTrumpIdx = i
			break
		}
	}
	if firstTrumpIdx < 0 {
		t.Fatal("Expected at least one trump card in sorted order")
	}

	// All non-trump cards must come before first trump
	for i := 0; i < firstTrumpIdx; i++ {
		if IsTrump(cards[i], trumpSuit, level) {
			t.Errorf("Non-trump section at index %d contains trump card %v", i, cards[i])
		}
	}

	// All trump cards must be in the last segment
	for i := firstTrumpIdx; i < len(cards); i++ {
		if !IsTrump(cards[i], trumpSuit, level) {
			t.Errorf("Trump section at index %d contains non-trump card %v", i, cards[i])
		}
	}

	// Verify suit order among non-trump cards
	nonTrumpSuits := make([]Suit, 0)
	for i := 0; i < firstTrumpIdx; i++ {
		nonTrumpSuits = append(nonTrumpSuits, cards[i].Suit)
	}
	// Should appear in order: Diamond → Club → Heart
	expectedNonTrumpOrder := []Suit{SuitDiamond, SuitClub, SuitHeart}
	if len(nonTrumpSuits) != len(expectedNonTrumpOrder) {
		t.Errorf("Expected %d non-trump suits, got %d: %v", len(expectedNonTrumpOrder), len(nonTrumpSuits), nonTrumpSuits)
	} else {
		for i, s := range expectedNonTrumpOrder {
			if nonTrumpSuits[i] != s {
				t.Errorf("Non-trump suit at position %d = %d, expected %d", i, nonTrumpSuits[i], s)
			}
		}
	}
}

func TestNonTrumpDisplayOrder(t *testing.T) {
	// Test that NonTrumpDisplayOrder excludes the trump suit
	// and keeps Diamond→Club→Heart→Spade relative order

	order := NonTrumpDisplayOrder(SuitSpade)
	expected := []Suit{SuitDiamond, SuitClub, SuitHeart}
	if len(order) != len(expected) {
		t.Errorf("Expected %d suits, got %d: %v", len(expected), len(order), order)
	}
	for i, s := range expected {
		if order[i] != s {
			t.Errorf("At index %d: expected %d, got %d", i, s, order[i])
		}
	}

	// Test with heart as trump
	order2 := NonTrumpDisplayOrder(SuitHeart)
	expected2 := []Suit{SuitDiamond, SuitClub, SuitSpade}
	if len(order2) != len(expected2) {
		t.Errorf("Expected %d suits, got %d: %v", len(expected2), len(order2), order2)
	}
	for i, s := range expected2 {
		if order2[i] != s {
			t.Errorf("At index %d: expected %d, got %d", i, s, order2[i])
		}
	}

	// Test with diamond as trump
	order3 := NonTrumpDisplayOrder(SuitDiamond)
	expected3 := []Suit{SuitClub, SuitHeart, SuitSpade}
	if len(order3) != len(expected3) {
		t.Errorf("Expected %d suits, got %d: %v", len(expected3), len(order3), order3)
	}
	for i, s := range expected3 {
		if order3[i] != s {
			t.Errorf("At index %d: expected %d, got %d", i, s, order3[i])
		}
	}
}

// --- Consecutive pair (tractor) tests without skipping across the level gap ---

func TestConsecutivePairsDoNotSkipLevelRankGap(t *testing.T) {
	// When level=5, 44 + 66 cannot jump across the removed level-rank gap.
	level := Rank5
	trumpSuit := SuitSpade

	pair4 := []Card{{Suit: SuitHeart, Rank: Rank4, Copy: 0}, {Suit: SuitHeart, Rank: Rank4, Copy: 1}}
	pair6 := []Card{{Suit: SuitHeart, Rank: Rank6, Copy: 0}, {Suit: SuitHeart, Rank: Rank6, Copy: 1}}

	cards := append(pair4, pair6...)
	groups := AnalyzePlay(cards, trumpSuit, level)
	for _, g := range groups {
		if g.IsTractor {
			t.Error("44+66 should NOT be detected as a tractor when level=5")
			return
		}
	}
}

func TestLevelRankItselfNotConsecutiveWithOthers(t *testing.T) {
	// Level-rank pairs should NOT be consecutive with other pairs
	level := Rank5
	trumpSuit := SuitSpade

	pair5 := []Card{{Suit: SuitHeart, Rank: Rank5, Copy: 0}, {Suit: SuitHeart, Rank: Rank5, Copy: 1}}
	pair6 := []Card{{Suit: SuitHeart, Rank: Rank6, Copy: 0}, {Suit: SuitHeart, Rank: Rank6, Copy: 1}}

	// 55 (level rank) + 66 should NOT be a tractor
	cards := append(pair5, pair6...)
	groups := AnalyzePlay(cards, trumpSuit, level)

	for _, g := range groups {
		if g.IsTractor {
			t.Error("55+66 should NOT be a tractor when level=5 (level-rank 5 is not consecutive with 6)")
			return
		}
	}
}

func TestNormalConsecutivePairsUnaffected(t *testing.T) {
	// Normal consecutive pairs (77+88) should still work
	level := Rank5
	trumpSuit := SuitSpade

	pair7 := []Card{{Suit: SuitHeart, Rank: Rank7, Copy: 0}, {Suit: SuitHeart, Rank: Rank7, Copy: 1}}
	pair8 := []Card{{Suit: SuitHeart, Rank: Rank8, Copy: 0}, {Suit: SuitHeart, Rank: Rank8, Copy: 1}}

	cards := append(pair7, pair8...)
	groups := AnalyzePlay(cards, trumpSuit, level)

	foundTractor := false
	for _, g := range groups {
		if g.IsTractor && len(g.Cards) == 4 {
			foundTractor = true
			break
		}
	}
	if !foundTractor {
		t.Error("77+88 should still be a tractor (level=5 does not affect them)")
	}
}

func TestTrumpTractorDoesNotSkipLevelGap(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	cards := []Card{
		{Suit: SuitHeart, Rank: RankJ, Copy: 0},
		{Suit: SuitHeart, Rank: RankJ, Copy: 1},
		{Suit: SuitHeart, Rank: Rank9, Copy: 0},
		{Suit: SuitHeart, Rank: Rank9, Copy: 1},
	}
	for _, g := range AnalyzePlay(cards, trumpSuit, level) {
		if g.IsTractor {
			t.Fatal("JJ+99 should NOT form a tractor when level=10")
		}
	}
}

func TestTrumpTractorRequiresSameActualSuit(t *testing.T) {
	level := Rank10
	trumpSuit := SuitClub

	cards := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitHeart, Rank: Rank2, Copy: 1},
		{Suit: SuitClub, Rank: Rank3, Copy: 0},
		{Suit: SuitClub, Rank: Rank3, Copy: 1},
	}
	for _, g := range AnalyzePlay(cards, trumpSuit, level) {
		if g.IsTractor {
			t.Fatal("off-2 pair plus trump-3 pair should NOT form a tractor across actual suits")
		}
	}
}

// --- ResolveThrow pair protection tests ---

func TestSinglePairNotResolvedByResolveThrow(t *testing.T) {
	// A single pair should NEVER be resolved (reduced to single card) by ResolveThrow
	level := Rank10
	trumpSuit := SuitHeart

	// Create a pair of ♠Q — not max because other hands have ♠A pairs
	pair := []Card{
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 1},
	}
	allHands := [][]Card{
		{{Suit: SuitSpade, Rank: RankA, Copy: 0}, {Suit: SuitSpade, Rank: RankA, Copy: 1}}, // higher pair
		{},
		{},
	}

	result := ResolveThrow(pair, allHands, trumpSuit, level)
	if len(result) != 2 {
		t.Errorf("Single pair should not be resolved, got %d cards instead of 2", len(result))
	}
}

func TestSingleTractorNotResolvedByResolveThrow(t *testing.T) {
	level := Rank5
	trumpSuit := SuitSpade

	// 77+88 remains a normal tractor and should never be resolved away.
	pair7 := []Card{{Suit: SuitHeart, Rank: Rank7, Copy: 0}, {Suit: SuitHeart, Rank: Rank7, Copy: 1}}
	pair8 := []Card{{Suit: SuitHeart, Rank: Rank8, Copy: 0}, {Suit: SuitHeart, Rank: Rank8, Copy: 1}}
	tractorCards := append(pair7, pair8...)

	// Other hands have higher pairs
	allHands := [][]Card{
		{{Suit: SuitHeart, Rank: RankA, Copy: 0}, {Suit: SuitHeart, Rank: RankA, Copy: 1}},
		{},
		{},
	}

	result := ResolveThrow(tractorCards, allHands, trumpSuit, level)
	if len(result) != 4 {
		t.Errorf("Single tractor should not be resolved, got %d cards instead of 4", len(result))
	}
}

func TestMultiGroupThrowStillResolved(t *testing.T) {
	// Multi-group 甩牌 should still be resolved (existing behavior for non-max groups)
	level := Rank10
	trumpSuit := SuitHeart

	// AA pair + QQ pair — QQ is not max if others have KK
	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 1},
	}
	allHands := [][]Card{
		{{Suit: SuitSpade, Rank: RankK, Copy: 0}, {Suit: SuitSpade, Rank: RankK, Copy: 1}}, // KK beats QQ
		{},
		{},
	}

	result := ResolveThrow(cards, allHands, trumpSuit, level)
	// AA pair should be safe, QQ should be removed (KK beats QQ)
	// So result should be 2 cards (the AA pair)
	if len(result) == 4 {
		t.Error("Multi-group throw with non-max components should be resolved to safe components only")
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 cards (safe AA pair) after resolution, got %d", len(result))
	}
}

// --- Pair validation tests ---

func TestValidatePairLeadingAlwaysValid(t *testing.T) {
	// A simple pair should always be valid when leading,
	// regardless of whether it's max
	level := Rank10
	trumpSuit := SuitHeart

	pair := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
	}
	hand := make([]Card, len(pair))
	copy(hand, pair)
	// Other players have higher pairs, but a single pair lead should still be valid
	otherHands := [][]Card{
		{{Suit: SuitSpade, Rank: RankA, Copy: 0}, {Suit: SuitSpade, Rank: RankA, Copy: 1}},
		{},
		{},
	}
	if !ValidatePlay(pair, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Single pair should always be valid as leading play")
	}
}

func TestValidateTrumpPairLeadingAlwaysValid(t *testing.T) {
	// Trump pair should also be valid when leading
	level := Rank10
	trumpSuit := SuitHeart

	pair := []Card{
		{Suit: SuitHeart, Rank: RankA, Copy: 0},
		{Suit: SuitHeart, Rank: RankA, Copy: 1},
	}
	hand := make([]Card, len(pair))
	copy(hand, pair)
	otherHands := [][]Card{
		{{Suit: SuitHeart, Rank: RankK, Copy: 0}, {Suit: SuitHeart, Rank: RankK, Copy: 1}},
		{},
		{},
	}
	if !ValidatePlay(pair, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Trump pair should always be valid as leading play")
	}
}

func TestValidateLevelPairLeading(t *testing.T) {
	// Level-rank pair should also be valid
	level := Rank5
	trumpSuit := SuitHeart

	// Two level-rank cards from different suits form a trump pair
	pair := []Card{
		{Suit: SuitSpade, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank5, Copy: 1},
	}
	hand := make([]Card, len(pair))
	copy(hand, pair)
	otherHands := [][]Card{
		{{Suit: SuitHeart, Rank: RankK, Copy: 0}},
		{},
		{},
	}
	if !ValidatePlay(pair, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Level-rank pair should be valid as leading play")
	}
}

// --- 大小王对子 tests ---

func TestJokerPairs(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	// 大王+大王 should be a valid pair
	bigJokerPair := []Card{
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 1},
	}
	groups := AnalyzePlay(bigJokerPair, trumpSuit, level)
	foundPair := false
	for _, g := range groups {
		if g.IsPair && len(g.Cards) == 2 {
			foundPair = true
			break
		}
	}
	if !foundPair {
		t.Error("大王+大王 should be detected as a pair")
	}

	// 小王+小王 should be a valid pair
	smallJokerPair := []Card{
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 1},
	}
	groups = AnalyzePlay(smallJokerPair, trumpSuit, level)
	foundPair = false
	for _, g := range groups {
		if g.IsPair && len(g.Cards) == 2 {
			foundPair = true
			break
		}
	}
	if !foundPair {
		t.Error("小王+小王 should be detected as a pair")
	}

	// 大王+小王 should NOT be a pair
	mixedJoker := []Card{
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 1},
	}
	groups = AnalyzePlay(mixedJoker, trumpSuit, level)
	for _, g := range groups {
		if g.IsPair {
			t.Error("大王+小王 should NOT be detected as a pair")
			return
		}
	}
}

func TestValidateBigJokerPairLeading(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	pair := []Card{
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 0},
		{Suit: SuitJoker, Rank: RankBigJoker, Copy: 1},
	}
	hand := make([]Card, len(pair))
	copy(hand, pair)
	otherHands := [][]Card{
		{},
		{},
		{},
	}
	if !ValidatePlay(pair, nil, hand, otherHands, trumpSuit, level) {
		t.Error("大王对 should be a valid leading play")
	}
}

// --- 牌型压制修复 tests ---

func TestPairNotBeatenByDiffSuitSameRankTrump(t *testing.T) {
	// 主牌是方块，用户出一对方块7
	// 对家出红桃2 + 方块2（其中2是级牌时，不同花色的两张级牌）
	// 系统应判用户更大，因为红桃2+方块2不算对子
	level := Rank5
	trumpSuit := SuitDiamond

	// 用户出一对方块7
	lead := []Card{
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 1},
	}

	// 对家出红桃2 + 方块2 — 不同花色同Rank = 不算对子
	response := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 1},
	}

	// Verify: analyzeSameSuit should NOT detect response as a pair
	responseGroups := AnalyzePlay(response, trumpSuit, level)
	isPair := false
	for _, g := range responseGroups {
		if g.IsPair {
			isPair = true
			break
		}
	}
	if isPair {
		t.Error("红桃2+方块2 should NOT be detected as a pair (different actual suits)")
	}

	// Verify: comparePlays should say lead wins
	leadSuit := EffectiveSuit(lead[0], trumpSuit, level)
	cmp := comparePlays(lead, response, lead, trumpSuit, level, leadSuit)
	if cmp <= 0 {
		t.Errorf("comparePlays(方块7对, 红桃2+方块2) = %d, expected >0 (lead should win)", cmp)
	}
}

func TestKillNonTrumpPairNeedsTrumpPair(t *testing.T) {
	// 首出是一对非主牌对子（如梅花7）
	// 毙掉它需要一对主牌，不能用两张不同的主牌
	level := Rank5
	trumpSuit := SuitDiamond

	// 首出：梅花7对（非主牌）
	lead := []Card{
		{Suit: SuitClub, Rank: Rank7, Copy: 0},
		{Suit: SuitClub, Rank: Rank7, Copy: 1},
	}

	// 毙牌尝试：红桃2 + 方块7（都是主牌但不同花色不同Rank — 不是对子）
	badKill := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},   // off-level, trump
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0}, // trump suit
	}

	// Compare: lead should win because badKill is not a pair
	leadSuit := EffectiveSuit(lead[0], trumpSuit, level)
	cmp := comparePlays(badKill, lead, lead, trumpSuit, level, leadSuit)
	if cmp >= 0 {
		t.Error("Two different trump cards (non-pair) should NOT beat a non-trump pair")
	}

	// 正确的毙牌：方块7对（一对主牌）
	goodKill := []Card{
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 1},
	}
	cmp = comparePlays(goodKill, lead, lead, trumpSuit, level, leadSuit)
	if cmp <= 0 {
		t.Error("A genuine trump pair should beat a non-trump pair")
	}
}

func TestPairRequiresSameActualSuit(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	// Same rank but different suits — should NOT be a pair
	cards := []Card{
		{Suit: SuitSpade, Rank: Rank10, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 1},
	}
	groups := AnalyzePlay(cards, trumpSuit, level)
	for _, g := range groups {
		if g.IsPair {
			t.Errorf("Spade10 + Diamond10 should NOT be a pair (different suits, both off-level rank=%d)", level)
		}
	}

	// Same rank AND same suit — SHOULD be a pair
	cards2 := []Card{
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 1},
	}
	groups2 := AnalyzePlay(cards2, trumpSuit, level)
	isPair := false
	for _, g := range groups2 {
		if g.IsPair {
			isPair = true
			break
		}
	}
	if !isPair {
		t.Error("Diamond10 + Diamond10 should be detected as a pair (same suit)")
	}
}

func TestPlayTypeRequiresSameActualSuit(t *testing.T) {
	level := Rank5
	trumpSuit := SuitDiamond

	// Two cards of same rank, different suits — playType should NOT be pair (2)
	cards := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 1},
	}
	pt := playType(cards, trumpSuit, level)
	if pt == 2 {
		t.Error("playType(红桃2+方块2) should NOT return 2 (pair) — different suits")
	}
}

func TestFindPairsInCardsRequiresSameActualSuit(t *testing.T) {
	level := Rank5
	trumpSuit := SuitDiamond

	cards := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 1},
	}
	pairs := findPairsInCards(cards, trumpSuit, level)
	if len(pairs) > 0 {
		t.Error("findPairsInCards should NOT find pair for 红桃2+方块2 (different actual suits)")
	}

	// Same actual suit should still work
	cards2 := []Card{
		{Suit: SuitDiamond, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 1},
	}
	pairs2 := findPairsInCards(cards2, trumpSuit, level)
	if len(pairs2) == 0 {
		t.Error("findPairsInCards should find pair for 方块2+方块2 (same actual suit)")
	}
}

func TestComparePlaysPairVsTwoLevelRankCards(t *testing.T) {
	// Scenario from bug report: trump=Diamond, lead=一对7(Diamond),
	// response=红桃2+方块2 (two different-suit level-rank cards when level=2)
	level := Rank5
	trumpSuit := SuitDiamond

	lead := []Card{
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 1},
	}
	response := []Card{
		{Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 1},
	}

	leadSuit := EffectiveSuit(lead[0], trumpSuit, level)
	cmp := comparePlays(lead, response, lead, trumpSuit, level, leadSuit)
	if cmp <= 0 {
		t.Errorf("Lead pair should beat two level-rank cards of different suits: comparePlays=%d", cmp)
	}

	// Also test that the winner is correctly determined
	plays := make([][]Card, 4)
	plays[0] = lead
	plays[1] = response
	// Two passes for the other players
	plays[2] = nil
	plays[3] = nil
	winner := DetermineTrickWinner(plays, trumpSuit, level)
	if winner != 0 {
		t.Errorf("Player 0 (lead pair) should win, got winner=%d", winner)
	}
}

func TestFollowingNotForceMax(t *testing.T) {
	// validateFollowing should accept ANY valid following play,
	// not force the player to play the maximum card
	level := Rank10
	trumpSuit := SuitHeart

	// Lead: single spade K
	lead := []Card{{Suit: SuitSpade, Rank: RankK, Copy: 0}}

	// Hand has spade 7 and spade A
	hand := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank5, Copy: 0},
	}

	// Play spade 7 (minimum, not max) — should be valid
	playedMin := []Card{{Suit: SuitSpade, Rank: Rank7, Copy: 0}}
	if !ValidatePlay(playedMin, lead, hand, nil, trumpSuit, level) {
		t.Error("Playing spade 7 (not max) to follow spade K should be valid")
	}

	// Play spade A (max) — also valid
	playedMax := []Card{{Suit: SuitSpade, Rank: RankA, Copy: 0}}
	if !ValidatePlay(playedMax, lead, hand, nil, trumpSuit, level) {
		t.Error("Playing spade A (max) to follow spade K should also be valid")
	}
}

func TestValidateFollowingPairNotForceMax(t *testing.T) {
	// When following a pair, should be able to play any valid pair, not necessarily max
	level := Rank10
	trumpSuit := SuitHeart

	// Lead: spade K pair
	lead := []Card{
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 1},
	}

	// Hand has spade 7 pair and spade A pair
	hand := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
	}

	// Play spade 7 pair (not max) — should be valid
	playedMin := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
	}
	if !ValidatePlay(playedMin, lead, hand, nil, trumpSuit, level) {
		t.Error("Playing spade 7 pair (not max) to follow spade K pair should be valid")
	}
}

func TestValidateFollowingPairAllowsTrumpSinglesWhenNoActualPair(t *testing.T) {
	level := Rank5
	trumpSuit := SuitDiamond
	lead := []Card{
		{Suit: SuitDiamond, Rank: Rank8, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank8, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitDiamond, Rank: Rank3, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
		{Suit: SuitSpade, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 0},
		{Suit: SuitClub, Rank: Rank6, Copy: 0},
	}
	played := []Card{
		{Suit: SuitDiamond, Rank: Rank3, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
	}

	if pairs := countAvailablePairs(hand, trumpSuit, trumpSuit, level); pairs != 0 {
		t.Fatalf("different-suit level cards must not count as an available pair, got %d", pairs)
	}
	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected two trump-suit singles to be valid when the hand has no actual pair")
	}
}

func TestValidateFollowingPairStillRequiresActualPairWhenAvailable(t *testing.T) {
	level := Rank5
	trumpSuit := SuitDiamond
	lead := []Card{
		{Suit: SuitDiamond, Rank: Rank8, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank8, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitDiamond, Rank: Rank3, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank3, Copy: 1},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
		{Suit: SuitSpade, Rank: Rank2, Copy: 0},
	}
	playedSingles := []Card{
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
		{Suit: SuitSpade, Rank: Rank2, Copy: 0},
	}
	playedPair := []Card{
		{Suit: SuitDiamond, Rank: Rank3, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank3, Copy: 1},
	}

	if ValidatePlay(playedSingles, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected loose trump singles to be invalid when an actual trump pair is available")
	}
	if !ValidatePlay(playedPair, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected the available actual pair to be valid")
	}
}

func TestValidateFollowingTripleCountsAsPairWhenAllSuitMustBePlayed(t *testing.T) {
	level := Rank4
	trumpSuit := SuitHeart
	lead := []Card{
		{Suit: SuitClub, Rank: RankQ, Copy: 0},
		{Suit: SuitClub, Rank: RankQ, Copy: 1},
		{Suit: SuitClub, Rank: RankJ, Copy: 0},
		{Suit: SuitClub, Rank: RankJ, Copy: 1},
		{Suit: SuitClub, Rank: RankK, Copy: 0},
		{Suit: SuitClub, Rank: RankA, Copy: 0},
	}
	hand := []Card{
		{Suit: SuitClub, Rank: Rank9, Copy: 0},
		{Suit: SuitClub, Rank: Rank9, Copy: 1},
		{Suit: SuitClub, Rank: Rank9, Copy: 2},
		{Suit: SuitClub, Rank: RankJ, Copy: 2},
		{Suit: SuitClub, Rank: RankQ, Copy: 2},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0},
	}
	played := append([]Card(nil), hand...)

	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected a triple to satisfy the required pair when all lead-suit cards must be played")
	}
}

func TestValidateFollowingAllowsTrumpSinglesWhenNoTrumpPairAvailable(t *testing.T) {
	level := Rank4
	trumpSuit := SuitDiamond
	lead := []Card{
		{Suit: SuitHeart, Rank: RankQ, Copy: 0},
		{Suit: SuitHeart, Rank: RankQ, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitDiamond, Rank: Rank6, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank8, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank9, Copy: 0},
		{Suit: SuitSpade, Rank: Rank4, Copy: 0},
	}
	played := []Card{
		{Suit: SuitDiamond, Rank: Rank6, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank8, Copy: 0},
	}

	if pairs := countAvailablePairs(hand, trumpSuit, trumpSuit, level); pairs != 0 {
		t.Fatalf("test hand should have no trump pair, got %d", pairs)
	}
	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected loose trump singles to be playable when no trump pair is available")
	}
}

func TestValidateFollowingRequiresLargestAvailableTractor(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart
	lead := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
		{Suit: SuitSpade, Rank: Rank8, Copy: 0},
		{Suit: SuitSpade, Rank: Rank8, Copy: 1},
		{Suit: SuitSpade, Rank: Rank9, Copy: 0},
		{Suit: SuitSpade, Rank: Rank9, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitSpade, Rank: Rank3, Copy: 0},
		{Suit: SuitSpade, Rank: Rank3, Copy: 1},
		{Suit: SuitSpade, Rank: Rank4, Copy: 0},
		{Suit: SuitSpade, Rank: Rank4, Copy: 1},
		{Suit: SuitSpade, Rank: Rank5, Copy: 0},
		{Suit: SuitSpade, Rank: Rank5, Copy: 1},
		{Suit: SuitSpade, Rank: RankJ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
	}
	shortTractor := []Card{
		{Suit: SuitSpade, Rank: Rank3, Copy: 0},
		{Suit: SuitSpade, Rank: Rank3, Copy: 1},
		{Suit: SuitSpade, Rank: Rank4, Copy: 0},
		{Suit: SuitSpade, Rank: Rank4, Copy: 1},
		{Suit: SuitSpade, Rank: RankJ, Copy: 0},
		{Suit: SuitSpade, Rank: RankQ, Copy: 0},
	}
	fullTractor := []Card{
		{Suit: SuitSpade, Rank: Rank3, Copy: 0},
		{Suit: SuitSpade, Rank: Rank3, Copy: 1},
		{Suit: SuitSpade, Rank: Rank4, Copy: 0},
		{Suit: SuitSpade, Rank: Rank4, Copy: 1},
		{Suit: SuitSpade, Rank: Rank5, Copy: 0},
		{Suit: SuitSpade, Rank: Rank5, Copy: 1},
	}

	if ValidatePlay(shortTractor, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected short tractor plus singles to be invalid when a longer same-suit tractor is available")
	}
	if !ValidatePlay(fullTractor, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected the largest available same-suit tractor to be valid")
	}
}

func TestValidateFollowingAllowsDiscardWhenVoidEvenWithTrumpCover(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart
	lead := []Card{
		{Suit: SuitClub, Rank: Rank5, Copy: 0},
		{Suit: SuitClub, Rank: Rank5, Copy: 1},
		{Suit: SuitClub, Rank: Rank6, Copy: 0},
		{Suit: SuitClub, Rank: Rank6, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitHeart, Rank: Rank7, Copy: 0},
		{Suit: SuitHeart, Rank: Rank7, Copy: 1},
		{Suit: SuitHeart, Rank: Rank8, Copy: 0},
		{Suit: SuitHeart, Rank: Rank8, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitDiamond, Rank: RankQ, Copy: 0},
		{Suit: SuitDiamond, Rank: RankJ, Copy: 0},
	}
	discard := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitDiamond, Rank: RankQ, Copy: 0},
		{Suit: SuitDiamond, Rank: RankJ, Copy: 0},
	}
	trumpCover := []Card{
		{Suit: SuitHeart, Rank: Rank7, Copy: 0},
		{Suit: SuitHeart, Rank: Rank7, Copy: 1},
		{Suit: SuitHeart, Rank: Rank8, Copy: 0},
		{Suit: SuitHeart, Rank: Rank8, Copy: 1},
	}

	if !ValidatePlay(discard, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected off-suit discard to be legal when void in the lead suit")
	}
	if !ValidatePlay(trumpCover, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected matching trump tractor cover to also be legal")
	}
}

func TestValidateFollowingAllowsScreenshotClub10PairDiscardWhenVoid(t *testing.T) {
	level := Rank6
	trumpSuit := SuitHeart
	lead := []Card{
		{Suit: SuitDiamond, Rank: Rank10, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank10, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitClub, Rank: Rank10, Copy: 0},
		{Suit: SuitClub, Rank: Rank10, Copy: 1},
		{Suit: SuitHeart, Rank: Rank4, Copy: 0},
		{Suit: SuitHeart, Rank: Rank4, Copy: 1},
	}
	played := []Card{
		{Suit: SuitClub, Rank: Rank10, Copy: 0},
		{Suit: SuitClub, Rank: Rank10, Copy: 1},
	}

	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Fatal("expected club 10 pair discard to be legal when void in diamonds")
	}
}

func TestAISafePlayMayDiscardWhenVoidEvenWithTrumpCover(t *testing.T) {
	level := Rank5
	trumpSuit := SuitHeart
	lead := []Card{
		{Suit: SuitDiamond, Rank: RankK, Copy: 0}, {Suit: SuitDiamond, Rank: RankK, Copy: 1},
		{Suit: SuitDiamond, Rank: RankQ, Copy: 0}, {Suit: SuitDiamond, Rank: RankQ, Copy: 1},
		{Suit: SuitDiamond, Rank: Rank7, Copy: 0}, {Suit: SuitDiamond, Rank: Rank7, Copy: 1},
		{Suit: SuitDiamond, Rank: Rank6, Copy: 0}, {Suit: SuitDiamond, Rank: Rank6, Copy: 1},
	}
	hand := []Card{
		{Suit: SuitClub, Rank: Rank10, Copy: 0}, {Suit: SuitClub, Rank: RankJ, Copy: 0},
		{Suit: SuitClub, Rank: RankQ, Copy: 0}, {Suit: SuitClub, Rank: RankQ, Copy: 1},
		{Suit: SuitSpade, Rank: Rank9, Copy: 0}, {Suit: SuitSpade, Rank: Rank9, Copy: 1}, {Suit: SuitSpade, Rank: Rank9, Copy: 2},
		{Suit: SuitHeart, Rank: Rank3, Copy: 0}, {Suit: SuitHeart, Rank: Rank3, Copy: 1}, {Suit: SuitHeart, Rank: Rank3, Copy: 2},
		{Suit: SuitHeart, Rank: Rank4, Copy: 0}, {Suit: SuitHeart, Rank: Rank4, Copy: 1},
		{Suit: SuitHeart, Rank: Rank6, Copy: 0}, {Suit: SuitHeart, Rank: Rank7, Copy: 0},
		{Suit: SuitHeart, Rank: Rank8, Copy: 0}, {Suit: SuitHeart, Rank: Rank8, Copy: 1}, {Suit: SuitHeart, Rank: Rank8, Copy: 2}, {Suit: SuitHeart, Rank: Rank8, Copy: 3},
		{Suit: SuitHeart, Rank: RankQ, Copy: 0}, {Suit: SuitHeart, Rank: RankQ, Copy: 1}, {Suit: SuitHeart, Rank: RankQ, Copy: 2},
		{Suit: SuitHeart, Rank: RankK, Copy: 0}, {Suit: SuitHeart, Rank: RankA, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank2, Copy: 0}, {Suit: SuitClub, Rank: Rank2, Copy: 0}, {Suit: SuitSpade, Rank: Rank2, Copy: 0}, {Suit: SuitHeart, Rank: Rank2, Copy: 0},
		{Suit: SuitDiamond, Rank: Rank5, Copy: 0}, {Suit: SuitDiamond, Rank: Rank5, Copy: 1}, {Suit: SuitSpade, Rank: Rank5, Copy: 0},
		{Suit: SuitJoker, Rank: RankSmallJoker, Copy: 0}, {Suit: SuitJoker, Rank: RankBigJoker, Copy: 0},
	}
	player := &Player{Position: PositionNorth, Hand: append([]Card(nil), hand...)}
	trick := NewTrick(PositionSouth, trumpSuit, level)
	trick.AddPlay(PositionSouth, lead)

	play := aiSafePlay(player, trick, trumpSuit, level)
	if !ValidatePlay(play, lead, hand, nil, trumpSuit, level) {
		t.Fatalf("aiSafePlay should return a valid follow play, got %v", play)
	}
}

// --- 4-Deck Multi-Pair Tests ---

func TestMultiPairDetectionSameRankSuit(t *testing.T) {
	// 4 copies of the same card (same rank + same suit) should be detected as 1 quad group
	level := Rank10
	trumpSuit := SuitHeart

	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 2},
		{Suit: SuitSpade, Rank: RankA, Copy: 3},
	}

	groups := AnalyzePlay(cards, trumpSuit, level)

	quadCount := 0
	pairCount := 0
	singleCount := 0
	for _, g := range groups {
		if g.IsQuad {
			quadCount++
		}
		if g.IsPair {
			pairCount++
		}
		if g.IsSingle {
			singleCount++
		}
	}
	if quadCount != 1 {
		t.Errorf("Expected 1 quad group from 4 copies of same card, got %d", quadCount)
	}
	if pairCount != 0 {
		t.Errorf("Expected 0 pair groups from 4 copies of same card (quad should dominate), got %d", pairCount)
	}
	if singleCount != 0 {
		t.Errorf("Expected 0 singles from 4 copies of same card, got %d", singleCount)
	}
	totalGroupCards := 0
	for _, g := range groups {
		totalGroupCards += len(g.Cards)
	}
	if totalGroupCards != 4 {
		t.Errorf("Expected total 4 cards in groups, got %d", totalGroupCards)
	}
}

func TestMultiPairLeadValid(t *testing.T) {
	// Leading with 2 pairs (4 cards of same rank+suit) should be valid
	level := Rank10
	trumpSuit := SuitHeart

	// 4 copies of SpadeA = 2 pairs
	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 2},
		{Suit: SuitSpade, Rank: RankA, Copy: 3},
	}

	hand := make([]Card, len(cards))
	copy(hand, cards)
	otherHands := [][]Card{
		{{Suit: SuitClub, Rank: RankK, Copy: 0}},
		{{Suit: SuitDiamond, Rank: RankK, Copy: 0}},
		{},
	}

	if !ValidatePlay(cards, nil, hand, otherHands, trumpSuit, level) {
		t.Error("Leading with 2 pairs (4 same cards) should be valid")
	}

	// playType should detect 4 same-rank cards as quad (四张同点)
	pt := playType(cards, trumpSuit, level)
	if pt != 4 {
		t.Errorf("playType(4 copies) = %d, expected 4 (quad, 四张同点)", pt)
	}
}

func TestMultiPairNotTractor(t *testing.T) {
	// 4 copies of same card (same rank+suit) should NOT be a tractor
	// (need consecutive ranks for tractor)
	level := Rank10
	trumpSuit := SuitHeart

	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 2},
		{Suit: SuitSpade, Rank: RankA, Copy: 3},
	}

	groups := AnalyzePlay(cards, trumpSuit, level)
	for _, g := range groups {
		if g.IsTractor {
			t.Error("4 copies of same rank+suit should NOT be detected as a tractor")
			return
		}
	}
}

func TestQuadLeadBeatsOrdinaryPairTractorFollow(t *testing.T) {
	level := Rank10
	trumpSuit := SuitHeart

	lead := []Card{
		{Suit: SuitSpade, Rank: Rank3, Copy: 0},
		{Suit: SuitSpade, Rank: Rank3, Copy: 1},
		{Suit: SuitSpade, Rank: Rank3, Copy: 2},
		{Suit: SuitSpade, Rank: Rank3, Copy: 3},
	}
	response := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 1},
	}

	if !ValidatePlay(response, lead, response, nil, trumpSuit, level) {
		t.Fatal("same-suit AAKK tractor should be a legal forced follow to a four-card lead")
	}
	leadSuit := EffectiveSuit(lead[0], trumpSuit, level)
	if cmp := comparePlays(response, lead, lead, trumpSuit, level, leadSuit); cmp >= 0 {
		t.Fatalf("ordinary AAKK tractor must not beat four 3s, compare=%d", cmp)
	}
	plays := [][]Card{lead, response}
	if winner := DetermineTrickWinner(plays, trumpSuit, level); winner != 0 {
		t.Fatalf("four 3s should remain the winning play, got winner index %d", winner)
	}
}

func TestMultiPairFollowStructure(t *testing.T) {
	// Leading 2 pairs (4 cards), follower with 4 copies of same rank should match
	level := Rank10
	trumpSuit := SuitHeart

	// Lead: 2 pairs of SpadeK
	lead := []Card{
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 1},
		{Suit: SuitSpade, Rank: RankK, Copy: 2},
		{Suit: SuitSpade, Rank: RankK, Copy: 3},
	}

	// Follower has 4 Spade7 = 2 pairs of Spade7
	hand := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
		{Suit: SuitSpade, Rank: Rank7, Copy: 2},
		{Suit: SuitSpade, Rank: Rank7, Copy: 3},
	}

	// Play all 4 Spade7 — should be valid following play (same count, same suit)
	played := []Card{
		{Suit: SuitSpade, Rank: Rank7, Copy: 0},
		{Suit: SuitSpade, Rank: Rank7, Copy: 1},
		{Suit: SuitSpade, Rank: Rank7, Copy: 2},
		{Suit: SuitSpade, Rank: Rank7, Copy: 3},
	}

	if !ValidatePlay(played, lead, hand, nil, trumpSuit, level) {
		t.Error("Following 2-pair lead with 2 pairs should be valid")
	}
}

func TestMultiPairSeparateGroups(t *testing.T) {
	// 2 pairs of SpadeA + normal pair of SpadeK:
	// A and K are consecutive ranks, so this forms 1 tractor (KK AA) + 1 remaining pair (AA)
	level := Rank10
	trumpSuit := SuitHeart

	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 2},
		{Suit: SuitSpade, Rank: RankA, Copy: 3},
		{Suit: SuitSpade, Rank: RankK, Copy: 0},
		{Suit: SuitSpade, Rank: RankK, Copy: 1},
	}

	groups := AnalyzePlay(cards, trumpSuit, level)

	totalCards := 0
	tractorCount := 0
	pairCount := 0
	for _, g := range groups {
		totalCards += len(g.Cards)
		if g.IsTractor {
			tractorCount++
		}
		if g.IsPair {
			pairCount++
		}
	}
	// A and K are consecutive: 1 tractor (KK AA) + 1 remaining pair (AA) = 2 groups, 6 cards
	if tractorCount != 1 {
		t.Errorf("Expected 1 tractor from consecutive A+K pairs, got %d", tractorCount)
	}
	if pairCount != 1 {
		t.Errorf("Expected 1 remaining pair of SpadeA, got %d", pairCount)
	}
	if totalCards != 6 {
		t.Errorf("Expected 6 total cards in groups, got %d", totalCards)
	}
}

func TestFindPairsMultiCard(t *testing.T) {
	// Test that findPairsInCards returns 2 pairs for 4 copies
	level := Rank10
	trumpSuit := SuitHeart

	cards := []Card{
		{Suit: SuitSpade, Rank: RankA, Copy: 0},
		{Suit: SuitSpade, Rank: RankA, Copy: 1},
		{Suit: SuitSpade, Rank: RankA, Copy: 2},
		{Suit: SuitSpade, Rank: RankA, Copy: 3},
	}

	pairs := findPairsInCards(cards, trumpSuit, level)
	if len(pairs) != 2 {
		t.Errorf("Expected 2 pairs from 4 copies of same card, got %d", len(pairs))
	}
	for i, p := range pairs {
		if len(p) != 2 {
			t.Errorf("Pair %d has %d cards, expected 2", i, len(p))
		}
	}

	// Verify all 4 cards are covered and no duplicates
	seen := make(map[Card]bool)
	for _, p := range pairs {
		for _, c := range p {
			if seen[c] {
				t.Errorf("Card %v appears in multiple pairs", c)
			}
			seen[c] = true
		}
	}
	if len(seen) != 4 {
		t.Errorf("Expected 4 unique cards across pairs, got %d", len(seen))
	}
}
