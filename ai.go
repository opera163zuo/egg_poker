package main

import (
	"math/rand"
	"sort"
)

// AI functions for bidding and playing

// aiDiscard selects 8 cards to discard from the dealer's hand (including picked-up bottom cards)
func aiDiscard(player *Player, trumpSuit Suit, level Rank) []Card {
	hand := make([]Card, len(player.Hand))
	copy(hand, player.Hand)

	// Strategy: discard non-trump low cards, then non-point trump cards
	// Sort by "value" - we want to keep high trump, point cards, and tractors

	var discards []Card
	remaining := make([]Card, len(hand))
	copy(remaining, hand)

	// Phase 1: Discard non-trump, non-point, lowest cards
	nonTrumpNonPoint := filterCards(remaining, func(c Card) bool {
		return !IsTrump(c, trumpSuit, level) && c.Points() == 0
	})

	// Sort by rank ascending (lowest first)
	sortCardsByRank(nonTrumpNonPoint)

	for _, c := range nonTrumpNonPoint {
		if len(discards) >= 8 {
			break
		}
		discards = append(discards, c)
		remaining = removeCard(remaining, c)
	}

	// Phase 2: If still need more, discard non-trump point cards (5, 10, K) starting from lowest
	if len(discards) < 8 {
		nonTrumpPoint := filterCards(remaining, func(c Card) bool {
			return !IsTrump(c, trumpSuit, level) && c.Points() > 0
		})
		sortCardsByRank(nonTrumpPoint)

		for _, c := range nonTrumpPoint {
			if len(discards) >= 8 {
				break
			}
			discards = append(discards, c)
			remaining = removeCard(remaining, c)
		}
	}

	// Phase 3: If still need more, discard low trump cards
	if len(discards) < 8 {
		trumpCards := filterCards(remaining, func(c Card) bool {
			return IsTrump(c, trumpSuit, level)
		})

		// Sort by trump order ascending (weakest first)
		sortCardsByTrumpOrder(trumpCards, trumpSuit, level)

		for _, c := range trumpCards {
			if len(discards) >= 8 {
				break
			}
			discards = append(discards, c)
			remaining = removeCard(remaining, c)
		}
	}

	player.Hand = remaining
	return discards
}

// aiPlay selects cards for an AI player to play
func aiPlay(player *Player, trick *Trick, game *Game) []Card {
	level := game.DealerLevel()
	trumpSuit := game.TrumpSuit

	var cards []Card
	if trick.PlayerCount() == 0 {
		cards = aiLead(player, trumpSuit, level, game)
	} else {
		cards = aiFollow(player, trick, trumpSuit, level, game)
	}

	// Validate the play; if invalid, fall back to a safe play
	var leadCards []Card
	if trick.PlayerCount() > 0 {
		leadCards = trick.LeadCards()
	}

	otherHands := make([][]Card, 0, 3)
	for i := range game.Players {
		if i != int(player.Position) {
			otherHands = append(otherHands, game.Players[i].Hand)
		}
	}

	if !ValidatePlay(cards, leadCards, player.Hand, otherHands, trumpSuit, level) {
		cards = findFirstValidPlay(player.Hand, leadCards, otherHands, trumpSuit, level)
		if len(cards) == 0 {
			cards = aiSafePlay(player, trick, trumpSuit, level)
		}
	}

	return cards
}

// aiSafePlay generates a guaranteed valid play as a fallback
func aiSafePlay(player *Player, trick *Trick, trumpSuit Suit, level Rank) []Card {
	hand := player.Hand

	if len(hand) == 0 {
		return nil
	}

	if trick.PlayerCount() == 0 {
		// Leading: just play the first single card
		return []Card{hand[0]}
	}

	leadCards := trick.LeadCards()
	leadSuit := trick.LeadSuit()
	needCount := len(leadCards)

	// If we have fewer cards than needed, play all we have
	if len(hand) <= needCount {
		return hand
	}

	// Check if we have cards of the lead suit
	leadSuitCards := player.GetCardsOfSuit(leadSuit, trumpSuit, level)

	if len(leadSuitCards) > 0 {
		// Must follow suit - play the same number of cards as the lead
		if len(leadSuitCards) >= needCount {
			return leadSuitCards[:needCount]
		}
		// Not enough lead-suit cards, play what we have + fill from other cards
		result := make([]Card, 0, needCount)
		result = append(result, leadSuitCards...)
		for _, c := range hand {
			if EffectiveSuit(c, trumpSuit, level) != leadSuit && len(result) < needCount {
				result = append(result, c)
			}
		}
		return result
	}

	// No lead suit cards: if we are compelled to cover with trump, do so even
	// in the fallback path so aiSafePlay remains genuinely valid.
	if hasRequiredTrumpCover(hand, leadCards, trumpSuit, level) {
		trumpCards := filterCards(hand, func(c Card) bool {
			return IsTrump(c, trumpSuit, level)
		})
		if cover := aiRequiredTrumpCover(trumpCards, leadCards, trumpSuit, level); len(cover) > 0 {
			return cover
		}
	}

	// Otherwise any same-count discard is legal.
	return hand[:needCount]
}

// aiLead selects cards when AI is leading
func aiLead(player *Player, trumpSuit Suit, level Rank, game *Game) []Card {
	hand := player.Hand

	// Build other players' hands for 甩牌
	otherHands := make([][]Card, 0, 3)
	for i := range game.Players {
		if i != int(player.Position) {
			otherHands = append(otherHands, game.Players[i].Hand)
		}
	}

	// Try 甩牌: throw multiple unbeatable cards of the same suit
	throwCards := aiTryThrow(hand, otherHands, trumpSuit, level)
	if throwCards != nil {
		return throwCards
	}

	if lead := aiBestStructuredLead(hand, trumpSuit, level); len(lead) > 0 {
		return lead
	}

	// Lead safe high off-suit singles before spending trump.
	for _, c := range aiSortedCards(hand, trumpSuit, level, false) {
		if !IsTrump(c, trumpSuit, level) && c.Rank == RankA {
			return []Card{c}
		}
	}
	for _, c := range aiSortedCards(hand, trumpSuit, level, false) {
		if !IsTrump(c, trumpSuit, level) && c.Rank == RankK {
			return []Card{c}
		}
	}

	// Lead trump only when we are long enough to draw opponents' trump.
	trumpCards := filterCards(hand, func(c Card) bool {
		return IsTrump(c, trumpSuit, level)
	})
	if len(trumpCards) > 6 {
		aiSortByPlayCost(trumpCards, trumpSuit, level, true)
		return []Card{trumpCards[0]}
	}

	// Probe with the cheapest non-point non-trump card.
	nonTrump := filterCards(hand, func(c Card) bool {
		return !IsTrump(c, trumpSuit, level)
	})
	if len(nonTrump) > 0 {
		aiSortByPlayCost(nonTrump, trumpSuit, level, true)
		return []Card{nonTrump[0]}
	}

	if len(trumpCards) > 0 {
		aiSortByPlayCost(trumpCards, trumpSuit, level, true)
		return []Card{trumpCards[0]}
	}

	if len(hand) > 0 {
		return []Card{hand[0]}
	}
	return nil
}

// aiFollow selects cards when AI is following
func aiFollow(player *Player, trick *Trick, trumpSuit Suit, level Rank, game *Game) []Card {
	leadCards := trick.LeadCards()
	leadSuit := trick.LeadSuit()

	// Check if we have cards of the lead suit
	hasLeadSuit := player.HasSuit(leadSuit, trumpSuit, level)
	leadSuitCards := player.GetCardsOfSuit(leadSuit, trumpSuit, level)

	if hasLeadSuit && len(leadSuitCards) > 0 {
		// Must follow suit
		return aiFollowSuit(player, trick, leadSuit, leadCards, trumpSuit, level)
	}

	// No lead suit cards - consider killing with trump or just discarding
	return aiKillOrDiscard(player, trick, leadCards, trumpSuit, level, game)
}

// aiFollowSuit handles following in the lead suit
func aiFollowSuit(player *Player, trick *Trick, leadSuit Suit, leadCards []Card, trumpSuit Suit, level Rank) []Card {
	leadGroups := AnalyzePlay(leadCards, trumpSuit, level)
	suitCards := player.GetCardsOfSuit(leadSuit, trumpSuit, level)
	needCount := len(leadCards)
	currentWinner := aiCurrentWinner(trick, trumpSuit, level)
	currentWinningPlay := trick.Plays[currentWinner]
	partnerWinning := PlayerTeam(currentWinner) == PlayerTeam(player.Position)
	lastToAct := trick.PlayerCount() == 3
	trickPoints := trick.Points()
	shouldWin := !partnerWinning && (trickPoints >= 10 || lastToAct)
	shouldFeedPartner := partnerWinning && lastToAct

	// If lead is a single card
	if needCount == 1 {
		aiSortByPlayCost(suitCards, trumpSuit, level, true)
		if shouldWin {
			if card := aiSmallestSingleThatBeats(suitCards, currentWinningPlay, leadCards, trumpSuit, level); len(card) > 0 {
				return card
			}
		}
		if shouldFeedPartner {
			if card := aiHighestPointCards(suitCards, 1, trumpSuit, level); len(card) > 0 && card[0].Points() > 0 {
				return card
			}
		}
		return []Card{suitCards[0]}
	}

	// If lead is a pair
	if len(leadGroups) == 1 && leadGroups[0].IsPair {
		pairs := findPairsInCards(suitCards, trumpSuit, level)
		if len(pairs) > 0 {
			aiSortPlaysByCost(pairs, trumpSuit, level, true)
			if shouldWin {
				if play := aiSmallestPlayThatBeats(pairs, currentWinningPlay, leadCards, trumpSuit, level); len(play) > 0 {
					return play
				}
			}
			if shouldFeedPartner {
				aiSortPlaysForPoints(pairs, trumpSuit, level)
				if aiPlayPoints(pairs[0]) > 0 {
					return pairs[0]
				}
			}
			return pairs[0]
		}
		return aiSelectFollowFill(suitCards, needCount, trumpSuit, level, shouldFeedPartner)
	}

	// If lead is a tractor
	for _, g := range leadGroups {
		if g.IsTractor {
			tractors := findTractorsInCards(suitCards, trumpSuit, level)
			tractors = aiExactLengthPlays(tractors, needCount)
			if len(tractors) > 0 {
				aiSortPlaysByCost(tractors, trumpSuit, level, true)
				if shouldWin {
					if play := aiSmallestPlayThatBeats(tractors, currentWinningPlay, leadCards, trumpSuit, level); len(play) > 0 {
						return play
					}
				}
				return tractors[0]
			}
			// No tractor, try pairs and fill the rest with the cheapest suit cards.
			pairs := findPairsInCards(suitCards, trumpSuit, level)
			if len(pairs) > 0 {
				aiSortPlaysByCost(pairs, trumpSuit, level, true)
				var result []Card
				remaining := append([]Card(nil), suitCards...)
				for len(result) < needCount && len(pairs) > 0 {
					pair := pairs[0]
					pairs = pairs[1:]
					if len(result)+len(pair) > needCount {
						break
					}
					result = append(result, pair...)
					remaining = removeCards(remaining, pair)
				}
				if len(result) < needCount {
					result = append(result, aiSelectFollowFill(remaining, needCount-len(result), trumpSuit, level, shouldFeedPartner)...)
				}
				return result
			}
			return aiSelectFollowFill(suitCards, needCount, trumpSuit, level, shouldFeedPartner)
		}
	}

	// Mixed lead (singles + pairs): try to match the structure
	result := aiMatchStructure(suitCards, leadGroups, trumpSuit, level)
	if len(result) > 0 {
		return result
	}

	return aiSelectFollowFill(suitCards, needCount, trumpSuit, level, shouldFeedPartner)
}

// aiMatchStructure tries to match the lead structure with available cards
func aiMatchStructure(cards []Card, leadGroups []CardGroup, trumpSuit Suit, level Rank) []Card {
	var result []Card
	remaining := make([]Card, len(cards))
	copy(remaining, cards)
	sortCardsByRank(remaining)

	for _, lg := range leadGroups {
		if lg.IsTractor {
			// Try to find a tractor
			tractors := findTractorsInCards(remaining, trumpSuit, level)
			if len(tractors) > 0 {
				result = append(result, tractors[0]...)
				remaining = removeCards(remaining, tractors[0])
				continue
			}
			// Try pairs
			pairs := findPairsInCards(remaining, trumpSuit, level)
			needPairs := len(lg.Cards) / 2
			for i := 0; i < min(needPairs, len(pairs)); i++ {
				result = append(result, pairs[i]...)
				remaining = removeCards(remaining, pairs[i])
			}
		} else if lg.IsPair {
			pairs := findPairsInCards(remaining, trumpSuit, level)
			if len(pairs) > 0 {
				result = append(result, pairs[0]...)
				remaining = removeCards(remaining, pairs[0])
			} else {
				// No pairs, play singles
				count := min(2, len(remaining))
				result = append(result, remaining[:count]...)
				remaining = remaining[count:]
			}
		} else {
			// Single
			if len(remaining) > 0 {
				result = append(result, remaining[0])
				remaining = remaining[1:]
			}
		}
	}

	if len(result) == 0 && len(cards) > 0 {
		return cards[:min(len(leadGroups), len(cards))]
	}

	return result
}

// aiKillOrDiscard handles playing when we don't have the lead suit
func aiKillOrDiscard(player *Player, trick *Trick, leadCards []Card, trumpSuit Suit, level Rank, game *Game) []Card {
	_ = game
	trumpCards := filterCards(player.Hand, func(c Card) bool {
		return IsTrump(c, trumpSuit, level)
	})
	needCount := len(leadCards)
	trickPoints := trick.Points()
	currentWinner := aiCurrentWinner(trick, trumpSuit, level)
	partnerWinning := PlayerTeam(currentWinner) == PlayerTeam(player.Position)
	lastToAct := trick.PlayerCount() == 3

	if hasRequiredTrumpCover(player.Hand, leadCards, trumpSuit, level) {
		if cover := aiRequiredTrumpCover(trumpCards, leadCards, trumpSuit, level); len(cover) > 0 {
			return cover
		}
	}

	if partnerWinning {
		return aiDiscardForTrick(player.Hand, needCount, trumpSuit, level, lastToAct)
	}

	if len(trumpCards) > 0 && (trickPoints >= 10 || lastToAct) {
		if killCards := aiSmallestKill(trumpCards, trick, leadCards, trumpSuit, level); len(killCards) > 0 {
			return killCards
		}
	}

	return aiDiscardForTrick(player.Hand, needCount, trumpSuit, level, false)
}

func aiRequiredTrumpCover(trumpCards []Card, leadCards []Card, trumpSuit Suit, level Rank) []Card {
	needCount := len(leadCards)
	leadGroups := AnalyzePlay(leadCards, trumpSuit, level)
	candidates := make([][]Card, 0)

	if needCount == 1 {
		for _, card := range trumpCards {
			candidates = append(candidates, []Card{card})
		}
	} else {
		for _, tractor := range aiExactLengthPlays(findTractorsInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, tractor)
		}
		for _, quad := range aiExactLengthPlays(findQuadsInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, quad)
		}
		for _, triple := range aiExactLengthPlays(findTriplesInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, triple)
		}
		for _, pairSet := range aiPairCoverCandidates(trumpCards, leadCards, trumpSuit, level) {
			candidates = append(candidates, pairSet)
		}
		if matched := aiMatchStructure(trumpCards, leadGroups, trumpSuit, level); len(matched) == needCount {
			candidates = append(candidates, matched)
		}
	}

	aiSortPlaysByCost(candidates, trumpSuit, level, true)
	for _, candidate := range candidates {
		if len(candidate) == needCount && satisfiesTrumpCover(candidate, leadCards, trumpSuit, level) {
			return candidate
		}
	}
	return nil
}

func aiPairCoverCandidates(cards []Card, leadCards []Card, trumpSuit Suit, level Rank) [][]Card {
	needCount := len(leadCards)
	need := leadObligationStats(AnalyzePlay(leadCards, trumpSuit, level))
	neededPairs := need.pairUnits - need.quads*2 - need.triples
	if neededPairs <= 0 {
		return nil
	}
	pairs := findPairsInCards(cards, trumpSuit, level)
	if len(pairs) < neededPairs {
		return nil
	}
	aiSortPlaysByCost(pairs, trumpSuit, level, true)

	type pairKey struct {
		suit Suit
		rank Rank
	}

	var candidates [][]Card
	var selected []Card
	usedKeys := make(map[pairKey]bool)
	const maxPairCoverCandidates = 64

	var search func(start int, pairCount int)
	search = func(start int, pairCount int) {
		if len(candidates) >= maxPairCoverCandidates {
			return
		}
		if pairCount == neededPairs {
			candidate := append([]Card(nil), selected...)
			remaining := removeCards(cards, candidate)
			aiSortByPlayCost(remaining, trumpSuit, level, true)
			for _, card := range remaining {
				if len(candidate) >= needCount {
					break
				}
				candidate = append(candidate, card)
			}
			if len(candidate) == needCount {
				candidates = append(candidates, candidate)
			}
			return
		}
		for i := start; i < len(pairs); i++ {
			if len(pairs[i]) < 2 {
				continue
			}
			key := pairKey{suit: pairs[i][0].Suit, rank: pairs[i][0].Rank}
			if usedKeys[key] {
				continue
			}
			usedKeys[key] = true
			selected = append(selected, pairs[i]...)
			search(i+1, pairCount+1)
			selected = selected[:len(selected)-len(pairs[i])]
			delete(usedKeys, key)
		}
	}

	search(0, 0)
	return candidates
}

func aiCompareCardsForCostTie(a, b Card, trumpSuit Suit, level Rank) int {
	if a.Suit != b.Suit {
		if DisplaySuitOrder(a.Suit) < DisplaySuitOrder(b.Suit) {
			return -1
		}
		return 1
	}
	if a.Rank != b.Rank {
		if a.Rank < b.Rank {
			return -1
		}
		return 1
	}
	if a.Copy < b.Copy {
		return -1
	}
	if a.Copy > b.Copy {
		return 1
	}
	return 0
}

// aiFormKill tries to form a valid kill play from trump cards
func aiFormKill(trumpCards []Card, needPairs, needTractors int, trumpSuit Suit, level Rank) []Card {
	if len(trumpCards) == 0 {
		return nil
	}

	// Simple case: single card lead
	if needPairs == 0 && needTractors == 0 {
		sortCardsByTrumpOrder(trumpCards, trumpSuit, level)
		return []Card{trumpCards[len(trumpCards)-1]} // Play strongest trump
	}

	// Need pairs
	pairs := findPairsInCards(trumpCards, trumpSuit, level)

	if needTractors > 0 {
		// Need tractors
		tractors := findTractorsInCards(trumpCards, trumpSuit, level)
		if len(tractors) > 0 && needPairs <= len(pairs)+len(tractors)*2 {
			return tractors[0]
		}
		// Can't form tractor but can use pairs
		if len(pairs) >= needPairs {
			var result []Card
			for i := 0; i < needPairs; i++ {
				result = append(result, pairs[i]...)
			}
			return result
		}
		return nil
	}

	// Just need pairs
	if len(pairs) >= needPairs {
		var result []Card
		for i := 0; i < needPairs; i++ {
			result = append(result, pairs[i]...)
		}
		return result
	}

	// Not enough pairs, play singles with trump
	sortCardsByTrumpOrder(trumpCards, trumpSuit, level)
	return []Card{trumpCards[len(trumpCards)-1]}
}

func aiBestStructuredLead(hand []Card, trumpSuit Suit, level Rank) []Card {
	candidates := make([][]Card, 0)
	for _, tractor := range findTractorsInCards(hand, trumpSuit, level) {
		if len(tractor) >= 4 && aiAllNonTrump(tractor, trumpSuit, level) {
			candidates = append(candidates, tractor)
		}
	}
	for _, quad := range findQuadsInCards(hand, trumpSuit, level) {
		if aiAllNonTrump(quad, trumpSuit, level) {
			candidates = append(candidates, quad)
		}
	}
	for _, triple := range findTriplesInCards(hand, trumpSuit, level) {
		if aiAllNonTrump(triple, trumpSuit, level) {
			candidates = append(candidates, triple)
		}
	}
	for _, pair := range findPairsInCards(hand, trumpSuit, level) {
		if aiAllNonTrump(pair, trumpSuit, level) {
			candidates = append(candidates, pair)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		return aiLeadScore(candidates[i], trumpSuit, level) > aiLeadScore(candidates[j], trumpSuit, level)
	})
	best := candidates[0]
	if aiPlayPoints(best) > 0 || playType(best, trumpSuit, level) >= 5 || bestCardInPlay(best, trumpSuit, level, EffectiveSuit(best[0], trumpSuit, level)).Rank >= RankQ {
		return best
	}
	return nil
}

func aiCurrentWinner(trick *Trick, trumpSuit Suit, level Rank) PlayerPosition {
	positions, plays := aiCurrentOrderedPlays(trick)
	if len(plays) == 0 {
		return trick.LeadPlayer
	}
	winnerIdx := DetermineTrickWinner(plays, trumpSuit, level)
	return positions[winnerIdx]
}

func aiCurrentOrderedPlays(trick *Trick) ([]PlayerPosition, [][]Card) {
	positions := make([]PlayerPosition, 0, len(trick.Order))
	plays := make([][]Card, 0, len(trick.Order))
	for _, pos := range trick.Order {
		cards, ok := trick.Plays[pos]
		if !ok || len(cards) == 0 {
			continue
		}
		positions = append(positions, pos)
		plays = append(plays, cards)
	}
	return positions, plays
}

func aiSmallestSingleThatBeats(cards []Card, currentWinning []Card, leadCards []Card, trumpSuit Suit, level Rank) []Card {
	candidates := make([][]Card, 0, len(cards))
	for _, card := range cards {
		candidates = append(candidates, []Card{card})
	}
	return aiSmallestPlayThatBeats(candidates, currentWinning, leadCards, trumpSuit, level)
}

func aiSmallestPlayThatBeats(candidates [][]Card, currentWinning []Card, leadCards []Card, trumpSuit Suit, level Rank) []Card {
	if len(leadCards) == 0 {
		return nil
	}
	leadSuit := EffectiveSuit(leadCards[0], trumpSuit, level)
	aiSortPlaysByCost(candidates, trumpSuit, level, true)
	for _, candidate := range candidates {
		if len(candidate) == len(currentWinning) && comparePlays(candidate, currentWinning, leadCards, trumpSuit, level, leadSuit) > 0 {
			return candidate
		}
	}
	return nil
}

func aiSmallestKill(trumpCards []Card, trick *Trick, leadCards []Card, trumpSuit Suit, level Rank) []Card {
	needCount := len(leadCards)
	currentWinner := aiCurrentWinner(trick, trumpSuit, level)
	currentWinning := trick.Plays[currentWinner]
	leadGroups := AnalyzePlay(leadCards, trumpSuit, level)
	candidates := make([][]Card, 0)

	if needCount == 1 {
		for _, card := range trumpCards {
			candidates = append(candidates, []Card{card})
		}
	} else {
		for _, tractor := range aiExactLengthPlays(findTractorsInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, tractor)
		}
		for _, quad := range aiExactLengthPlays(findQuadsInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, quad)
		}
		for _, triple := range aiExactLengthPlays(findTriplesInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, triple)
		}
		for _, pair := range aiExactLengthPlays(findPairsInCards(trumpCards, trumpSuit, level), needCount) {
			candidates = append(candidates, pair)
		}
		if matched := aiMatchStructure(trumpCards, leadGroups, trumpSuit, level); len(matched) == needCount {
			candidates = append(candidates, matched)
		}
	}

	return aiSmallestPlayThatBeats(candidates, currentWinning, leadCards, trumpSuit, level)
}

func aiExactLengthPlays(plays [][]Card, length int) [][]Card {
	result := make([][]Card, 0, len(plays))
	for _, play := range plays {
		if len(play) == length {
			result = append(result, play)
		}
	}
	return result
}

func aiSelectFollowFill(cards []Card, needCount int, trumpSuit Suit, level Rank, feedPoints bool) []Card {
	if feedPoints {
		if points := aiHighestPointCards(cards, needCount, trumpSuit, level); len(points) == needCount && aiPlayPoints(points) > 0 {
			return points
		}
	}
	available := append([]Card(nil), cards...)
	aiSortByPlayCost(available, trumpSuit, level, true)
	if needCount > len(available) {
		needCount = len(available)
	}
	return available[:needCount]
}

func aiDiscardForTrick(hand []Card, needCount int, trumpSuit Suit, level Rank, feedPartner bool) []Card {
	if needCount > len(hand) {
		needCount = len(hand)
	}
	if feedPartner {
		if points := aiHighestPointCards(hand, needCount, trumpSuit, level); len(points) == needCount && aiPlayPoints(points) > 0 {
			return points
		}
	}
	cards := append([]Card(nil), hand...)
	aiSortByPlayCost(cards, trumpSuit, level, true)
	return cards[:needCount]
}

func aiHighestPointCards(cards []Card, count int, trumpSuit Suit, level Rank) []Card {
	if count > len(cards) {
		count = len(cards)
	}
	candidates := append([]Card(nil), cards...)
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Points() != candidates[j].Points() {
			return candidates[i].Points() > candidates[j].Points()
		}
		return aiCardCost(candidates[i], trumpSuit, level) < aiCardCost(candidates[j], trumpSuit, level)
	})
	return candidates[:count]
}

func aiSortedCards(cards []Card, trumpSuit Suit, level Rank, lowFirst bool) []Card {
	result := append([]Card(nil), cards...)
	aiSortByPlayCost(result, trumpSuit, level, lowFirst)
	return result
}

func aiSortByPlayCost(cards []Card, trumpSuit Suit, level Rank, lowFirst bool) {
	sort.Slice(cards, func(i, j int) bool {
		left := aiCardCost(cards[i], trumpSuit, level)
		right := aiCardCost(cards[j], trumpSuit, level)
		if left == right {
			return aiCompareCardsForCostTie(cards[i], cards[j], trumpSuit, level) < 0
		}
		if lowFirst {
			return left < right
		}
		return left > right
	})
}

func aiSortPlaysByCost(plays [][]Card, trumpSuit Suit, level Rank, lowFirst bool) {
	sort.Slice(plays, func(i, j int) bool {
		left := aiPlayCost(plays[i], trumpSuit, level)
		right := aiPlayCost(plays[j], trumpSuit, level)
		if left == right {
			return aiComparePlayForCostTie(plays[i], plays[j], trumpSuit, level) < 0
		}
		if lowFirst {
			return left < right
		}
		return left > right
	})
}

func aiComparePlayForCostTie(a, b []Card, trumpSuit Suit, level Rank) int {
	ac := append([]Card(nil), a...)
	bc := append([]Card(nil), b...)
	aiSortByPlayCost(ac, trumpSuit, level, true)
	aiSortByPlayCost(bc, trumpSuit, level, true)
	if len(ac) != len(bc) {
		if len(ac) < len(bc) {
			return -1
		}
		return 1
	}
	for i := range ac {
		if cmp := aiCompareCardsForCostTie(ac[i], bc[i], trumpSuit, level); cmp != 0 {
			return cmp
		}
	}
	return 0
}

func aiSortPlaysForPoints(plays [][]Card, trumpSuit Suit, level Rank) {
	sort.Slice(plays, func(i, j int) bool {
		if aiPlayPoints(plays[i]) != aiPlayPoints(plays[j]) {
			return aiPlayPoints(plays[i]) > aiPlayPoints(plays[j])
		}
		return aiPlayCost(plays[i], trumpSuit, level) < aiPlayCost(plays[j], trumpSuit, level)
	})
}

func aiPlayCost(cards []Card, trumpSuit Suit, level Rank) int {
	total := 0
	for _, card := range cards {
		total += aiCardCost(card, trumpSuit, level)
	}
	return total + playType(cards, trumpSuit, level)*12
}

func aiLeadScore(cards []Card, trumpSuit Suit, level Rank) int {
	leadSuit := EffectiveSuit(cards[0], trumpSuit, level)
	best := bestCardInPlay(cards, trumpSuit, level, leadSuit)
	return aiPlayPoints(cards)*30 + playType(cards, trumpSuit, level)*45 + len(cards)*8 + cardRankOrder(best, trumpSuit, level)
}

func aiCardCost(card Card, trumpSuit Suit, level Rank) int {
	cost := int(card.Rank)
	cost += card.Points() * 25
	if IsTrump(card, trumpSuit, level) {
		cost += 120 + TrumpOrder(card, trumpSuit, level)*2
	}
	return cost
}

func aiPlayPoints(cards []Card) int {
	total := 0
	for _, card := range cards {
		total += card.Points()
	}
	return total
}

func aiAllNonTrump(cards []Card, trumpSuit Suit, level Rank) bool {
	for _, card := range cards {
		if IsTrump(card, trumpSuit, level) {
			return false
		}
	}
	return true
}

// aiTryThrow attempts to find a 甩牌 (throwing unbeatable cards)
func aiTryThrow(hand []Card, otherHands [][]Card, trumpSuit Suit, level Rank) []Card {
	// Group hand by effective suit
	suitCards := make(map[Suit][]Card)
	for _, c := range hand {
		s := EffectiveSuit(c, trumpSuit, level)
		suitCards[s] = append(suitCards[s], c)
	}

	var bestThrow []Card
	bestPoints := 0

	for suit, cards := range suitCards {
		if len(cards) < 2 {
			continue
		}

		var throwables []Card
		usedRanks := make(map[Rank]bool)

		// Check for unbeatable tractors
		tractors := findTractorsInCards(cards, trumpSuit, level)
		for _, t := range tractors {
			if isMaxTractorCards(t, collectSuitCards(otherHands, suit, trumpSuit, level), trumpSuit, level) {
				throwables = append(throwables, t...)
				for _, c := range t {
					usedRanks[c.Rank] = true
				}
			}
		}

		// Check for unbeatable pairs (not already in tractors)
		pairs := findPairsInCards(cards, trumpSuit, level)
		for _, p := range pairs {
			if usedRanks[p[0].Rank] {
				continue
			}
			if isMaxPairCards(p, collectSuitCards(otherHands, suit, trumpSuit, level), trumpSuit, level) {
				throwables = append(throwables, p...)
				usedRanks[p[0].Rank] = true
			}
		}

		// Check for unbeatable singles (not already in pairs/tractors)
		remaining := filterCards(cards, func(c Card) bool { return !usedRanks[c.Rank] })
		for _, c := range remaining {
			if isMaxSingleCard(c, collectSuitCards(otherHands, suit, trumpSuit, level), trumpSuit, level) {
				throwables = append(throwables, c)
			}
		}

		// Only throw if we have multiple groups (at least 2 cards that aren't just a single pair/tractor)
		groups := AnalyzePlay(throwables, trumpSuit, level)
		if len(groups) >= 2 && len(throwables) >= 2 {
			points := 0
			for _, c := range throwables {
				points += c.Points()
			}
			// Prefer throws with more points, or more cards if points are equal
			if points > bestPoints || (points == bestPoints && len(throwables) > len(bestThrow)) {
				bestThrow = throwables
				bestPoints = points
			}
		}
	}

	return bestThrow
}

// collectSuitCards collects all cards of a given effective suit from other players' hands
func collectSuitCards(hands [][]Card, suit Suit, trumpSuit Suit, level Rank) []Card {
	var result []Card
	for _, hand := range hands {
		for _, c := range hand {
			if EffectiveSuit(c, trumpSuit, level) == suit {
				result = append(result, c)
			}
		}
	}
	return result
}

// Helper functions

func filterCards(cards []Card, pred func(Card) bool) []Card {
	var result []Card
	for _, c := range cards {
		if pred(c) {
			result = append(result, c)
		}
	}
	return result
}

func removeCard(cards []Card, target Card) []Card {
	for i, c := range cards {
		if c == target {
			return append(cards[:i], cards[i+1:]...)
		}
	}
	return cards
}

func removeCards(cards []Card, targets []Card) []Card {
	toRemove := make(map[Card]bool)
	for _, t := range targets {
		toRemove[t] = true
	}
	var result []Card
	for _, c := range cards {
		if !toRemove[c] {
			result = append(result, c)
		} else {
			delete(toRemove, c)
		}
	}
	return result
}

func sortCardsByRank(cards []Card) {
	rand.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] }) // shuffle first for randomness
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			if cards[i].Rank > cards[j].Rank { // ascending (smallest first)
				cards[i], cards[j] = cards[j], cards[i]
			}
		}
	}
}

func sortCardsByTrumpOrder(cards []Card, trumpSuit Suit, level Rank) {
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			if TrumpOrder(cards[i], trumpSuit, level) > TrumpOrder(cards[j], trumpSuit, level) {
				cards[i], cards[j] = cards[j], cards[i]
			}
		}
	}
}

// findPairsInHand finds all pairs in the player's hand
func findPairsInHand(hand []Card, trumpSuit Suit, level Rank, trumpOnly bool) [][]Card {
	return findPairsInCards(hand, trumpSuit, level)
}

// findTriplesInCards finds all triples (3 cards same rank+suit) in a set of cards
func findTriplesInCards(cards []Card, trumpSuit Suit, level Rank) [][]Card {
	type key struct {
		suit Suit
		rank Rank
	}
	count := make(map[key]int)
	cardMap := make(map[key][]Card)
	for _, c := range cards {
		k := key{c.Suit, c.Rank}
		count[k]++
		cardMap[k] = append(cardMap[k], c)
	}
	var triples [][]Card
	for k, c := range count {
		if c >= 3 {
			numTriples := c / 3
			for i := 0; i < numTriples; i++ {
				t := make([]Card, 3)
				copy(t, cardMap[k][i*3:(i+1)*3])
				triples = append(triples, t)
			}
		}
	}
	return triples
}

// findQuadsInCards finds all quads (4 cards same rank+suit) in a set of cards
func findQuadsInCards(cards []Card, trumpSuit Suit, level Rank) [][]Card {
	type key struct {
		suit Suit
		rank Rank
	}
	count := make(map[key]int)
	cardMap := make(map[key][]Card)
	for _, c := range cards {
		k := key{c.Suit, c.Rank}
		count[k]++
		cardMap[k] = append(cardMap[k], c)
	}
	var quads [][]Card
	for k, c := range count {
		if c >= 4 {
			numQuads := c / 4
			for i := 0; i < numQuads; i++ {
				q := make([]Card, 4)
				copy(q, cardMap[k][i*4:(i+1)*4])
				quads = append(quads, q)
			}
		}
	}
	return quads
}

// findPairsInCards finds all pairs in a set of cards
func findPairsInCards(cards []Card, trumpSuit Suit, level Rank) [][]Card {
	// Group by actual suit and rank — only same rank AND same actual suit form a pair
	type key struct {
		suit Suit
		rank Rank
	}
	count := make(map[key]int)
	cardMap := make(map[key][]Card)

	for _, c := range cards {
		k := key{c.Suit, c.Rank}
		count[k]++
		cardMap[k] = append(cardMap[k], c)
	}

	var pairs [][]Card
	for k, c := range count {
		if c >= 2 {
			numPairs := c / 2
			for i := 0; i < numPairs; i++ {
				p := make([]Card, 2)
				copy(p, cardMap[k][i*2:(i+1)*2])
				pairs = append(pairs, p)
			}
		}
	}

	return pairs
}

// findTractorsInCards finds all tractors in a set of cards
func findTractorsInCards(cards []Card, trumpSuit Suit, level Rank) [][]Card {
	pairs := findPairsInCards(cards, trumpSuit, level)
	if len(pairs) < 2 {
		return nil
	}

	// Tractors must stay within the same actual suit, even inside trump.
	pairRanksBySuit := make(map[Suit][]Rank)
	for _, p := range pairs {
		s := p[0].Suit
		pairRanksBySuit[s] = append(pairRanksBySuit[s], p[0].Rank)
	}

	var tractors [][]Card
	for suit, ranks := range pairRanksBySuit {
		sortRanks(ranks, trumpSuit, level)

		// Find consecutive ranks
		current := []Rank{ranks[0]}
		for i := 1; i < len(ranks); i++ {
			if areConsecutiveRanks(current[len(current)-1], ranks[i], trumpSuit, level) {
				current = append(current, ranks[i])
			} else {
				if len(current) >= 2 {
					tractors = append(tractors, buildTractor(current, cards, suit))
				}
				current = []Rank{ranks[i]}
			}
		}
		if len(current) >= 2 {
			tractors = append(tractors, buildTractor(current, cards, suit))
		}
	}

	return tractors
}

func buildTractor(ranks []Rank, cards []Card, actualSuit Suit) []Card {
	var result []Card
	for _, r := range ranks {
		count := 0
		for _, c := range cards {
			if c.Rank == r && c.Suit == actualSuit && count < 2 {
				result = append(result, c)
				count++
			}
		}
	}
	return result
}
