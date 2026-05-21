package main

// Trick represents the current Guandan table round. Players may pass, and the
// round ends when every active opponent has passed after the best play.
type Trick struct {
	LeadPlayer PlayerPosition
	Plays      map[PlayerPosition][]Card
	Order      []PlayerPosition
	Passes     map[PlayerPosition]bool

	level Rank

	BestPlayer PlayerPosition
	BestPlay   []Card
}

func NewTrick(leadPlayer PlayerPosition, _ Suit, level Rank) *Trick {
	return &Trick{
		LeadPlayer: leadPlayer,
		Plays:      make(map[PlayerPosition][]Card),
		Passes:     make(map[PlayerPosition]bool),
		Order:      []PlayerPosition{},
		level:      level,
		BestPlayer: leadPlayer,
	}
}

func (t *Trick) AddPlay(player PlayerPosition, cards []Card) {
	t.Order = append(t.Order, player)
	if len(cards) == 0 {
		t.Passes[player] = true
		return
	}
	copied := append([]Card(nil), cards...)
	t.Plays[player] = copied
	t.Passes[player] = false
	if len(t.BestPlay) == 0 || GuandanCanBeat(copied, t.BestPlay, t.level) {
		t.BestPlay = copied
		t.BestPlayer = player
	}
}

func (t *Trick) AddPass(player PlayerPosition) {
	t.AddPlay(player, nil)
}

func (t *Trick) IsComplete() bool {
	return false
}

func (t *Trick) Winner() PlayerPosition {
	return t.BestPlayer
}

func (t *Trick) Points() int {
	return 0
}

func (t *Trick) LeadSuit() Suit {
	return SuitJoker
}

func (t *Trick) LeadCards() []Card {
	return append([]Card(nil), t.BestPlay...)
}

func (t *Trick) NextPlayer() PlayerPosition {
	if len(t.Order) == 0 {
		return t.LeadPlayer
	}
	return t.Order[len(t.Order)-1].Next()
}

func (t *Trick) PlayerCount() int {
	return len(t.Order)
}

func (t *Trick) IsKillTrick() bool {
	return false
}

func (t *Trick) DisplayTrick() string {
	result := ""
	for _, pos := range t.Order {
		cards := t.Plays[pos]
		if len(cards) == 0 {
			result += formatPosition(pos) + ": 过\n"
			continue
		}
		result += formatPosition(pos) + ": " + cardsToString(cards) + "\n"
	}
	return result
}

func formatPosition(pos PlayerPosition) string {
	switch pos {
	case PositionSouth:
		return "下(你)"
	case PositionWest:
		return "左(AI)"
	case PositionNorth:
		return "上(AI)"
	case PositionEast:
		return "右(AI)"
	}
	return "??"
}
