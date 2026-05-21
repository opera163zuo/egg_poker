package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	baseui "github.com/opera163zuo/egg_poker/ui"
)

type GamePhase int

const (
	PhaseDealing GamePhase = iota
	PhaseBidding
	PhaseDiscarding
	PhasePlaying
	PhaseScoring
	PhaseGameOver
)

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
	TeamScore    [2]int

	rng *rand.Rand
	ui  baseui.GameUI

	drawOrder []Card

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
	uiCanPass         bool

	handsPlayed int
	bidder      PlayerPosition
	finishOrder []PlayerPosition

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
		Level:         [2]Rank{Rank2, Rank2},
		TrumpSuit:     SuitHeart,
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
	if g.ui == nil {
		return baseui.UIAction{Type: baseui.ActionConfirm}, false
	}
	action := g.ui.WaitAction()
	return action, action.Type == baseui.ActionRestart
}

func (g *Game) waitActionOrTimeout(d time.Duration) (baseui.UIAction, bool, bool) {
	if g.ui == nil {
		return baseui.UIAction{Type: baseui.ActionConfirm}, false, false
	}
	action, timedOut := g.ui.WaitActionOrTimeout(d)
	return action, timedOut, action.Type == baseui.ActionRestart
}

func (g *Game) Deal() {
	g.Deck = NewDeck()
	ShuffleDeck(g.Deck, g.rng)
	g.BottomCards = nil
	g.CurrentBid = nil
	g.TrumpSuit = SuitHeart
	g.finishOrder = nil
	g.TeamScore = [2]int{}
	g.CurrentTrick = nil
	g.TrickCount = 0

	for _, player := range g.Players {
		player.Hand = player.Hand[:0]
	}
	idx := 0
	for round := 0; round < 27; round++ {
		for player := 0; player < 4; player++ {
			g.Players[player].AddCard(g.Deck[idx])
			idx++
		}
	}
	for _, player := range g.Players {
		player.SortHand(SuitHeart, g.DealerLevel())
	}
}

func (g *Game) DealAnimated() bool {
	g.Deck = NewDeck()
	ShuffleDeck(g.Deck, g.rng)
	g.BottomCards = nil
	g.CurrentBid = nil
	g.TrumpSuit = SuitHeart
	g.finishOrder = nil
	g.TeamScore = [2]int{}
	g.CurrentTrick = nil
	g.TrickCount = 0
	g.uiDealCounts = [4]int{}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
	g.uiBidReveals = [4][]Card{}
	g.setPhase(baseui.PhaseDealing)

	for _, player := range g.Players {
		player.Hand = player.Hand[:0]
	}

	idx := 0
	for round := 0; round < 27; round++ {
		for player := 0; player < 4; player++ {
			card := g.Deck[idx]
			idx++
			g.Players[player].AddCard(card)
			g.uiDealCounts[player]++
			if PlayerPosition(player) == PositionSouth && g.Players[player].IsHuman {
				g.animateHumanDealCard(card)
			}
		}
	}

	for _, player := range g.Players {
		player.SortHand(SuitHeart, g.DealerLevel())
	}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
	g.render()
	if g.ui != nil {
		g.ui.SleepForRedraw(150 * time.Millisecond)
	}
	return false
}

func (g *Game) animateHumanDealCard(card Card) {
	if g.ui == nil {
		return
	}
	g.uiDealCard = card
	g.uiDealCardActive = true
	for _, progress := range []float64{0, 0.35, 0.7, 1} {
		g.uiDealProgress = progress
		g.render()
		g.ui.SleepForRedraw(16 * time.Millisecond)
	}
	g.uiDealCardActive = false
	g.uiDealProgress = 0
}

// Upgrade-era methods are now no-ops kept for compatibility with UI tests and
// old call sites. Guandan has no bidding, trump selection, or bottom cards.
func (g *Game) RunBiddingPhase() bool { return false }
func (g *Game) DiscardBottom() bool   { return false }
func (g *Game) tryDealTimeBid(PlayerPosition, Card) bool {
	return false
}
func (g *Game) finalizeBiddingAfterDeal() {}
func (g *Game) forceBottomTrump()         {}

func (g *Game) PlayHand() bool {
	g.TrickCount = 0
	g.TeamScore = [2]int{}
	g.finishOrder = nil
	g.TrickWinner = g.Dealer

	level := g.DealerLevel()
	leadPlayer := g.nextActiveFrom(g.Dealer.Partner())
	if len(g.Players[g.Dealer].Hand) > 0 {
		leadPlayer = g.Dealer
	}
	currentPlayer := leadPlayer
	g.CurrentTrick = NewTrick(leadPlayer, SuitHeart, level)
	passes := 0

	for len(g.finishOrder) < 3 && g.playersWithCards() > 1 {
		player := g.Players[currentPlayer]
		if player == nil || len(player.Hand) == 0 {
			currentPlayer = g.nextActiveFrom(currentPlayer)
			continue
		}

		canPass := len(g.CurrentTrick.BestPlay) > 0 && currentPlayer != g.CurrentTrick.BestPlayer
		g.uiCanPass = canPass
		g.setPhase(baseui.PhasePlaying)

		handBefore := append([]Card(nil), player.Hand...)
		leadCards := append([]Card(nil), g.CurrentTrick.BestPlay...)
		var cards []Card
		var restarted bool
		if player.IsHuman {
			g.uiWaitingForHuman = true
			g.render()
			cards, restarted = g.humanPlayCards(player, g.CurrentTrick, canPass)
			g.uiWaitingForHuman = false
			if restarted {
				g.render()
				return true
			}
		} else {
			g.uiThinkingPos = currentPlayer
			g.uiThinking = true
			g.render()
			if g.ui != nil {
				g.ui.SleepForRedraw(120 * time.Millisecond)
			}
			g.uiThinking = false
			cards = aiPlay(player, g.CurrentTrick, g)
		}

		if len(cards) == 0 {
			if !canPass {
				cards = aiLead(player, SuitHeart, level, g)
			}
			if len(cards) == 0 {
				g.CurrentTrick.AddPass(currentPlayer)
				passes++
			} else {
				passes = g.applyPlayedCards(currentPlayer, player, cards, handBefore, leadCards)
			}
		} else {
			passes = g.applyPlayedCards(currentPlayer, player, cards, handBefore, leadCards)
		}

		g.render()
		if g.ui != nil {
			g.ui.SleepForRedraw(220 * time.Millisecond)
		}

		if g.playersWithCards() <= 1 {
			break
		}
		if len(g.CurrentTrick.BestPlay) > 0 && passes >= g.requiredPassesAfterBest() {
			g.collectCurrentRound()
			leadPlayer = g.nextActiveFrom(g.TrickWinner)
			currentPlayer = leadPlayer
			g.CurrentTrick = NewTrick(leadPlayer, SuitHeart, level)
			passes = 0
			continue
		}
		currentPlayer = g.nextActiveFrom(currentPlayer)
	}

	if g.CurrentTrick != nil && len(g.CurrentTrick.BestPlay) > 0 {
		g.collectCurrentRound()
	}
	for pos, player := range g.Players {
		if player != nil && len(player.Hand) > 0 && !containsPosition(g.finishOrder, PlayerPosition(pos)) {
			g.finishOrder = append(g.finishOrder, PlayerPosition(pos))
		}
	}
	g.handsPlayed++
	return g.HandleUpgrade()
}

func (g *Game) applyPlayedCards(pos PlayerPosition, player *Player, cards []Card, handBefore []Card, leadCards []Card) int {
	if g.playAudit != nil {
		g.playAudit(playAuditEvent{
			HandNumber:  g.handsPlayed + 1,
			TrickNumber: g.TrickCount + 1,
			Player:      pos,
			LeadPlayer:  g.CurrentTrick.LeadPlayer,
			TrumpSuit:   SuitHeart,
			Level:       g.DealerLevel(),
			HandBefore:  handBefore,
			LeadCards:   leadCards,
			Played:      append([]Card(nil), cards...),
		})
	}
	g.CurrentTrick.AddPlay(pos, cards)
	player.RemoveCards(cards)
	if player.IsHuman {
		g.clearSelection()
	}
	if len(player.Hand) == 0 && !containsPosition(g.finishOrder, pos) {
		g.finishOrder = append(g.finishOrder, pos)
	}
	return 0
}

func (g *Game) closeCurrentRound() {
	if g.CurrentTrick == nil || len(g.CurrentTrick.BestPlay) == 0 {
		return
	}
	g.TrickWinner = g.CurrentTrick.BestPlayer
	g.uiTrickWinner = g.TrickWinner
	g.TrickCount++
	if g.trickAudit != nil {
		plays := make(map[PlayerPosition][]Card, len(g.CurrentTrick.Plays))
		for pos, cards := range g.CurrentTrick.Plays {
			plays[pos] = append([]Card(nil), cards...)
		}
		g.trickAudit(trickAuditEvent{
			HandNumber:  g.handsPlayed + 1,
			TrickNumber: g.TrickCount,
			LeadPlayer:  g.CurrentTrick.LeadPlayer,
			TrumpSuit:   SuitHeart,
			Level:       g.DealerLevel(),
			Plays:       plays,
			Winner:      g.TrickWinner,
			Points:      0,
		})
	}
}

func (g *Game) collectCurrentRound() {
	if g.CurrentTrick == nil || len(g.CurrentTrick.BestPlay) == 0 {
		return
	}
	g.closeCurrentRound()
	g.CurrentTrick = nil
	g.uiCanPass = false
	g.render()
}

func (g *Game) requiredPassesAfterBest() int {
	active := g.playersWithCards()
	if active <= 1 {
		return 0
	}
	if len(g.Players[g.CurrentTrick.BestPlayer].Hand) > 0 {
		return active - 1
	}
	return active
}

func (g *Game) playersWithCards() int {
	count := 0
	for _, player := range g.Players {
		if player != nil && len(player.Hand) > 0 {
			count++
		}
	}
	return count
}

func (g *Game) nextActiveFrom(pos PlayerPosition) PlayerPosition {
	next := pos
	for i := 0; i < 4; i++ {
		next = next.Next()
		if g.Players[next] != nil && len(g.Players[next].Hand) > 0 {
			return next
		}
	}
	return pos
}

func containsPosition(list []PlayerPosition, pos PlayerPosition) bool {
	for _, item := range list {
		if item == pos {
			return true
		}
	}
	return false
}

func (g *Game) humanPlayCards(player *Player, trick *Trick, canPass bool) ([]Card, bool) {
	level := g.DealerLevel()
	for {
		action, restarted := g.waitAction()
		if restarted {
			return nil, true
		}
		if action.Type == baseui.ActionPass && canPass {
			g.clearSelection()
			return nil, false
		}
		if action.Type != baseui.ActionPlay || len(action.CardIdx) == 0 {
			continue
		}
		cards := g.cardsFromIndices(action.CardIdx)
		if len(cards) == 0 {
			continue
		}
		currentBest := []Card(nil)
		if trick != nil {
			currentBest = trick.BestPlay
		}
		if ValidatePlay(cards, currentBest, player.Hand, nil, SuitHeart, level) {
			g.clearSelection()
			return cards, false
		}
		g.clearSelection()
		g.showMessage(g.explainInvalidPlay(cards, currentBest, level, canPass),
			[]baseui.ButtonSpec{{ID: string(baseui.ActionConfirm), Label: "确认", Enabled: true}})
		if _, restarted := g.waitAction(); restarted {
			return nil, true
		}
		g.showMessage("", nil)
	}
}

func (g *Game) cardsFromIndices(indices []int) []Card {
	cards := make([]Card, 0, len(indices))
	seen := make(map[int]bool)
	for _, idx := range indices {
		if idx < 0 || idx >= len(g.drawOrder) || seen[idx] {
			continue
		}
		seen[idx] = true
		cards = append(cards, g.drawOrder[idx])
	}
	return cards
}

func (g *Game) explainInvalidPlay(cards []Card, currentBest []Card, level Rank, canPass bool) string {
	if _, ok := AnalyzeGuandanPlay(cards, level); !ok {
		if canPass {
			return fmt.Sprintf("牌型不合法：%s\n可以选择过牌", cardsToString(cards))
		}
		return fmt.Sprintf("牌型不合法：%s", cardsToString(cards))
	}
	if len(currentBest) > 0 {
		return fmt.Sprintf("%s 压不过当前 %s：%s",
			playKindName(cards, level), playKindName(currentBest, level), cardsToString(currentBest))
	}
	return "出牌无效"
}

func (g *Game) allPlayersHaveCards() bool {
	return g.playersWithCards() == 4
}

func (g *Game) HandleBottomScore([]Card) BottomScoreResult {
	return BottomScoreResult{}
}

func (g *Game) shouldRevealBottom(BottomScoreResult) bool {
	return false
}

func (g *Game) ShowBottomScore(BottomScoreResult) bool {
	return false
}

func (g *Game) HandleUpgrade() bool {
	if len(g.finishOrder) < 4 {
		return false
	}
	first := g.finishOrder[0]
	firstTeam := PlayerTeam(first)
	partner := first.Partner()
	partnerRank := 4
	for i, pos := range g.finishOrder {
		if pos == partner {
			partnerRank = i + 1
			break
		}
	}
	upgradeCount := 1
	resultName := "单下"
	switch partnerRank {
	case 2:
		upgradeCount = 3
		resultName = "双上"
	case 3:
		upgradeCount = 2
		resultName = "单上"
	default:
		upgradeCount = 1
	}

	startLevels := g.Level
	for i := 0; i < upgradeCount; i++ {
		g.Level[firstTeam] = NextLevel(g.Level[firstTeam])
	}
	if g.flowTestMode {
		for team := range g.Level {
			g.Level[team] = NextLevel(startLevels[team])
		}
	}

	g.Dealer = first
	g.lastResultSummary = fmt.Sprintf("第%d局 %s %s方升%d级",
		g.handsPlayed, resultName, formatTeam(firstTeam), upgradeCount)

	orderText := g.finishOrderText()
	msg := fmt.Sprintf("本局结束！\n名次：%s\n%s：%s方升%d级\n我方 %s / 敌方 %s\n下一局先手：%s",
		orderText,
		resultName,
		formatTeam(firstTeam),
		upgradeCount,
		LevelDisplayName(g.Level[Team0]),
		LevelDisplayName(g.Level[Team1]),
		formatPosition(g.Dealer))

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
	if g.Phase != PhaseGameOver {
		g.Phase = PhaseDealing
		g.setPhase(baseui.PhaseDealing)
	}
	g.showMessage("", nil)
	return false
}

func (g *Game) finishOrderText() string {
	labels := make([]string, 0, len(g.finishOrder))
	for i, pos := range g.finishOrder {
		labels = append(labels, fmt.Sprintf("%d.%s", i+1, formatPosition(pos)))
	}
	return strings.Join(labels, "  ")
}

func (g *Game) Run() {
	for {
		g.resetForNewMatch()
		g.setPhase(baseui.PhaseWelcome)
		g.showMessage("掼蛋纸牌游戏\n两副牌 · 红心级牌逢人配 · 4人对战",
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
			if g.PlayHand() {
				restarted = true
				break
			}
		}
		if restarted {
			continue
		}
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

func (g *Game) setBidOptions([]Bid) {}

func (g *Game) matchBidAction([]Bid, baseui.UIAction) *Bid {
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
	player.SortHand(SuitHeart, g.DealerLevel())
	drawOrder := make([]Card, len(player.Hand))
	copy(drawOrder, player.Hand)
	return drawOrder
}

func (g *Game) tractorMarks([]Card) map[Card]bool {
	return map[Card]bool{}
}

func (g *Game) buildHintCardIdx() []int {
	if g.uiPhase != baseui.PhasePlaying || !g.uiWaitingForHuman || g.CurrentTrick == nil {
		return nil
	}
	human := g.Players[PositionSouth]
	if human == nil || len(human.Hand) == 0 {
		return nil
	}
	suggested := aiPlay(human, g.CurrentTrick, g)
	if len(suggested) == 0 {
		return nil
	}
	if len(g.CurrentTrick.BestPlay) > 0 && !GuandanCanBeat(suggested, g.CurrentTrick.BestPlay, g.DealerLevel()) {
		return nil
	}
	indices := make([]int, 0, len(suggested))
	used := make(map[int]bool)
	for _, want := range suggested {
		for idx, card := range g.drawOrder {
			if !used[idx] && card == want {
				indices = append(indices, idx)
				used[idx] = true
				break
			}
		}
	}
	if len(indices) != len(suggested) {
		return nil
	}
	sort.Ints(indices)
	return indices
}

func (g *Game) UISnapshot() baseui.TableView {
	handNumber := g.handsPlayed + 1
	if g.uiPhase == baseui.PhaseHandResult || g.Phase == PhaseGameOver {
		handNumber = max(1, g.handsPlayed)
	}
	view := baseui.TableView{
		Phase:              g.uiPhase,
		TrumpSuit:          SuitHeart.String(),
		Dealer:             formatPosition(g.Dealer),
		DealerLevel:        LevelDisplayName(g.DealerLevel()),
		OpponentLevel:      LevelDisplayName(g.Level[g.OpponentTeam()]),
		MyTeamLevel:        LevelDisplayName(g.Level[Team0]),
		EnemyTeamLevel:     LevelDisplayName(g.Level[Team1]),
		HandNumber:         handNumber,
		LastResult:         g.lastResultSummary,
		TeamScore:          g.TeamScore,
		TrickCount:         g.TrickCount,
		Message:            g.uiMessage,
		Buttons:            append([]baseui.ButtonSpec(nil), g.uiButtons...),
		BidChoices:         nil,
		WaitingForHuman:    g.uiWaitingForHuman,
		SelectedIdx:        map[int]bool{},
		DiscardCount:       0,
		TrickWinner:        formatPosition(g.uiTrickWinner),
		TrickPoints:        g.uiTrickPoints,
		DealCounts:         g.uiDealCounts,
		CurrentTrick:       map[string][]baseui.CardView{},
		BidderDirection:    shortDirection(g.Dealer),
		BidderSuitSymbol:   "♥" + LevelDisplayName(g.DealerLevel()),
		IsMyTeamBidder:     PlayerTeam(g.Dealer) == Team0,
		IsMyTeamDealer:     PlayerTeam(g.Dealer) == Team0,
		NonDealerScore:     len(g.finishOrder),
		CanPass:            g.uiCanPass,
		CurrentPlaySummary: g.currentPlaySummary(),
	}
	for k, v := range g.uiSelectedIdx {
		view.SelectedIdx[k] = v
	}
	for i, player := range g.Players {
		if player == nil {
			continue
		}
		pv := baseui.PlayerView{
			Position:   formatPosition(player.Position),
			Name:       player.Name,
			IsHuman:    player.IsHuman,
			HandCount:  len(player.Hand),
			IsDealer:   player.Position == g.Dealer,
			IsThinking: g.uiThinking && player.Position == g.uiThinkingPos,
			IsBidder:   containsPosition(g.finishOrder, player.Position),
		}
		if player.IsHuman {
			drawOrder := g.BuildDrawOrder(player.Position)
			if player.Position == PositionSouth {
				g.drawOrder = append(g.drawOrder[:0], drawOrder...)
			}
			for idx, card := range drawOrder {
				if player.Position == PositionSouth && g.uiDealCardActive && card == g.uiDealCard && !view.DealAnimation.Active {
					view.DealAnimation = baseui.DealAnimationView{
						Active:    true,
						Card:      g.cardView(card, false),
						Progress:  g.uiDealProgress,
						HandIndex: idx,
					}
				}
				pv.HandCards = append(pv.HandCards, g.cardView(card, false))
			}
		}
		if g.CurrentTrick != nil {
			if cards, ok := g.CurrentTrick.Plays[player.Position]; ok {
				for _, card := range cards {
					cv := g.cardView(card, false)
					pv.PlayedCards = append(pv.PlayedCards, cv)
					view.CurrentTrick[formatPosition(player.Position)] = append(view.CurrentTrick[formatPosition(player.Position)], cv)
				}
			}
		}
		view.Players[i] = pv
	}
	view.HintCardIdx = g.buildHintCardIdx()
	view.CanHint = len(view.HintCardIdx) > 0
	return view
}

func (g *Game) currentPlaySummary() string {
	if g.CurrentTrick == nil || len(g.CurrentTrick.BestPlay) == 0 {
		return "新一轮"
	}
	play, _ := AnalyzeGuandanPlay(g.CurrentTrick.BestPlay, g.DealerLevel())
	return fmt.Sprintf("%s %s", formatPosition(g.CurrentTrick.BestPlayer), play.Kind.String())
}

func shortDirection(pos PlayerPosition) string {
	switch pos {
	case PositionEast:
		return "右"
	case PositionSouth:
		return "下"
	case PositionWest:
		return "左"
	case PositionNorth:
		return "上"
	default:
		return "---"
	}
}

func (g *Game) cardView(c Card, _ bool) baseui.CardView {
	return baseui.CardView{
		Label:         c.String(),
		Suit:          c.Suit.Symbol(),
		Rank:          c.Rank.String(),
		SuitNum:       int(c.Suit),
		RankNum:       int(c.Rank),
		FaceUp:        true,
		Trump:         IsWildCard(c, g.DealerLevel()),
		EffectiveSuit: EffectiveSuit(c, SuitHeart, g.DealerLevel()).String(),
		IsTractor:     false,
	}
}

func formatTeam(team Team) string {
	if team == Team0 {
		return "上下"
	}
	return "左右"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
