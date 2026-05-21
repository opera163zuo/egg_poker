package main

import (
	"fmt"
	"math/rand"
	"sort"
)

// Suit represents a card suit.
type Suit int

const (
	SuitSpade Suit = iota
	SuitHeart
	SuitDiamond
	SuitClub
	SuitJoker
)

var suitSymbols = map[Suit]string{
	SuitSpade:   "♠",
	SuitHeart:   "♥",
	SuitDiamond: "♦",
	SuitClub:    "♣",
	SuitJoker:   "🃏",
}

var suitNames = map[Suit]string{
	SuitSpade:   "黑桃",
	SuitHeart:   "红心",
	SuitDiamond: "方块",
	SuitClub:    "梅花",
	SuitJoker:   "王",
}

func (s Suit) String() string {
	if name, ok := suitNames[s]; ok {
		return name
	}
	return fmt.Sprintf("Suit(%d)", int(s))
}

func (s Suit) Symbol() string {
	if sym, ok := suitSymbols[s]; ok {
		return sym
	}
	return "?"
}

// Rank represents a card rank.
type Rank int

const (
	Rank2  Rank = 2
	Rank3  Rank = 3
	Rank4  Rank = 4
	Rank5  Rank = 5
	Rank6  Rank = 6
	Rank7  Rank = 7
	Rank8  Rank = 8
	Rank9  Rank = 9
	Rank10 Rank = 10
	RankJ  Rank = 11
	RankQ  Rank = 12
	RankK  Rank = 13
	RankA  Rank = 14

	RankGameWon Rank = 100

	RankSmallJoker Rank = 15
	RankBigJoker   Rank = 16
)

var rankSymbols = map[Rank]string{
	Rank2:          "2",
	Rank3:          "3",
	Rank4:          "4",
	Rank5:          "5",
	Rank6:          "6",
	Rank7:          "7",
	Rank8:          "8",
	Rank9:          "9",
	Rank10:         "10",
	RankJ:          "J",
	RankQ:          "Q",
	RankK:          "K",
	RankA:          "A",
	RankSmallJoker: "小王",
	RankBigJoker:   "大王",
}

func (r Rank) String() string {
	if sym, ok := rankSymbols[r]; ok {
		return sym
	}
	return fmt.Sprintf("Rank(%d)", int(r))
}

// Card represents a single physical card. Copy is 0-1 in Guandan's two-deck
// game and lets two otherwise identical cards remain distinguishable.
type Card struct {
	Suit Suit
	Rank Rank
	Copy int
}

func (c Card) String() string {
	if c.Suit == SuitJoker {
		return c.Rank.String()
	}
	return c.Suit.Symbol() + c.Rank.String()
}

func (c Card) FullName() string {
	if c.Suit == SuitJoker {
		return c.Rank.String()
	}
	return c.Suit.String() + c.Rank.String()
}

func (c Card) IsJoker() bool {
	return c.Suit == SuitJoker
}

// Points is kept for UI/test compatibility. Guandan does not use score cards.
func (c Card) Points() int {
	return 0
}

// NewDeck creates the two standard decks used by Guandan: 108 cards total.
func NewDeck() []Card {
	deck := make([]Card, 0, 108)
	suits := []Suit{SuitSpade, SuitHeart, SuitDiamond, SuitClub}
	ranks := []Rank{Rank2, Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9, Rank10, RankJ, RankQ, RankK, RankA}

	for copyID := 0; copyID < 2; copyID++ {
		for _, suit := range suits {
			for _, rank := range ranks {
				deck = append(deck, Card{Suit: suit, Rank: rank, Copy: copyID})
			}
		}
		deck = append(deck, Card{Suit: SuitJoker, Rank: RankSmallJoker, Copy: copyID})
		deck = append(deck, Card{Suit: SuitJoker, Rank: RankBigJoker, Copy: copyID})
	}

	return deck
}

func ShuffleDeck(deck []Card, rng *rand.Rand) {
	rng.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
}

func SortCards(cards []Card, _ Suit, level Rank) {
	sort.SliceStable(cards, func(i, j int) bool {
		return CompareForSort(cards[i], cards[j], SuitHeart, level) < 0
	})
}

// CompareForSort orders cards by suit group and then by Guandan strength. The
// red-heart level cards (wildcards) are kept at the far right of the heart row.
func CompareForSort(a, b Card, _ Suit, level Rank) int {
	aGroup := displayGroupOrder(a, level)
	bGroup := displayGroupOrder(b, level)
	if aGroup != bGroup {
		if aGroup < bGroup {
			return -1
		}
		return 1
	}

	aStrength := CardRankStrength(a, level)
	bStrength := CardRankStrength(b, level)
	if aStrength != bStrength {
		if aStrength < bStrength {
			return -1
		}
		return 1
	}

	if a.Suit != b.Suit {
		if DisplaySuitOrder(a.Suit) < DisplaySuitOrder(b.Suit) {
			return -1
		}
		return 1
	}
	if a.Copy != b.Copy {
		if a.Copy < b.Copy {
			return -1
		}
		return 1
	}
	return 0
}

func displayGroupOrder(card Card, level Rank) int {
	if card.IsJoker() {
		return 5
	}
	if IsWildCard(card, level) {
		return 4
	}
	return DisplaySuitOrder(card.Suit)
}

func DisplaySuitOrder(s Suit) int {
	switch s {
	case SuitDiamond:
		return 0
	case SuitClub:
		return 1
	case SuitSpade:
		return 2
	case SuitHeart:
		return 3
	case SuitJoker:
		return 5
	default:
		return 6
	}
}

func NonTrumpDisplayOrder(trumpSuit Suit) []Suit {
	order := []Suit{SuitDiamond, SuitClub, SuitSpade, SuitHeart}
	result := make([]Suit, 0, len(order))
	for _, suit := range order {
		if suit != trumpSuit {
			result = append(result, suit)
		}
	}
	return result
}

func GroupBySuit(cards []Card, trumpSuit Suit, level Rank) map[Suit][]Card {
	groups := make(map[Suit][]Card)
	for _, c := range cards {
		groups[EffectiveSuit(c, trumpSuit, level)] = append(groups[EffectiveSuit(c, trumpSuit, level)], c)
	}
	for suit := range groups {
		SortCards(groups[suit], trumpSuit, level)
	}
	return groups
}

func RankLevel(level int) Rank {
	if level >= int(Rank2) && level <= int(RankA) {
		return Rank(level)
	}
	return Rank2
}

func LevelFromRank(r Rank) int {
	switch r {
	case Rank2, Rank3, Rank4, Rank5, Rank6, Rank7, Rank8, Rank9, Rank10, RankJ, RankQ, RankK, RankA:
		return int(r)
	case RankSmallJoker:
		return 15
	case RankBigJoker:
		return 16
	default:
		return int(r)
	}
}

func NextLevel(current Rank) Rank {
	switch current {
	case RankGameWon:
		return RankGameWon
	case RankA:
		return RankGameWon
	default:
		if current >= Rank2 && current < RankA {
			return current + 1
		}
		return Rank2
	}
}

func LevelDisplayName(level Rank) string {
	if level >= RankGameWon {
		return "已通关"
	}
	return level.String()
}
