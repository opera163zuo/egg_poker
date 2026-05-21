package main

import "sort"

func aiPlay(player *Player, trick *Trick, game *Game) []Card {
	level := game.DealerLevel()
	if trick == nil || len(trick.BestPlay) == 0 {
		return aiLead(player, SuitJoker, level, game)
	}
	return aiFollow(player, trick, SuitJoker, level, game)
}

func aiLead(player *Player, _ Suit, level Rank, _ *Game) []Card {
	if len(player.Hand) == 0 {
		return nil
	}
	cards := append([]Card(nil), player.Hand...)
	SortCards(cards, SuitJoker, level)
	return []Card{cards[0]}
}

func aiFollow(player *Player, trick *Trick, _ Suit, level Rank, _ *Game) []Card {
	if trick == nil || len(trick.BestPlay) == 0 {
		return aiLead(player, SuitJoker, level, nil)
	}
	return smallestResponse(player.Hand, trick.BestPlay, level)
}

func aiSafePlay(player *Player, trick *Trick, _ Suit, level Rank) []Card {
	if len(player.Hand) == 0 {
		return nil
	}
	if trick == nil || len(trick.BestPlay) == 0 {
		return aiLead(player, SuitJoker, level, nil)
	}
	if play := smallestResponse(player.Hand, trick.BestPlay, level); len(play) > 0 {
		return play
	}
	return nil
}

func findFirstValidPlay(hand []Card, leadCards []Card, _ [][]Card, _ Suit, level Rank) []Card {
	if len(hand) == 0 {
		return nil
	}
	if len(leadCards) == 0 {
		cards := append([]Card(nil), hand...)
		SortCards(cards, SuitJoker, level)
		return []Card{cards[0]}
	}
	return smallestResponse(hand, leadCards, level)
}

func smallestResponse(hand []Card, target []Card, level Rank) []Card {
	targetInfo, ok := AnalyzeGuandanPlay(target, level)
	if !ok {
		return nil
	}

	candidates := make([][]Card, 0)
	if targetInfo.Length <= 7 {
		enumerateCombinations(hand, targetInfo.Length, func(combo []Card) {
			if GuandanCanBeat(combo, target, level) {
				candidates = append(candidates, append([]Card(nil), combo...))
			}
		})
	}

	for _, bomb := range bombCandidates(hand, level) {
		if GuandanCanBeat(bomb, target, level) {
			candidates = append(candidates, bomb)
		}
	}

	if len(candidates) == 0 {
		return nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return playCost(candidates[i], level) < playCost(candidates[j], level)
	})
	return candidates[0]
}

func bombCandidates(hand []Card, level Rank) [][]Card {
	var candidates [][]Card
	if jokers := jokerBomb(hand); len(jokers) == 4 {
		candidates = append(candidates, jokers)
	}

	wilds := filterCards(hand, func(c Card) bool { return IsWildCard(c, level) })
	for _, rank := range normalRanks() {
		naturals := filterCards(hand, func(c Card) bool {
			return !IsWildCard(c, level) && !c.IsJoker() && c.Rank == rank
		})
		for size := 4; size <= len(naturals)+len(wilds); size++ {
			play := make([]Card, 0, size)
			useNaturals := min(size, len(naturals))
			play = append(play, naturals[:useNaturals]...)
			needWilds := size - useNaturals
			if needWilds > len(wilds) {
				continue
			}
			play = append(play, wilds[:needWilds]...)
			if _, ok := AnalyzeGuandanPlay(play, level); ok {
				candidates = append(candidates, append([]Card(nil), play...))
			}
		}
	}

	enumerateCombinations(hand, 5, func(combo []Card) {
		if play, ok := AnalyzeGuandanPlay(combo, level); ok && play.Kind == PlayStraightFlush {
			candidates = append(candidates, append([]Card(nil), combo...))
		}
	})
	return dedupePlays(candidates)
}

func jokerBomb(hand []Card) []Card {
	var jokers []Card
	for _, card := range hand {
		if card.IsJoker() {
			jokers = append(jokers, card)
		}
	}
	if len(jokers) == 4 {
		return jokers
	}
	return nil
}

func enumerateCombinations(cards []Card, size int, visit func([]Card)) {
	if size <= 0 || size > len(cards) {
		return
	}
	combo := make([]Card, 0, size)
	var walk func(start int)
	walk = func(start int) {
		if len(combo) == size {
			visit(combo)
			return
		}
		need := size - len(combo)
		for i := start; i <= len(cards)-need; i++ {
			combo = append(combo, cards[i])
			walk(i + 1)
			combo = combo[:len(combo)-1]
		}
	}
	walk(0)
}

func playCost(cards []Card, level Rank) int {
	play, _ := AnalyzeGuandanPlay(cards, level)
	cost := play.Primary + play.Length*3
	if play.IsBomb() {
		cost += play.BombPower
	}
	for _, card := range cards {
		if IsWildCard(card, level) {
			cost += 200
		}
		if card.IsJoker() {
			cost += 300
		}
	}
	return cost
}

func dedupePlays(plays [][]Card) [][]Card {
	seen := make(map[string]bool)
	out := make([][]Card, 0, len(plays))
	for _, play := range plays {
		key := playKey(play)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, play)
	}
	return out
}

func playKey(cards []Card) string {
	sorted := append([]Card(nil), cards...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Suit != sorted[j].Suit {
			return sorted[i].Suit < sorted[j].Suit
		}
		if sorted[i].Rank != sorted[j].Rank {
			return sorted[i].Rank < sorted[j].Rank
		}
		return sorted[i].Copy < sorted[j].Copy
	})
	key := ""
	for _, card := range sorted {
		key += card.String() + "#" + string(rune('0'+card.Copy)) + "|"
	}
	return key
}

func filterCards(cards []Card, pred func(Card) bool) []Card {
	result := make([]Card, 0)
	for _, card := range cards {
		if pred(card) {
			result = append(result, card)
		}
	}
	return result
}

func removeCards(cards []Card, targets []Card) []Card {
	toRemove := make(map[Card]int)
	for _, target := range targets {
		toRemove[target]++
	}
	result := make([]Card, 0, len(cards)-len(targets))
	for _, card := range cards {
		if toRemove[card] > 0 {
			toRemove[card]--
			continue
		}
		result = append(result, card)
	}
	return result
}
