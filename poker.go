package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
)

const simulationCount = 5000

// Card beschreibt eine Spielkarte. Rank: 2 bis 14 (Ass = 14).
// Suit: "S" (Pik), "H" (Herz), "D" (Karo), "C" (Kreuz).
type Card struct {
	Rank int    `json:"rank"`
	Suit string `json:"suit"`
}

type handRank [6]int

func validCard(c Card) bool {
	if c.Rank < 2 || c.Rank > 14 {
		return false
	}
	switch c.Suit {
	case "S", "H", "D", "C":
		return true
	default:
		return false
	}
}

func cardKey(c Card) string {
	return fmt.Sprintf("%d%s", c.Rank, c.Suit)
}

func validateInput(playerCards, talon []Card, noOfPlayers int) error {
	if len(playerCards) != 2 {
		return errors.New("playerCards must contain exactly two hole cards")
	}
	if len(talon) > 5 {
		return errors.New("talon may contain at most five community cards")
	}
	if noOfPlayers < 2 || noOfPlayers > 10 {
		return errors.New("noOfPlayers must be between 2 and 10")
	}

	seen := make(map[string]bool, 7+2*noOfPlayers)
	for _, c := range append(append([]Card{}, playerCards...), talon...) {
		if !validCard(c) {
			return fmt.Errorf("invalid card: %+v", c)
		}
		key := cardKey(c)
		if seen[key] {
			return fmt.Errorf("duplicate card: %s", key)
		}
		seen[key] = true
	}
	return nil
}

func makeDeck(excluded []Card) []Card {
	used := make(map[string]bool, len(excluded))
	for _, c := range excluded {
		used[cardKey(c)] = true
	}
	deck := make([]Card, 0, 52-len(excluded))
	for _, suit := range []string{"S", "H", "D", "C"} {
		for rank := 2; rank <= 14; rank++ {
			c := Card{Rank: rank, Suit: suit}
			if !used[cardKey(c)] {
				deck = append(deck, c)
			}
		}
	}
	return deck
}

// Variante 1: Eindimensionaler Slice []Card.
// Es werden unbekannte Gegnerkarten und fehlende Community Cards simuliert.
func calcWinProb(playerCards []Card, talon []Card, noOfPlayers int) (float64, error) {
	if err := validateInput(playerCards, talon, noOfPlayers); err != nil {
		return 0, err
	}

	excluded := append(append([]Card{}, playerCards...), talon...)
	deck := makeDeck(excluded)
	needed := 5 - len(talon) + 2*(noOfPlayers-1)
	if needed > len(deck) {
		return 0, errors.New("not enough cards left in the deck")
	}

	rng := rand.New(rand.NewSource(42))
	wins := 0.0
	for sim := 0; sim < simulationCount; sim++ {
		shuffled := append([]Card(nil), deck...)
		rng.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		board := append([]Card(nil), talon...)
		pos := 0
		for len(board) < 5 {
			board = append(board, shuffled[pos])
			pos++
		}

		hero := append(append([]Card{}, playerCards...), board...)
		heroRank := evaluateSeven(hero)
		best := heroRank
		tieCount := 1
		heroIsBest := true

		for p := 1; p < noOfPlayers; p++ {
			opp := []Card{shuffled[pos], shuffled[pos+1]}
			pos += 2
			opp = append(opp, board...)
			r := evaluateSeven(opp)
			cmp := compareRank(r, best)
			if cmp > 0 {
				best = r
				tieCount = 1
				heroIsBest = false
			} else if cmp == 0 {
				tieCount++
			}
		}
		if heroIsBest && compareRank(heroRank, best) == 0 {
			wins += 1.0 / float64(tieCount)
		}
	}
	return wins / float64(simulationCount), nil
}

// Variante 2: Zweidimensionale Datenstruktur [4][13]Card.
// Die Karten werden nach Farben und Rängen in einer Matrix organisiert.
// Die Berechnung verwendet dieselbe Reihenfolge und denselben Zufalls-Seed
// wie Variante 1, damit die Resultate direkt vergleichbar sind.
func calcWinProbMatrix(playerCards []Card, talon []Card, noOfPlayers int) (float64, error) {
	if err := validateInput(playerCards, talon, noOfPlayers); err != nil {
		return 0, err
	}

	var cardMatrix [4][13]Card
	suits := []string{"S", "H", "D", "C"}
	for s, suit := range suits {
		for r := 0; r < 13; r++ {
			cardMatrix[s][r] = Card{Rank: r + 2, Suit: suit}
		}
	}

	used := make(map[string]bool, len(playerCards)+len(talon))
	for _, c := range append(append([]Card{}, playerCards...), talon...) {
		used[cardKey(c)] = true
	}

	deck := make([]Card, 0, 52-len(used))
	for s := range cardMatrix {
		for r := range cardMatrix[s] {
			c := cardMatrix[s][r]
			if !used[cardKey(c)] {
				deck = append(deck, c)
			}
		}
	}

	needed := 5 - len(talon) + 2*(noOfPlayers-1)
	if needed > len(deck) {
		return 0, errors.New("not enough cards left in the deck")
	}

	rng := rand.New(rand.NewSource(42))
	wins := 0.0
	for sim := 0; sim < simulationCount; sim++ {
		shuffled := append([]Card(nil), deck...)
		rng.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		board := append([]Card(nil), talon...)
		pos := 0
		for len(board) < 5 {
			board = append(board, shuffled[pos])
			pos++
		}

		hero := append(append([]Card{}, playerCards...), board...)
		heroRank := evaluateSeven(hero)
		best := heroRank
		tieCount := 1
		heroIsBest := true

		for p := 1; p < noOfPlayers; p++ {
			opp := []Card{shuffled[pos], shuffled[pos+1]}
			pos += 2
			opp = append(opp, board...)
			r := evaluateSeven(opp)
			cmp := compareRank(r, best)
			if cmp > 0 {
				best = r
				tieCount = 1
				heroIsBest = false
			} else if cmp == 0 {
				tieCount++
			}
		}
		if heroIsBest && compareRank(heroRank, best) == 0 {
			wins += 1.0 / float64(tieCount)
		}
	}
	return wins / float64(simulationCount), nil
}

func compareRank(a, b handRank) int {
	for i := range a {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}

func evaluateSeven(cards []Card) handRank {
	best := handRank{}
	first := true
	for a := 0; a < 3; a++ {
		for b := a + 1; b < 4; b++ {
			for c := b + 1; c < 5; c++ {
				for d := c + 1; d < 6; d++ {
					for e := d + 1; e < 7; e++ {
						r := evaluateFive([]Card{cards[a], cards[b], cards[c], cards[d], cards[e]})
						if first || compareRank(r, best) > 0 {
							best = r
							first = false
						}
					}
				}
			}
		}
	}
	return best
}

func evaluateFive(cards []Card) handRank {
	ranks := make([]int, 5)
	counts := make(map[int]int)
	flush := true
	for i, c := range cards {
		ranks[i] = c.Rank
		counts[c.Rank]++
		if c.Suit != cards[0].Suit {
			flush = false
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ranks)))

	unique := make([]int, 0, 5)
	for _, r := range ranks {
		if len(unique) == 0 || unique[len(unique)-1] != r {
			unique = append(unique, r)
		}
	}
	straightHigh := 0
	if len(unique) == 5 {
		if unique[0]-unique[4] == 4 {
			straightHigh = unique[0]
		} else if unique[0] == 14 && unique[1] == 5 && unique[2] == 4 && unique[3] == 3 && unique[4] == 2 {
			straightHigh = 5
		}
	}

	type group struct{ rank, count int }
	groups := make([]group, 0, len(counts))
	for rank, count := range counts {
		groups = append(groups, group{rank, count})
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].count != groups[j].count {
			return groups[i].count > groups[j].count
		}
		return groups[i].rank > groups[j].rank
	})

	var result handRank
	switch {
	case flush && straightHigh > 0:
		result[0], result[1] = 8, straightHigh
	case groups[0].count == 4:
		result[0], result[1], result[2] = 7, groups[0].rank, groups[1].rank
	case groups[0].count == 3 && groups[1].count == 2:
		result[0], result[1], result[2] = 6, groups[0].rank, groups[1].rank
	case flush:
		result[0] = 5
		copy(result[1:], ranks)
	case straightHigh > 0:
		result[0], result[1] = 4, straightHigh
	case groups[0].count == 3:
		result[0], result[1] = 3, groups[0].rank
		k := 2
		for _, g := range groups[1:] {
			result[k] = g.rank
			k++
		}
	case groups[0].count == 2 && groups[1].count == 2:
		result[0], result[1], result[2], result[3] = 2, groups[0].rank, groups[1].rank, groups[2].rank
	case groups[0].count == 2:
		result[0], result[1] = 1, groups[0].rank
		k := 2
		for _, g := range groups[1:] {
			result[k] = g.rank
			k++
		}
	default:
		result[0] = 0
		copy(result[1:], ranks)
	}
	return result
}
