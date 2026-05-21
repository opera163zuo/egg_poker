package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	baseui "github.com/smallnest/upgrade_poker/ui"
)

// GamePhase represents the current phase of the game
type GamePhase int

const (
	PhaseDealing GamePhase = iota
	PhaseBidding
	PhaseDiscarding
	PhasePlaying
	PhaseScoring
	PhaseGameOver
)

// Game represents the overall game state
type Game struct {
	Players     [4]*Player
	Deck        []Card
	BottomCards []Card
	TrumpSuit   Suit
	Level       [2]Rank
	Dealer      PlayerPosition
	CurrentBid  *Bid
	Phase       GamePhase

	CurrentTrick *Trick
	TrickCount   int
	TrickWinner  PlayerPosition

	TeamScore [2]int

	rng *rand.Rand

	ui        baseui.GameUI
	drawOrder []Card // current hand display order (maps index to Card)

	uiPhase           baseui.UIPhase
	uiMessage         string
	uiButtons         []baseui.ButtonSpec
	uiBidChoices      []baseui.BidChoice
	uiWaitingForHuman bool
	uiSelectedIdx     map[int]bool
	uiDiscardCount    int
	uiTrickWinner     PlayerPosition
	uiTrickPoints     int
	uiDealCounts      [4]int
	uiDealCard        Card
	uiDealCardActive  bool
	uiDealProgress    float64
	uiBidReveals      [4][]Card
	uiThinkingPos     PlayerPosition
	uiThinking        bool

	handsPlayed int
	bidder      PlayerPosition

	lastResultSummary string
	flowTestMode      bool

	playAudit  func(playAuditEvent)
	trickAudit func(trickAuditEvent)
}

type playAuditEvent struct {
	HandNumber  int
	TrickNumber int
	Player      PlayerPosition
	LeadPlayer  PlayerPosition
	TrumpSuit   Suit
	Level       Rank
	HandBefore  []Card
	LeadCards   []Card
	Played      []Card
}

type trickAuditEvent struct {
	HandNumber  int
	TrickNumber int
	LeadPlayer  PlayerPosition
	TrumpSuit   Suit
	Level       Rank
	Plays       map[PlayerPosition][]Card
	Winner      PlayerPosition
	Points      int
}

type BottomScoreResult struct {
	Captured    bool
	Winner      PlayerPosition
	BasePoints  int
	Multiplier  int
	TotalPoints int
}

func NewGame(gameUI baseui.GameUI) *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	g := &Game{
		Level:         [2]Rank{Rank3, Rank3},
		rng:           rng,
		ui:            gameUI,
		uiPhase:       baseui.PhaseWelcome,
		uiSelectedIdx: map[int]bool{},
	}

	g.Players[PositionSouth] = NewPlayer(PositionSouth, true)
	g.Players[PositionWest] = NewPlayer(PositionWest, false)
	g.Players[PositionNorth] = NewPlayer(PositionNorth, false)
	g.Players[PositionEast] = NewPlayer(PositionEast, false)

	g.Dealer = PlayerPosition(rng.Intn(4))
	g.bidder = g.Dealer

	return g
}

func (g *Game) SetFlowTestMode(enabled bool) {
	g.flowTestMode = enabled
}

func (g *Game) DealerTeam() Team {
	return PlayerTeam(g.Dealer)
}

func (g *Game) DealerLevel() Rank {
	return g.Level[g.DealerTeam()]
}

func (g *Game) OpponentTeam() Team {
	if g.DealerTeam() == Team0 {
		return Team1
	}
	return Team0
}

func (g *Game) resetForNewMatch() {
	flowTestMode := g.flowTestMode
	ng := NewGame(g.ui)
	ng.flowTestMode = flowTestMode
	*g = *ng
}

func (g *Game) waitAction() (baseui.UIAction, bool) {
	action := g.ui.WaitAction()
	if action.Type == baseui.ActionRestart {
		return action, true
	}
	return action, false
}

func (g *Game) waitActionOrTimeout(d time.Duration) (baseui.UIAction, bool, bool) {
	action, timedOut := g.ui.WaitActionOrTimeout(d)
	if action.Type == baseui.ActionRestart {
		return action, false, true
	}
	return action, timedOut, false
}

func (g *Game) applyBid(bid *Bid) {
	if bid == nil {
		return
	}
	b := *bid
	g.CurrentBid = &b
	g.TrumpSuit = GetTrumpSuit(&b)
	g.bidder = b.Player
	g.revealBidCards(b)
}

func (g *Game) revealBidCards(bid Bid) {
	needed := bidRevealCount(bid)
	if needed == 0 {
		return
	}
	player := g.Players[bid.Player]
	if player == nil {
		return
	}

	revealed := make([]Card, 0, needed)
	level := g.DealerLevel()
	for _, card := range player.Hand {
		if bid.Type == BidPairJoker {
			if card.Suit != SuitJoker {
				continue
			}
		} else if card.Rank != level || card.Suit != bid.Suit {
			continue
		}
		revealed = append(revealed, card)
		if len(revealed) == needed {
			break
		}
	}
	if len(revealed) > 0 {
		g.uiBidReveals[bid.Player] = revealed
	}
}

func bidRevealCount(bid Bid) int {
	switch bid.Type {
	case BidSingleLevel:
		return 1
	case BidPairLevel, BidPairJoker:
		return 2
	case BidTripleLevel:
		return 3
	case BidQuadLevel:
		return 4
	default:
		return 0
	}
}

func (g *Game) Deal() {
	g.Deck = NewDeck()
	ShuffleDeck(g.Deck, g.rng)
	g.uiBidReveals = [4][]Card{}

	for i := range g.Players {
		g.Players[i].Hand = make([]Card, 0)
	}

	idx := 0
	for round := 0; round < 52; round++ {
		for player := 0; player < 4; player++ {
			g.Players[player].AddCard(g.Deck[idx])
			idx++
		}
	}

	g.BottomCards = make([]Card, 8)
	copy(g.BottomCards, g.Deck[idx:idx+8])
}

// DealAnimated deals cards one by one. Level cards can trigger bidding to
// decide the trump suit; only the opening hand can use the bidder as dealer.
func (g *Game) DealAnimated() bool {
	g.Deck = NewDeck()
	ShuffleDeck(g.Deck, g.rng)

	for i := range g.Players {
		g.Players[i].Hand = make([]Card, 0)
	}
	g.uiDealCounts = [4]int{}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
	g.uiBidReveals = [4][]Card{}
	g.CurrentBid = nil
	g.TrumpSuit = SuitJoker
	g.setPhase(baseui.PhaseDealing)

	idx := 0
	for round := 0; round < 52; round++ {
		for player := 0; player < 4; player++ {
			card := g.Deck[idx]
			g.Players[player].AddCard(card)
			g.uiDealCounts[player]++
			idx++
			if PlayerPosition(player) == PositionSouth && g.Players[player].IsHuman {
				g.animateHumanDealCard(card)
			}
			if restarted := g.tryDealTimeBid(PlayerPosition(player), card); restarted {
				return true
			}
		}
	}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
	g.render()

	g.BottomCards = make([]Card, 8)
	copy(g.BottomCards, g.Deck[idx:idx+8])
	g.finalizeBiddingAfterDeal()

	// Brief pause to show final state
	if g.ui != nil {
		g.ui.SleepForRedraw(150 * time.Millisecond)
	}
	return false
}

func (g *Game) tryDealTimeBid(pos PlayerPosition, dealt Card) bool {
	level := g.DealerLevel()
	if dealt.Rank != level {
		return false
	}

	player := g.Players[pos]
	if player == nil {
		return false
	}
	validBids := g.validBidsForPlayer(player, level)
	if len(validBids) == 0 {
		return false
	}

	if player.IsHuman {
		g.setBidOptions(validBids)
		g.setPhase(baseui.PhaseBidding)
		if g.CurrentBid == nil {
			g.showMessage(g.bidPrompt(false), nil)
		} else {
			g.showMessage(g.bidPrompt(true), nil)
		}
		for {
			action, restarted := g.waitAction()
			if restarted {
				return true
			}
			if action.Type == baseui.ActionBid {
				if bid := g.matchBidAction(validBids, action); bid != nil {
					verb := g.bidVerb()
					b := *bid
					b.Player = player.Position
					g.applyBid(&b)
					g.showMessage(fmt.Sprintf("你%s：%s", verb, bidDisplayText(b)), nil)
					if g.ui != nil {
						g.ui.SleepForRedraw(450 * time.Millisecond)
					}
					break
				}
			}
			if action.Type == baseui.ActionPass {
				break
			}
		}
		g.uiBidChoices = nil
		g.showMessage("", nil)
		g.setPhase(baseui.PhaseDealing)
		return false
	}

	bid := g.aiBidSimple(player, validBids)
	if bid == nil {
		return false
	}
	verb := g.bidVerb()
	g.applyBid(bid)
	g.setPhase(baseui.PhaseBidding)
	g.showMessage(fmt.Sprintf("%s%s：%s",
		formatPosition(bid.Player), verb, bidDisplayText(*bid)), nil)
	if g.ui != nil {
		g.ui.SleepForRedraw(650 * time.Millisecond)
	}
	g.showMessage("", nil)
	g.setPhase(baseui.PhaseDealing)
	return false
}

func (g *Game) bidPrompt(counter bool) string {
	if g.handsPlayed == 0 {
		if counter {
			return "发到更强级牌，可以反主"
		}
		return "发到级牌，可以亮主"
	}
	if counter {
		return "发到更强级牌，可以反花色"
	}
	return "发到级牌，可以翻花色"
}

func (g *Game) bidVerb() string {
	if g.handsPlayed == 0 {
		if g.CurrentBid != nil {
			return "反主"
		}
		return "亮主"
	}
	if g.CurrentBid != nil {
		return "反花色"
	}
	return "翻花色"
}

func (g *Game) finalizeBiddingAfterDeal() {
	if g.CurrentBid != nil {
		g.TrumpSuit = GetTrumpSuit(g.CurrentBid)
		if g.handsPlayed == 0 {
			g.Dealer = g.bidder
		}
		g.setPhase(baseui.PhaseBidding)
		g.showMessage(fmt.Sprintf("主家确定：%s，主牌：%s", formatPosition(g.Dealer), trumpDisplayName(g.TrumpSuit)), nil)
		if g.ui != nil {
			g.ui.SleepForRedraw(800 * time.Millisecond)
		}
		g.showMessage("", nil)
		g.setPhase(baseui.PhaseDealing)
	} else {
		g.forceBottomTrump()
	}
	level := g.DealerLevel()
	for _, p := range g.Players {
		p.SortHand(g.TrumpSuit, level)
	}
}

func (g *Game) forceBottomTrump() {
	g.TrumpSuit = SuitSpade
	if len(g.BottomCards) > 0 {
		for _, c := range g.BottomCards {
			if c.Suit != SuitJoker {
				g.TrumpSuit = c.Suit
				break
			}
		}
	}
	g.setPhase(baseui.PhaseBidding)
	g.showMessage(fmt.Sprintf("底牌定主：%s", trumpDisplayName(g.TrumpSuit)), nil)
	if g.ui != nil {
		g.ui.SleepForRedraw(800 * time.Millisecond)
	}
	g.showMessage("", nil)
	g.setPhase(baseui.PhaseDealing)
}

func (g *Game) animateHumanDealCard(card Card) {
	if g.ui == nil {
		return
	}
	g.uiDealCard = card
	g.uiDealCardActive = true
	steps := []struct {
		progress float64
		pause    time.Duration
	}{
		{0.00, 65 * time.Millisecond},
		{0.18, 18 * time.Millisecond},
		{0.34, 18 * time.Millisecond},
		{0.50, 18 * time.Millisecond},
		{0.66, 18 * time.Millisecond},
		{0.82, 18 * time.Millisecond},
		{1.00, 24 * time.Millisecond},
	}
	for _, step := range steps {
		g.uiDealProgress = step.progress
		g.render()
		g.ui.SleepForRedraw(step.pause)
	}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
	g.render()
}

// RunBiddingPhase handles bidding phase
func (g *Game) RunBiddingPhase() bool {
	level := g.DealerLevel()
	g.CurrentBid = nil
	g.TrumpSuit = SuitJoker
	g.bidder = g.Dealer
	g.uiBidChoices = nil
	g.uiBidReveals = [4][]Card{}
	g.showMessage("第一局抢主阶段开始", nil)
	if g.ui != nil {
		g.ui.SleepForRedraw(500 * time.Millisecond)
	}

	// Start with dealer's right-hand neighbor (clockwise: 下→右→上→左→下)
	pos := g.Dealer.Next()

	consecutivePasses := 0
	hasBid := false
	locked := false

	for !locked {
		player := g.Players[pos]

		validBids := g.validBidsForPlayer(player, level)

		if len(validBids) == 0 {
			consecutivePasses++
		} else if player.IsHuman {
			g.setBidOptions(validBids)
			g.setPhase(baseui.PhaseBidding)
			g.showMessage("请选择亮主方式", nil)

			waitingBid := true
			for waitingBid {
				action, restarted := g.waitAction()
				if restarted {
					return true
				}
				if action.Type == baseui.ActionBid {
					if bid := g.matchBidAction(validBids, action); bid != nil {
						b := *bid
						b.Player = player.Position
						g.applyBid(&b)
						hasBid = true
						consecutivePasses = 0
						if bidLocksBidding(b) {
							locked = true
						}
						waitingBid = false
					}
				} else if action.Type == baseui.ActionPass {
					consecutivePasses++
					waitingBid = false
				}
			}
			g.uiBidChoices = nil
			g.showMessage("", nil)
		} else {
			bid := g.aiBidSimple(player, validBids)
			if bid != nil {
				g.applyBid(bid)
				hasBid = true
				consecutivePasses = 0
				g.setPhase(baseui.PhaseBidding)
				g.showMessage(fmt.Sprintf("%s亮主：%s", formatPosition(bid.Player), bidDisplayText(*bid)), nil)
				if g.ui != nil {
					g.ui.SleepForRedraw(850 * time.Millisecond)
				}
				if bidLocksBidding(*bid) {
					locked = true
				}
			} else {
				consecutivePasses++
			}
		}

		// Check end conditions
		if locked {
			break
		}
		if hasBid && consecutivePasses >= 4 {
			break // full cycle with no override
		}
		if !hasBid && consecutivePasses >= 4 {
			break // all passed, re-deal
		}

		pos = pos.Next()
	}

	// Finalize dealer and trump
	if g.CurrentBid != nil {
		g.TrumpSuit = GetTrumpSuit(g.CurrentBid)
		// First hand: bidder becomes dealer
		// Subsequent hands: dealer is already set from HandleUpgrade, don't change
		if g.handsPlayed == 0 {
			g.Dealer = g.bidder
		}
		// On subsequent hands, g.Dealer stays as set by HandleUpgrade
		g.setPhase(baseui.PhaseBidding)
		g.showMessage(fmt.Sprintf("主家确定：%s，主牌：%s", formatPosition(g.Dealer), trumpDisplayName(g.TrumpSuit)), nil)
		if g.ui != nil {
			g.ui.SleepForRedraw(850 * time.Millisecond)
		}
		g.showMessage("", nil)
	} else {
		// No one bid: flip first bottom card to determine trump suit
		if len(g.BottomCards) > 0 {
			g.TrumpSuit = g.BottomCards[0].Suit
			if g.BottomCards[0].IsJoker() {
				g.TrumpSuit = SuitJoker // Joker means no trump
			}
		} else {
			g.TrumpSuit = SuitJoker
		}
	}

	for _, p := range g.Players {
		p.SortHand(g.TrumpSuit, level)
	}
	return false
}

func bidLocksBidding(bid Bid) bool {
	return bid.Type == BidQuadLevel
}

func (g *Game) validBidsForPlayer(player *Player, level Rank) []Bid {
	possibleBids := CanBid(player, level)
	validBids := make([]Bid, 0, len(possibleBids))
	for _, bid := range possibleBids {
		if g.CurrentBid == nil || CanOverrideBid(bid, *g.CurrentBid) {
			validBids = append(validBids, bid)
		}
	}
	return validBids
}

func (g *Game) aiBidSimple(player *Player, validBids []Bid) *Bid {
	for _, bid := range validBids {
		if bid.Type == BidQuadLevel {
			return &bid
		}
	}
	for _, bid := range validBids {
		if bid.Type == BidTripleLevel {
			return &bid
		}
	}
	for _, bid := range validBids {
		if bid.Type == BidPairLevel {
			return &bid
		}
	}
	for _, bid := range validBids {
		if bid.Type == BidSingleLevel {
			return &bid
		}
	}
	return nil
}

func bidDisplayText(bid Bid) string {
	if bid.Suit == SuitJoker || bid.Type == BidPairJoker {
		return bid.Type.String()
	}
	return bid.Suit.String() + " " + bid.Type.String()
}

func trumpDisplayName(suit Suit) string {
	if suit == SuitJoker {
		return "无主"
	}
	return suit.String()
}

// DiscardBottom handles the dealer picking up and discarding bottom cards
func (g *Game) DiscardBottom() bool {
	dealer := g.Players[g.Dealer]

	if dealer.IsHuman {
		// Step 1: Dealer takes bottom cards into hand
		dealer.Hand = append(dealer.Hand, g.BottomCards...)
		dealer.SortHand(g.TrumpSuit, g.DealerLevel())

		// Step 2: Set phase to Discard — GUI shows bottom cards in center
		// and displays dealer's full hand (including the former bottom cards)
		g.uiDiscardCount = 8
		g.setPhase(baseui.PhaseDiscard)

		// Step 3: Let human select 8 cards to discard from the complete hand
		for {
			action, restarted := g.waitAction()
			if restarted {
				return true
			}
			if action.Type == baseui.ActionPlay && len(action.CardIdx) == 8 {
				var discards []Card
				for _, idx := range action.CardIdx {
					if idx >= 0 && idx < len(g.drawOrder) {
						discards = append(discards, g.drawOrder[idx])
					}
				}
				if len(discards) == 8 {
					dealer.RemoveCards(discards)
					g.BottomCards = discards
					break
				}
			}
		}
		g.uiDiscardCount = 0
		g.setPhase(baseui.PhasePlaying)
	} else {
		dealer.Hand = append(dealer.Hand, g.BottomCards...)
		dealer.SortHand(g.TrumpSuit, g.DealerLevel())
		g.BottomCards = aiDiscard(dealer, g.TrumpSuit, g.DealerLevel())
	}

	dealer.SortHand(g.TrumpSuit, g.DealerLevel())
	return false
}

// PlayTrickFromLead handles one trick
func (g *Game) PlayTrickFromLead(leadPlayer PlayerPosition) (PlayerPosition, bool) {
	level := g.DealerLevel()
	trick := NewTrick(leadPlayer, g.TrumpSuit, level)
	g.CurrentTrick = trick

	currentPlayer := leadPlayer
	for i := 0; i < 4; i++ {
		player := g.Players[currentPlayer]

		var cards []Card
		var restarted bool
		if player.IsHuman {
			g.uiWaitingForHuman = true
			g.render()
			cards, restarted = g.humanPlayCards(player, trick)
			g.uiWaitingForHuman = false
			if restarted {
				g.render()
				return leadPlayer, true
			}
			g.render()
		} else {
			// Show thinking animation for AI
			g.uiThinkingPos = currentPlayer
			g.uiThinking = true
			g.render()
			g.ui.SleepForRedraw(300 * time.Millisecond)
			g.uiThinking = false
			g.render()
			cards = aiPlay(player, trick, g)
		}

		if g.playAudit != nil {
			leadCards := []Card(nil)
			if trick.PlayerCount() > 0 {
				leadCards = append(leadCards, trick.LeadCards()...)
			}
			g.playAudit(playAuditEvent{
				HandNumber:  g.handsPlayed + 1,
				TrickNumber: g.TrickCount + 1,
				Player:      currentPlayer,
				LeadPlayer:  leadPlayer,
				TrumpSuit:   g.TrumpSuit,
				Level:       level,
				HandBefore:  append([]Card(nil), player.Hand...),
				LeadCards:   leadCards,
				Played:      append([]Card(nil), cards...),
			})
		}

		trick.AddPlay(currentPlayer, cards)
		player.RemoveCards(cards)

		// Clear selection after removing cards to prevent stale selection
		if player.IsHuman {
			g.clearSelection()
		} else {
			// AI played — render so the card is visible in the center immediately
			g.render()
		}

		// Pause so player can see each play (shorter for human since they chose)
		if player.IsHuman {
			g.ui.SleepForRedraw(250 * time.Millisecond)
		} else {
			g.ui.SleepForRedraw(750 * time.Millisecond)
		}

		currentPlayer = currentPlayer.Next()
	}

	winner := trick.Winner()
	g.TrickWinner = winner
	g.TrickCount++
	if g.trickAudit != nil {
		plays := make(map[PlayerPosition][]Card, len(trick.Plays))
		for pos, cards := range trick.Plays {
			plays[pos] = append([]Card(nil), cards...)
		}
		g.trickAudit(trickAuditEvent{
			HandNumber:  g.handsPlayed + 1,
			TrickNumber: g.TrickCount,
			LeadPlayer:  leadPlayer,
			TrumpSuit:   g.TrumpSuit,
			Level:       level,
			Plays:       plays,
			Winner:      winner,
			Points:      trick.Points(),
		})
	}

	return winner, false
}

func (g *Game) otherHands(pos PlayerPosition) [][]Card {
	otherHands := make([][]Card, 0, 3)
	for i := range g.Players {
		if i != int(pos) && g.Players[i] != nil {
			otherHands = append(otherHands, g.Players[i].Hand)
		}
	}
	return otherHands
}

func resolveLeadingThrow(cards []Card, otherHands [][]Card, trumpSuit Suit, level Rank) ([]Card, bool) {
	if len(cards) <= 1 {
		return cards, ValidatePlay(cards, nil, nil, otherHands, trumpSuit, level)
	}
	firstSuit := EffectiveSuit(cards[0], trumpSuit, level)
	for _, c := range cards[1:] {
		if EffectiveSuit(c, trumpSuit, level) != firstSuit {
			return nil, false
		}
	}
	groups := AnalyzePlay(cards, trumpSuit, level)
	totalCards := 0
	for _, group := range groups {
		totalCards += len(group.Cards)
	}
	if totalCards != len(cards) {
		return nil, false
	}
	resolved := ResolveThrow(cards, otherHands, trumpSuit, level)
	if len(resolved) == 0 {
		return nil, false
	}
	if !ValidatePlay(resolved, nil, resolved, otherHands, trumpSuit, level) {
		return nil, false
	}
	return resolved, true
}

func findFirstValidPlay(hand []Card, leadCards []Card, otherHands [][]Card, trumpSuit Suit, level Rank) []Card {
	if len(hand) == 0 {
		return nil
	}
	if len(leadCards) == 0 {
		return []Card{hand[0]}
	}

	need := len(leadCards)
	if need > len(hand) {
		return nil
	}
	leadSuit := EffectiveSuit(leadCards[0], trumpSuit, level)
	leadSuitCards := make([]Card, 0, len(hand))
	offSuitCards := make([]Card, 0, len(hand))
	for _, card := range hand {
		if EffectiveSuit(card, trumpSuit, level) == leadSuit {
			leadSuitCards = append(leadSuitCards, card)
		} else {
			offSuitCards = append(offSuitCards, card)
		}
	}

	tryCombinations := func(prefix []Card, pool []Card, choose int) []Card {
		if choose < 0 || choose > len(pool) {
			return nil
		}
		candidate := append([]Card(nil), prefix...)
		limit := 25000
		var search func(start int, remaining int) []Card
		search = func(start int, remaining int) []Card {
			if limit <= 0 {
				return nil
			}
			if remaining == 0 {
				limit--
				play := append([]Card(nil), candidate...)
				if ValidatePlay(play, leadCards, hand, otherHands, trumpSuit, level) {
					return play
				}
				return nil
			}
			for i := start; i <= len(pool)-remaining; i++ {
				candidate = append(candidate, pool[i])
				if found := search(i+1, remaining-1); found != nil {
					return found
				}
				candidate = candidate[:len(candidate)-1]
			}
			return nil
		}
		return search(0, choose)
	}

	if len(leadSuitCards) >= need {
		if found := tryCombinations(nil, leadSuitCards, need); found != nil {
			return found
		}
	} else if len(leadSuitCards) > 0 {
		if found := tryCombinations(leadSuitCards, offSuitCards, need-len(leadSuitCards)); found != nil {
			return found
		}
	} else {
		if found := tryCombinations(nil, hand, need); found != nil {
			return found
		}
	}

	return nil
}

// humanPlayCards handles human play (card selection)
func (g *Game) humanPlayCards(player *Player, trick *Trick) ([]Card, bool) {
	level := g.DealerLevel()
	g.setPhase(baseui.PhasePlaying)

	// Build other players' hands for 甩牌 validation
	otherHands := g.otherHands(player.Position)

	for {
		action, restarted := g.waitAction()
		if restarted {
			return nil, true
		}
		if action.Type == baseui.ActionPlay && len(action.CardIdx) > 0 {
			var cards []Card
			for _, idx := range action.CardIdx {
				if idx >= 0 && idx < len(g.drawOrder) {
					cards = append(cards, g.drawOrder[idx])
				}
			}

			var leadCards []Card
			if trick.PlayerCount() > 0 {
				leadCards = trick.LeadCards()
			}

			if len(leadCards) == 0 && len(cards) > 1 {
				if resolved, ok := resolveLeadingThrow(cards, otherHands, g.TrumpSuit, level); ok {
					g.clearSelection()
					return resolved, false
				}
			}

			if ValidatePlay(cards, leadCards, player.Hand, otherHands, g.TrumpSuit, level) {
				g.clearSelection()
				return cards, false
			}
			// Invalid play - show error and reset selection
			g.clearSelection()
			errMsg := g.explainInvalidPlay(cards, leadCards, player.Hand, otherHands, g.TrumpSuit, level)
			g.showMessage(errMsg, []baseui.ButtonSpec{{ID: string(baseui.ActionConfirm), Label: "[Enter:确认]", Enabled: true}})
			if _, restarted := g.waitAction(); restarted {
				return nil, true
			}
			g.showMessage("", nil)
		}
	}
}

func (g *Game) allPlayersHaveCards() bool {
	for _, player := range g.Players {
		if player == nil || len(player.Hand) == 0 {
			return false
		}
	}
	return true
}

// PlayHand plays a complete hand. Multi-card leads can end the hand before 52 tricks.
func (g *Game) PlayHand() bool {
	g.TrickCount = 0
	g.TeamScore = [2]int{0, 0}

	leadPlayer := g.Dealer
	var lastWinningPlay []Card

	for g.allPlayersHaveCards() {
		g.setPhase(baseui.PhasePlaying)
		winner, restarted := g.PlayTrickFromLead(leadPlayer)
		if restarted {
			return true
		}

		points := g.CurrentTrick.Points()
		winnerTeam := PlayerTeam(winner)
		g.TeamScore[winnerTeam] += points
		lastWinningPlay = append(lastWinningPlay[:0], g.CurrentTrick.Plays[winner]...)

		// Clear trick display and continue directly (no overlay)
		g.uiTrickWinner = winner
		g.uiTrickPoints = points
		g.uiMessage = ""
		g.CurrentTrick = nil
		leadPlayer = winner
	}

	g.handsPlayed++
	bottomResult := g.HandleBottomScore(lastWinningPlay)
	if g.shouldRevealBottom(bottomResult) {
		if g.ShowBottomScore(bottomResult) {
			return true
		}
	}
	if g.HandleUpgrade() {
		return true
	}
	return false
}

// HandleBottomScore handles the bottom card scoring
func (g *Game) HandleBottomScore(winningPlay []Card) BottomScoreResult {
	lastWinnerTeam := PlayerTeam(g.TrickWinner)
	dealerTeam := g.DealerTeam()
	bottomPoints := 0
	for _, c := range g.BottomCards {
		bottomPoints += c.Points()
	}
	result := BottomScoreResult{
		Captured:   lastWinnerTeam != dealerTeam,
		Winner:     g.TrickWinner,
		BasePoints: bottomPoints,
		Multiplier: 1,
	}

	if lastWinnerTeam != dealerTeam {
		multiplier := CalculateBottomMultiplier(winningPlay, g.TrumpSuit, g.DealerLevel())
		totalBottom := bottomPoints * multiplier
		result.Multiplier = multiplier
		result.TotalPoints = totalBottom

		if bottomPoints > 0 {
			g.TeamScore[lastWinnerTeam] += totalBottom
		}
	}
	return result
}

func (g *Game) shouldRevealBottom(result BottomScoreResult) bool {
	if result.Captured {
		return true
	}
	return g.TeamScore[g.OpponentTeam()] >= 160
}

func (g *Game) ShowBottomScore(result BottomScoreResult) bool {
	var msg string
	if result.Captured {
		msg = fmt.Sprintf("抠底！%s拿到底牌\n底牌原分：%d\n倍率：x%d\n底牌得分：%d",
			formatPosition(result.Winner), result.BasePoints, result.Multiplier, result.TotalPoints)
	} else {
		msg = fmt.Sprintf("本局已达分，亮出底牌\n庄家守住最后一墩\n底牌原分：%d\n底牌得分：0", result.BasePoints)
	}
	g.setPhase(baseui.PhaseHandResult)
	g.showMessage(msg, []baseui.ButtonSpec{{ID: string(baseui.ActionConfirm), Label: "继续结算", Enabled: true}})
	_, _, restarted := g.waitActionOrTimeout(8 * time.Second)
	if restarted {
		return true
	}
	g.showMessage("", nil)
	return false
}

// HandleUpgrade determines the upgrade result
func (g *Game) HandleUpgrade() bool {
	startLevels := g.Level
	dealerTeam := g.DealerTeam()
	opponentTeam := g.OpponentTeam()
	opponentScore := g.TeamScore[opponentTeam]

	var upgradeTeam Team
	var upgradeCount int
	newDealer := g.Dealer.Partner()

	var resultMsg string

	switch {
	case opponentScore < 160:
		upgradeTeam = dealerTeam
		upgradeCount = (160 - opponentScore + 39) / 40
		if upgradeCount <= 1 {
			resultMsg = "庄家方守庄并升1级！"
		} else {
			resultMsg = fmt.Sprintf("庄家方守庄并连升%d级！", upgradeCount)
		}
	default:
		upgradeTeam = opponentTeam
		upgradeCount = 1 + (opponentScore-160)/40
		newDealer = g.Dealer.Next()
		if upgradeCount <= 1 {
			resultMsg = "闲家上台并升1级！"
		} else {
			resultMsg = fmt.Sprintf("闲家上台并连升%d级！", upgradeCount)
		}
	}

	if upgradeCount > 0 {
		for i := 0; i < upgradeCount; i++ {
			g.Level[upgradeTeam] = NextLevel(g.Level[upgradeTeam])
		}
		resultMsg += fmt.Sprintf("\n%s方升级至 %s", formatTeam(upgradeTeam), LevelDisplayName(g.Level[upgradeTeam]))
	}

	if g.flowTestMode {
		for team := range g.Level {
			g.Level[team] = NextLevel(startLevels[team])
		}
		resultMsg += fmt.Sprintf("\n流程测试：双方推进至 我方%s / 敌方%s",
			LevelDisplayName(g.Level[Team0]), LevelDisplayName(g.Level[Team1]))
	}

	g.lastResultSummary = fmt.Sprintf("第%d局 %s | 我方%s 敌方%s",
		g.handsPlayed,
		strings.Join(strings.Fields(resultMsg), " "),
		LevelDisplayName(g.Level[Team0]),
		LevelDisplayName(g.Level[Team1]))

	// Show result
	msg := fmt.Sprintf("本局结束！\n庄家方（%s）得分：%d\n闲家方（%s）得分：%d\n%s\n下一局庄家：%s",
		formatTeam(dealerTeam), g.TeamScore[dealerTeam],
		formatTeam(opponentTeam), opponentScore,
		resultMsg, formatPosition(newDealer))

	if g.Level[Team0] >= RankGameWon {
		msg += "\n\n上下方获胜！"
		g.Phase = PhaseGameOver
	} else if g.Level[Team1] >= RankGameWon {
		msg += "\n\n左右方获胜！"
		g.Phase = PhaseGameOver
	}

	g.setPhase(baseui.PhaseHandResult)
	g.showMessage(msg, []baseui.ButtonSpec{{ID: string(baseui.ActionConfirm), Label: "下一局", Enabled: true}})
	_, _, restarted := g.waitActionOrTimeout(5 * time.Second)
	if restarted {
		return true
	}

	// Reset state for next round BEFORE rendering the empty message
	g.Dealer = newDealer
	g.CurrentBid = nil
	g.CurrentTrick = nil
	g.TrumpSuit = SuitJoker
	if g.Phase != PhaseGameOver {
		g.Phase = PhaseDealing
		g.setPhase(baseui.PhaseDealing)
	}
	g.showMessage("", nil)
	return false
}

// Run is the main game loop driven by the active UI
func (g *Game) Run() {
	for {
		g.resetForNewMatch()
		g.setPhase(baseui.PhaseWelcome)
		g.showMessage("升级（拖拉机）纸牌游戏\n四副牌 · 从3开始打 · 4人对战",
			[]baseui.ButtonSpec{{ID: string(baseui.ActionStart), Label: "[Enter:开始游戏]", Enabled: true}})
		started := false
		for {
			action, restarted := g.waitAction()
			if restarted {
				break
			}
			if action.Type == baseui.ActionStart {
				started = true
				break
			}
		}
		if !started {
			continue
		}
		g.showMessage("", nil)

		g.Phase = PhaseDealing
		restarted := false
		for g.Phase != PhaseGameOver {
			if g.DealAnimated() {
				restarted = true
				break
			}

			g.setPhase(baseui.PhaseDiscard)
			if g.DiscardBottom() {
				restarted = true
				break
			}

			if g.PlayHand() {
				restarted = true
				break
			}
		}
		if restarted {
			continue
		}

		// Game over
		g.setPhase(baseui.PhaseGameOver)
		g.showMessage("游戏结束！\n感谢游玩！", []baseui.ButtonSpec{{ID: string(baseui.ActionConfirm), Label: "[Enter:退出]", Enabled: true}})
		if _, restarted := g.waitAction(); restarted {
			continue
		}
		return
	}
}

func (g *Game) setPhase(phase baseui.UIPhase) {
	g.uiPhase = phase
	if g.ui != nil {
		g.ui.SetPhase(phase)
	}
	g.render()
}

func (g *Game) showMessage(msg string, buttons []baseui.ButtonSpec) {
	g.uiMessage = msg
	g.uiButtons = buttons
	if g.ui != nil {
		g.ui.ShowMessage(msg, buttons)
	}
	g.render()
}

func (g *Game) setBidOptions(bids []Bid) {
	g.uiBidChoices = nil
	sorted := append([]Bid(nil), bids...)
	suitOrder := map[Suit]int{SuitSpade: 0, SuitHeart: 1, SuitDiamond: 2, SuitClub: 3, SuitJoker: 4}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Priority != sorted[j].Priority {
			return sorted[i].Priority > sorted[j].Priority
		}
		return suitOrder[sorted[i].Suit] < suitOrder[sorted[j].Suit]
	})
	for _, bid := range sorted {
		suitName := bid.Suit.String()
		if bid.Suit == SuitJoker {
			suitName = "无主"
		}
		g.uiBidChoices = append(g.uiBidChoices, baseui.BidChoice{Type: bid.Type.String(), Suit: bid.Suit.String(), Text: bid.Type.String() + " " + suitName})
	}
	g.render()
}

func (g *Game) matchBidAction(validBids []Bid, action baseui.UIAction) *Bid {
	for _, bid := range validBids {
		if bid.Type.String() == action.BidType && bid.Suit.String() == action.BidSuit {
			b := bid
			return &b
		}
	}
	if len(validBids) > 0 {
		b := validBids[0]
		return &b
	}
	return nil
}

func (g *Game) clearSelection() {
	g.uiSelectedIdx = map[int]bool{}
	g.render()
}

func (g *Game) render() {
	if g.ui == nil {
		return
	}
	g.ui.Render(g.UISnapshot())
}

func (g *Game) BuildDrawOrder(pos PlayerPosition) []Card {
	player := g.Players[pos]
	if player == nil {
		return nil
	}
	level := g.DealerLevel()
	player.SortHand(g.TrumpSuit, level)
	drawOrder := make([]Card, len(player.Hand))
	copy(drawOrder, player.Hand)
	return drawOrder
}

func (g *Game) tractorMarks(cards []Card) map[Card]bool {
	marks := map[Card]bool{}
	groups := GroupBySuit(cards, g.TrumpSuit, g.DealerLevel())
	for _, group := range groups {
		for _, tractor := range findTractorsInCards(group, g.TrumpSuit, g.DealerLevel()) {
			for _, c := range tractor {
				marks[c] = true
			}
		}
	}
	return marks
}

func (g *Game) buildHintCardIdx() []int {
	if g.uiPhase != baseui.PhasePlaying || !g.uiWaitingForHuman || g.CurrentTrick == nil {
		return nil
	}
	human := g.Players[PositionSouth]
	if human == nil || len(human.Hand) == 0 {
		return nil
	}
	clone := &Game{TrumpSuit: g.TrumpSuit, Level: g.Level, Dealer: g.Dealer}
	for i, p := range g.Players {
		if p == nil {
			continue
		}
		handCopy := append([]Card(nil), p.Hand...)
		clone.Players[i] = &Player{Position: p.Position, Name: p.Name, IsHuman: p.IsHuman, Hand: handCopy}
	}
	suggested := aiPlay(clone.Players[PositionSouth], g.CurrentTrick, clone)
	if len(suggested) == 0 {
		return nil
	}
	var leadCards []Card
	if g.CurrentTrick.PlayerCount() > 0 {
		leadCards = g.CurrentTrick.LeadCards()
	}
	otherHands := clone.otherHands(PositionSouth)
	if len(leadCards) == 0 && len(suggested) > 1 {
		if resolved, ok := resolveLeadingThrow(suggested, otherHands, g.TrumpSuit, g.DealerLevel()); ok {
			suggested = resolved
		}
	}
	if !ValidatePlay(suggested, leadCards, clone.Players[PositionSouth].Hand, otherHands, g.TrumpSuit, g.DealerLevel()) {
		suggested = aiSafePlay(clone.Players[PositionSouth], g.CurrentTrick, g.TrumpSuit, g.DealerLevel())
		if len(leadCards) == 0 && len(suggested) > 1 {
			if resolved, ok := resolveLeadingThrow(suggested, otherHands, g.TrumpSuit, g.DealerLevel()); ok {
				suggested = resolved
			}
		}
		if !ValidatePlay(suggested, leadCards, clone.Players[PositionSouth].Hand, otherHands, g.TrumpSuit, g.DealerLevel()) {
			suggested = findFirstValidPlay(clone.Players[PositionSouth].Hand, leadCards, otherHands, g.TrumpSuit, g.DealerLevel())
			if len(suggested) == 0 {
				return nil
			}
		}
	}
	indices := make([]int, 0, len(suggested))
	used := map[int]bool{}
	for _, want := range suggested {
		matched := false
		for idx, card := range g.drawOrder {
			if used[idx] {
				continue
			}
			if card == want {
				indices = append(indices, idx)
				used[idx] = true
				matched = true
				break
			}
		}
		if !matched {
			return nil
		}
	}
	sort.Ints(indices)
	return indices
}

func (g *Game) UISnapshot() baseui.TableView {
	handNumber := g.handsPlayed + 1
	if g.uiPhase == baseui.PhaseHandResult || g.Phase == PhaseGameOver {
		handNumber = g.handsPlayed
	}
	if handNumber < 1 {
		handNumber = 1
	}
	view := baseui.TableView{
		Phase:           g.uiPhase,
		TrumpSuit:       g.TrumpSuit.String(),
		Dealer:          formatPosition(g.Dealer),
		DealerLevel:     LevelDisplayName(g.DealerLevel()),
		OpponentLevel:   LevelDisplayName(g.Level[g.OpponentTeam()]),
		MyTeamLevel:     LevelDisplayName(g.Level[Team0]),
		EnemyTeamLevel:  LevelDisplayName(g.Level[Team1]),
		HandNumber:      handNumber,
		LastResult:      g.lastResultSummary,
		TeamScore:       g.TeamScore,
		TrickCount:      g.TrickCount,
		Message:         g.uiMessage,
		Buttons:         append([]baseui.ButtonSpec(nil), g.uiButtons...),
		BidChoices:      append([]baseui.BidChoice(nil), g.uiBidChoices...),
		WaitingForHuman: g.uiWaitingForHuman,
		SelectedIdx:     map[int]bool{},
		DiscardCount:    g.uiDiscardCount,
		TrickWinner:     formatPosition(g.uiTrickWinner),
		TrickPoints:     g.uiTrickPoints,
		DealCounts:      g.uiDealCounts,
		CurrentTrick:    map[string][]baseui.CardView{},
	}
	for k, v := range g.uiSelectedIdx {
		view.SelectedIdx[k] = v
	}
	for i, p := range g.Players {
		if p == nil {
			continue
		}
		pv := baseui.PlayerView{
			Position:   formatPosition(p.Position),
			Name:       p.Name,
			IsHuman:    p.IsHuman,
			HandCount:  len(p.Hand),
			IsDealer:   p.Position == g.Dealer,
			IsThinking: g.uiThinking && p.Position == g.uiThinkingPos,
			IsBidder:   g.CurrentBid != nil && p.Position == g.bidder,
		}
		if p.IsHuman {
			drawOrder := g.BuildDrawOrder(p.Position)
			tractorMarks := g.tractorMarks(drawOrder)
			if p.Position == PositionSouth {
				g.drawOrder = append(g.drawOrder[:0], drawOrder...)
			}
			for idx, c := range drawOrder {
				if p.Position == PositionSouth && g.uiDealCardActive && c == g.uiDealCard && !view.DealAnimation.Active {
					view.DealAnimation = baseui.DealAnimationView{
						Active:    true,
						Card:      g.cardView(c, false),
						Progress:  g.uiDealProgress,
						HandIndex: idx,
					}
				}
				pv.HandCards = append(pv.HandCards, g.cardView(c, tractorMarks[c]))
			}
		}
		if g.CurrentTrick != nil {
			if cards, ok := g.CurrentTrick.Plays[p.Position]; ok {
				for _, c := range cards {
					card := g.cardView(c, false)
					pv.PlayedCards = append(pv.PlayedCards, card)
					view.CurrentTrick[formatPosition(p.Position)] = append(view.CurrentTrick[formatPosition(p.Position)], card)
				}
			}
		}
		for _, c := range g.uiBidReveals[p.Position] {
			pv.BidCards = append(pv.BidCards, g.cardView(c, false))
		}
		view.Players[i] = pv
	}
	for _, c := range g.BottomCards {
		view.BottomCards = append(view.BottomCards, g.cardView(c, false))
	}

	// --- Plan C: enhanced status panel fields ---
	{
		pos := g.CurrentBid
		if pos != nil {
			switch g.bidder {
			case PositionEast:
				view.BidderDirection = "右"
			case PositionSouth:
				view.BidderDirection = "下"
			case PositionWest:
				view.BidderDirection = "左"
			case PositionNorth:
				view.BidderDirection = "上"
			}
		} else {
			view.BidderDirection = "---"
		}
	}
	if g.TrumpSuit == SuitJoker {
		view.BidderSuitSymbol = "无主"
	} else {
		view.BidderSuitSymbol = g.TrumpSuit.Symbol()
	}
	view.IsMyTeamBidder = PlayerTeam(g.bidder) == Team0
	view.IsMyTeamDealer = PlayerTeam(g.Dealer) == Team0
	view.NonDealerScore = g.TeamScore[g.OpponentTeam()]

	view.HintCardIdx = g.buildHintCardIdx()
	view.CanHint = len(view.HintCardIdx) > 0
	return view
}

func (g *Game) cardView(c Card, isTractor bool) baseui.CardView {
	return baseui.CardView{
		Label:         c.String(),
		Suit:          c.Suit.Symbol(),
		Rank:          c.Rank.String(),
		SuitNum:       int(c.Suit),
		RankNum:       int(c.Rank),
		FaceUp:        true,
		Trump:         IsTrump(c, g.TrumpSuit, g.DealerLevel()),
		EffectiveSuit: EffectiveSuit(c, g.TrumpSuit, g.DealerLevel()).String(),
		IsTractor:     isTractor,
	}
}

func formatTeam(team Team) string {
	if team == Team0 {
		return "上下"
	}
	return "左右"
}

// cardsToString formats cards for display
func cardsToString(cards []Card) string {
	suitGroups := make(map[Suit][]Card)
	for _, c := range cards {
		suitGroups[c.Suit] = append(suitGroups[c.Suit], c)
	}

	// Sort each group
	for suit := range suitGroups {
		sort.Slice(suitGroups[suit], func(i, j int) bool {
			return suitGroups[suit][i].Rank > suitGroups[suit][j].Rank
		})
	}

	result := ""
	suitOrder := NonTrumpDisplayOrder(SuitJoker)
	suitOrder = append(suitOrder, SuitJoker)
	for _, suit := range suitOrder {
		if cards, ok := suitGroups[suit]; ok && len(cards) > 0 {
			result += suit.Symbol() + ": "
			for _, c := range cards {
				result += c.Rank.String() + " "
			}
			result += "\n"
		}
	}
	return result
}

// explainInvalidPlay returns a human-readable explanation of why the play is invalid
func (g *Game) explainInvalidPlay(cards []Card, leadCards []Card, hand []Card, allHands [][]Card, trumpSuit Suit, level Rank) string {
	cardStr := cardsToString(cards)
	if len(cards) == 0 {
		return "请选择要出的牌"
	}

	if len(leadCards) == 0 {
		// Leading
		firstSuit := EffectiveSuit(cards[0], trumpSuit, level)
		for _, c := range cards[1:] {
			if EffectiveSuit(c, trumpSuit, level) != firstSuit {
				return fmt.Sprintf("出的牌花色不一致\n%s\n甩牌必须是同一花色", cardStr)
			}
		}
		groups := AnalyzePlay(cards, trumpSuit, level)
		totalCards := 0
		for _, g2 := range groups {
			totalCards += len(g2.Cards)
		}
		if totalCards != len(cards) {
			return fmt.Sprintf("出的牌不是有效组合\n%s\n需要完整的对子或拖拉机", cardStr)
		}
		if len(groups) > 1 {
			var notMax []string
			for _, g2 := range groups {
				if !isMaxGroup(g2, allHands, trumpSuit, level) {
					label := "单牌"
					if g2.IsPair {
						label = "对子"
					} else if g2.IsTractor {
						label = "拖拉机"
					}
					notMax = append(notMax, fmt.Sprintf("%s(%s)", label, cardsToString(g2.Cards)))
				}
			}
			if len(notMax) > 0 {
				return fmt.Sprintf("不能甩牌 - 不是最大的:\n%s\n以下组合可以被压过:\n%s", cardStr, strings.Join(notMax, ", "))
			}
		}
		return fmt.Sprintf("出牌无效\n%s", cardStr)
	}

	// Following
	if len(cards) != len(leadCards) {
		return fmt.Sprintf("出牌数量不对(需出%d张,选了%d张)", len(leadCards), len(cards))
	}
	leadSuit := EffectiveSuit(leadCards[0], trumpSuit, level)
	leadSuitInHand := 0
	for _, c := range hand {
		if EffectiveSuit(c, trumpSuit, level) == leadSuit {
			leadSuitInHand++
		}
	}
	leadSuitPlayed := 0
	for _, c := range cards {
		if EffectiveSuit(c, trumpSuit, level) == leadSuit {
			leadSuitPlayed++
		}
	}
	if leadSuitInHand > 0 && leadSuitPlayed < min(leadSuitInHand, len(leadCards)) {
		return fmt.Sprintf("必须跟出%s花色的牌(手中有%d张)", leadSuit.Symbol(), leadSuitInHand)
	}

	return fmt.Sprintf("出牌无效\n%s", cardStr)
}
