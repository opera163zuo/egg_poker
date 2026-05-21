package ui

import (
	"fmt"
	"sort"
	"strings"
)

// AutoActionFromView returns the next safe UI action for an automated human
// player. It only acts on states that normally wait for user input.
func AutoActionFromView(view TableView) (UIAction, string, bool) {
	if action, label, ok := autoButtonAction(view); ok {
		return action, label, true
	}

	switch view.Phase {
	case PhaseBidding:
		if len(view.BidChoices) == 0 {
			return UIAction{}, "", false
		}
		choice := view.BidChoices[0]
		return UIAction{Type: ActionBid, BidType: choice.Type, BidSuit: choice.Suit},
			fmt.Sprintf("bid %s %s", choice.Type, choice.Suit), true

	case PhaseDiscard:
		need := view.DiscardCount
		hand := view.Players[0].HandCards
		if need <= 0 || len(hand) < need {
			return UIAction{}, "", false
		}
		indices := autoDiscardIndices(hand, need)
		return UIAction{Type: ActionPlay, CardIdx: indices},
			fmt.Sprintf("discard %d cards", len(indices)), true

	case PhasePlaying:
		if !view.WaitingForHuman {
			return UIAction{}, "", false
		}
		if len(view.HintCardIdx) > 0 {
			indices := append([]int(nil), view.HintCardIdx...)
			sort.Ints(indices)
			return UIAction{Type: ActionPlay, CardIdx: indices},
				fmt.Sprintf("play hint %s", formatIndices(indices)), true
		}
		if view.CanPass {
			return UIAction{Type: ActionPass}, "pass", true
		}
	}

	return UIAction{}, "", false
}

// AutoActionKey identifies a waiting point so GUI autoplay submits only once.
func AutoActionKey(view TableView, action UIAction) string {
	return fmt.Sprintf("%d|%d|%t|%t|%d|%d|%d|%s|%s|%s|%s|%v|%v",
		view.Phase,
		view.TrickCount,
		view.WaitingForHuman,
		view.CanPass,
		view.DiscardCount,
		len(view.BidChoices),
		len(view.Buttons),
		view.Message,
		action.Type,
		action.BidType,
		action.BidSuit,
		action.CardIdx,
		currentTrickShape(view.CurrentTrick),
	)
}

func autoButtonAction(view TableView) (UIAction, string, bool) {
	for _, button := range view.Buttons {
		if !button.Enabled {
			continue
		}
		actionType := ActionType(button.ID)
		switch actionType {
		case ActionStart, ActionConfirm, ActionQuit, ActionRestart:
			return UIAction{Type: actionType}, "button " + button.ID, true
		}
	}
	return UIAction{}, "", false
}

func autoDiscardIndices(hand []CardView, need int) []int {
	indices := make([]int, len(hand))
	for i := range hand {
		indices[i] = i
	}
	sort.SliceStable(indices, func(i, j int) bool {
		a := hand[indices[i]]
		b := hand[indices[j]]
		if score := discardScore(a) - discardScore(b); score != 0 {
			return score < 0
		}
		return indices[i] < indices[j]
	})
	result := append([]int(nil), indices[:need]...)
	sort.Ints(result)
	return result
}

func discardScore(card CardView) int {
	score := card.RankNum
	if card.Trump {
		score += 10000
	}
	switch card.RankNum {
	case 5:
		score += 500
	case 10, 13:
		score += 1000
	}
	if strings.EqualFold(card.EffectiveSuit, "Joker") || card.SuitNum == 4 {
		score += 20000
	}
	return score
}

func formatIndices(indices []int) string {
	if len(indices) == 0 {
		return "[]"
	}
	parts := make([]string, len(indices))
	for i, idx := range indices {
		parts[i] = fmt.Sprint(idx)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func currentTrickShape(trick map[string][]CardView) string {
	if len(trick) == 0 {
		return ""
	}
	keys := make([]string, 0, len(trick))
	for key := range trick {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", key, len(trick[key])))
	}
	return strings.Join(parts, ",")
}
