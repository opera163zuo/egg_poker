package main

import (
	"sort"
)

// GuandanPlayKind is the normalized type of a selected play.
type GuandanPlayKind int

const (
	PlayInvalid GuandanPlayKind = iota
	PlaySingle
	PlayPair
	PlayTriple
	PlayFullHouse
	PlayStraight
	PlayPairStraight
	PlayTripleStraight
	PlayBomb
	PlayStraightFlush
	PlayJokerBomb
)

func (k GuandanPlayKind) String() string {
	switch k {
	case PlaySingle:
		return "单张"
	case PlayPair:
		return "对子"
	case PlayTriple:
		return "三张"
	case PlayFullHouse:
		return "三带二"
	case PlayStraight:
		return "顺子"
	case PlayPairStraight:
		return "连对"
	case PlayTripleStraight:
		return "钢板"
	case PlayBomb:
		return "炸弹"
	case PlayStraightFlush:
		return "同花顺"
	case PlayJokerBomb:
		return "王炸"
	default:
		return "无效"
	}
}

type GuandanPlay struct {
	Kind      GuandanPlayKind
	Cards     []Card
	Rank      Rank
	Primary   int
	Length    int
	BombPower int
	Wilds     int
}

func (p GuandanPlay) Valid() bool {
	return p.Kind != PlayInvalid
}

func (p GuandanPlay) IsBomb() bool {
	return p.Kind == PlayBomb || p.Kind == PlayStraightFlush || p.Kind == PlayJokerBomb
}

func IsWildCard(card Card, level Rank) bool {
	return card.Suit == SuitHeart && card.Rank == level && level >= Rank2 && level <= RankA
}

// IsTrump is retained as a UI grouping flag. In Guandan only the red-heart
// level card is highlighted as the wildcard.
func IsTrump(card Card, _ Suit, level Rank) bool {
	return IsWildCard(card, level)
}

func EffectiveSuit(card Card, _ Suit, level Rank) Suit {
	if IsWildCard(card, level) {
		return SuitHeart
	}
	return card.Suit
}

func TrumpOrder(card Card, _ Suit, level Rank) int {
	return CardRankStrength(card, level)
}

func CardRankStrength(card Card, level Rank) int {
	if card.Rank == RankBigJoker {
		return 18
	}
	if card.Rank == RankSmallJoker {
		return 17
	}
	return RankStrength(card.Rank, level)
}

func RankStrength(rank Rank, level Rank) int {
	if rank == level && rank >= Rank2 && rank <= RankA {
		return 16
	}
	switch rank {
	case RankA:
		return 14
	case RankK:
		return 13
	case RankQ:
		return 12
	case RankJ:
		return 11
	case Rank10:
		return 10
	case Rank9:
		return 9
	case Rank8:
		return 8
	case Rank7:
		return 7
	case Rank6:
		return 6
	case Rank5:
		return 5
	case Rank4:
		return 4
	case Rank3:
		return 3
	case Rank2:
		return 2
	default:
		return int(rank)
	}
}

func sequenceValue(rank Rank) int {
	if rank >= Rank3 && rank <= RankA {
		return int(rank)
	}
	return 0
}

func CompareCards(a, b Card, _ Suit, level Rank, _ Suit) int {
	as := CardRankStrength(a, level)
	bs := CardRankStrength(b, level)
	if as > bs {
		return 1
	}
	if as < bs {
		return -1
	}
	return 0
}

func AnalyzeGuandanPlay(cards []Card, level Rank) (GuandanPlay, bool) {
	cards = append([]Card(nil), cards...)
	if len(cards) == 0 {
		return GuandanPlay{}, false
	}
	wilds := countWilds(cards, level)

	if len(cards) == 4 && allJokers(cards) {
		return GuandanPlay{Kind: PlayJokerBomb, Cards: cards, Rank: RankBigJoker, Primary: 100, Length: 4, BombPower: 10000, Wilds: wilds}, true
	}

	if len(cards) >= 4 {
		if rank, ok := sameRankTarget(cards, level, len(cards)); ok {
			primary := RankStrength(rank, level)
			return GuandanPlay{Kind: PlayBomb, Cards: cards, Rank: rank, Primary: primary, Length: len(cards), BombPower: rankBombPower(len(cards), primary), Wilds: wilds}, true
		}
	}

	if len(cards) == 5 {
		if high, ok := straightFlushHigh(cards, level); ok {
			return GuandanPlay{Kind: PlayStraightFlush, Cards: cards, Rank: high, Primary: sequenceValue(high), Length: 5, BombPower: 5500 + sequenceValue(high), Wilds: wilds}, true
		}
	}

	switch len(cards) {
	case 1:
		rank := cards[0].Rank
		return GuandanPlay{Kind: PlaySingle, Cards: cards, Rank: rank, Primary: CardRankStrength(cards[0], level), Length: 1, Wilds: wilds}, true
	case 2:
		if rank, ok := sameRankTarget(cards, level, 2); ok {
			return GuandanPlay{Kind: PlayPair, Cards: cards, Rank: rank, Primary: RankStrength(rank, level), Length: 2, Wilds: wilds}, true
		}
	case 3:
		if rank, ok := sameRankTarget(cards, level, 3); ok {
			return GuandanPlay{Kind: PlayTriple, Cards: cards, Rank: rank, Primary: RankStrength(rank, level), Length: 3, Wilds: wilds}, true
		}
	case 5:
		if rank, ok := fullHouseTripleRank(cards, level); ok {
			return GuandanPlay{Kind: PlayFullHouse, Cards: cards, Rank: rank, Primary: RankStrength(rank, level), Length: 5, Wilds: wilds}, true
		}
		if high, ok := straightHigh(cards, level); ok {
			return GuandanPlay{Kind: PlayStraight, Cards: cards, Rank: high, Primary: sequenceValue(high), Length: 5, Wilds: wilds}, true
		}
	}

	if len(cards) >= 6 && len(cards)%2 == 0 {
		if high, ok := repeatedSequenceHigh(cards, level, 2); ok {
			return GuandanPlay{Kind: PlayPairStraight, Cards: cards, Rank: high, Primary: sequenceValue(high), Length: len(cards), Wilds: wilds}, true
		}
	}
	if len(cards) >= 6 && len(cards)%3 == 0 {
		if high, ok := repeatedSequenceHigh(cards, level, 3); ok {
			return GuandanPlay{Kind: PlayTripleStraight, Cards: cards, Rank: high, Primary: sequenceValue(high), Length: len(cards), Wilds: wilds}, true
		}
	}

	return GuandanPlay{}, false
}

func rankBombPower(length int, primary int) int {
	switch {
	case length >= 6:
		return 6000 + length*100 + primary
	case length == 5:
		return 5000 + primary
	default:
		return 4000 + primary
	}
}

func ValidatePlay(played []Card, lead []Card, _ []Card, _ [][]Card, _ Suit, level Rank) bool {
	if len(played) == 0 {
		return false
	}
	if _, ok := AnalyzeGuandanPlay(played, level); !ok {
		return false
	}
	if len(lead) == 0 {
		return true
	}
	return GuandanCanBeat(played, lead, level)
}

func GuandanCanBeat(candidate []Card, current []Card, level Rank) bool {
	next, ok := AnalyzeGuandanPlay(candidate, level)
	if !ok {
		return false
	}
	prev, ok := AnalyzeGuandanPlay(current, level)
	if !ok {
		return true
	}

	if next.IsBomb() || prev.IsBomb() {
		if !next.IsBomb() {
			return false
		}
		if !prev.IsBomb() {
			return true
		}
		if next.BombPower != prev.BombPower {
			return next.BombPower > prev.BombPower
		}
		return next.Primary > prev.Primary
	}

	return next.Kind == prev.Kind && next.Length == prev.Length && next.Primary > prev.Primary
}

func countWilds(cards []Card, level Rank) int {
	count := 0
	for _, card := range cards {
		if IsWildCard(card, level) {
			count++
		}
	}
	return count
}

func allJokers(cards []Card) bool {
	for _, card := range cards {
		if !card.IsJoker() {
			return false
		}
	}
	return true
}

func naturalRankCounts(cards []Card, level Rank) (map[Rank]int, int, bool) {
	counts := make(map[Rank]int)
	wilds := 0
	for _, card := range cards {
		switch {
		case IsWildCard(card, level):
			wilds++
		case card.IsJoker():
			return nil, 0, false
		default:
			counts[card.Rank]++
		}
	}
	return counts, wilds, true
}

func sameRankTarget(cards []Card, level Rank, needed int) (Rank, bool) {
	counts, wilds, ok := naturalRankCounts(cards, level)
	if !ok {
		return 0, false
	}
	if len(counts) > 1 {
		return 0, false
	}
	var candidates []Rank
	if len(counts) == 0 {
		candidates = normalRanks()
	} else {
		for rank := range counts {
			candidates = append(candidates, rank)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return RankStrength(candidates[i], level) > RankStrength(candidates[j], level)
	})
	for _, rank := range candidates {
		if counts[rank]+wilds >= needed {
			return rank, true
		}
	}
	return 0, false
}

func fullHouseTripleRank(cards []Card, level Rank) (Rank, bool) {
	counts, wilds, ok := naturalRankCounts(cards, level)
	if !ok {
		return 0, false
	}
	ranks := normalRanks()
	var best Rank
	bestStrength := -1
	for _, tripleRank := range ranks {
		for _, pairRank := range ranks {
			if pairRank == tripleRank {
				continue
			}
			cost := missing(counts[tripleRank], 3) + missing(counts[pairRank], 2)
			if cost > wilds {
				continue
			}
			if hasOutsideRanks(counts, tripleRank, pairRank) {
				continue
			}
			strength := RankStrength(tripleRank, level)
			if strength > bestStrength {
				best = tripleRank
				bestStrength = strength
			}
		}
	}
	return best, bestStrength >= 0
}

func straightHigh(cards []Card, level Rank) (Rank, bool) {
	return sequenceHigh(cards, level, 1, 5)
}

func straightFlushHigh(cards []Card, level Rank) (Rank, bool) {
	if hasNaturalJoker(cards, level) {
		return 0, false
	}
	var suit *Suit
	for _, card := range cards {
		if IsWildCard(card, level) {
			continue
		}
		if card.Rank == Rank2 {
			return 0, false
		}
		c := card.Suit
		if suit == nil {
			suit = &c
		} else if *suit != c {
			return 0, false
		}
	}
	return straightHigh(cards, level)
}

func repeatedSequenceHigh(cards []Card, level Rank, repeat int) (Rank, bool) {
	units := len(cards) / repeat
	minUnits := 3
	if repeat == 3 {
		minUnits = 2
	}
	if units < minUnits {
		return 0, false
	}
	return sequenceHigh(cards, level, repeat, units)
}

func sequenceHigh(cards []Card, level Rank, repeat int, units int) (Rank, bool) {
	counts, wilds, ok := naturalRankCounts(cards, level)
	if !ok {
		return 0, false
	}
	for rank, count := range counts {
		if rank == Rank2 || count > repeat {
			return 0, false
		}
	}
	seq := sequenceRanks()
	var best Rank
	bestValue := -1
	for start := 0; start+units <= len(seq); start++ {
		window := seq[start : start+units]
		allowed := make(map[Rank]bool, units)
		cost := 0
		for _, rank := range window {
			allowed[rank] = true
			cost += missing(counts[rank], repeat)
		}
		if cost > wilds {
			continue
		}
		outside := false
		for rank := range counts {
			if !allowed[rank] {
				outside = true
				break
			}
		}
		if outside {
			continue
		}
		high := window[len(window)-1]
		value := sequenceValue(high)
		if value > bestValue {
			best = high
			bestValue = value
		}
	}
	return best, bestValue >= 0
}

func normalRanks() []Rank {
	return []Rank{Rank2, Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9, Rank10, RankJ, RankQ, RankK, RankA}
}

func sequenceRanks() []Rank {
	return []Rank{Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9, Rank10, RankJ, RankQ, RankK, RankA}
}

func missing(have int, need int) int {
	if have >= need {
		return 0
	}
	return need - have
}

func hasOutsideRanks(counts map[Rank]int, a Rank, b Rank) bool {
	for rank := range counts {
		if rank != a && rank != b {
			return true
		}
	}
	return false
}

func hasNaturalJoker(cards []Card, level Rank) bool {
	for _, card := range cards {
		if card.IsJoker() && !IsWildCard(card, level) {
			return true
		}
	}
	return false
}

func playKindName(cards []Card, level Rank) string {
	if play, ok := AnalyzeGuandanPlay(cards, level); ok {
		return play.Kind.String()
	}
	return "无效牌型"
}

func cardsToString(cards []Card) string {
	if len(cards) == 0 {
		return "[]"
	}
	out := ""
	for i, card := range cards {
		if i > 0 {
			out += " "
		}
		out += card.String()
	}
	return out
}

// Compatibility helpers kept for older call sites that still speak in terms of
// tricks and card points.
func CalculateTrickPoints(plays [][]Card) int {
	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
