package main

// BidType represents the type of bid
type BidType int

const (
	BidNone        BidType = iota // No bid
	BidSingleLevel                // 单张级牌 (single level rank)
	BidPairLevel                  // 对级牌 (pair of level rank)
	BidTripleLevel                // 三张级牌 (three of level rank)
	BidQuadLevel                  // 四张级牌 (four of level rank)
	BidPairJoker                  // 对王 (pair of jokers, no trump)
)

func (b BidType) String() string {
	switch b {
	case BidNone:
		return "无"
	case BidSingleLevel:
		return "单张级牌"
	case BidPairLevel:
		return "对级牌"
	case BidTripleLevel:
		return "三张级牌"
	case BidQuadLevel:
		return "四张级牌"
	case BidPairJoker:
		return "对王(无主)"
	default:
		return "未知"
	}
}

// Bid represents a bid made by a player
type Bid struct {
	Type     BidType
	Suit     Suit // The suit being declared as trump (meaningless for BidPairJoker)
	Player   PlayerPosition
	Priority int // Higher priority overrides lower
}

// BidPriority returns the priority of a bid type
func BidPriority(bidType BidType) int {
	switch bidType {
	case BidSingleLevel:
		return 1
	case BidPairLevel:
		return 2
	case BidTripleLevel:
		return 3
	case BidQuadLevel:
		return 4
	case BidPairJoker:
		return 5
	default:
		return 0
	}
}

// CanBid checks if a player can make a bid given their hand
func CanBid(player *Player, level Rank) []Bid {
	var bids []Bid

	// Check level-rank cards per suit. A single level card can establish trump,
	// while pairs/triples can override weaker bids.
	suitLevelCount := make(map[Suit]int)
	for _, c := range player.Hand {
		if c.Rank == level {
			suitLevelCount[c.Suit]++
		}
	}

	levelSuits := []Suit{SuitSpade, SuitHeart, SuitDiamond, SuitClub}
	if level == RankSmallJoker || level == RankBigJoker {
		levelSuits = []Suit{SuitJoker}
	}

	for _, suit := range levelSuits {
		count := suitLevelCount[suit]
		if count >= 1 {
			bids = append(bids, Bid{
				Type:     BidSingleLevel,
				Suit:     suit,
				Player:   player.Position,
				Priority: BidPriority(BidSingleLevel),
			})
		}
		if count >= 2 {
			bids = append(bids, Bid{
				Type:     BidPairLevel,
				Suit:     suit,
				Player:   player.Position,
				Priority: BidPriority(BidPairLevel),
			})
		}
		if count >= 3 {
			bids = append(bids, Bid{
				Type:     BidTripleLevel,
				Suit:     suit,
				Player:   player.Position,
				Priority: BidPriority(BidTripleLevel),
			})
		}
		if count >= 4 {
			bids = append(bids, Bid{
				Type:     BidQuadLevel,
				Suit:     suit,
				Player:   player.Position,
				Priority: BidPriority(BidQuadLevel),
			})
		}
	}

	return bids
}

// CanOverrideBid checks if a new bid can override the current bid
func CanOverrideBid(newBid, currentBid Bid) bool {
	return newBid.Priority > currentBid.Priority
}

// GetTrumpSuit returns the trump suit from the bid result
func GetTrumpSuit(bid *Bid) Suit {
	if bid == nil {
		return SuitJoker // No bid = no trump
	}
	if bid.Type == BidPairJoker {
		return SuitJoker // No trump
	}
	return bid.Suit
}
