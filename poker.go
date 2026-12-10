package main

import "errors"

// Player represents a Texas Hold'em player.
type Player struct {
	Name       string
	Bet        int
	Folded     bool
	TotalChips int
}

// Pot represents a poker pot.
type Pot struct {
	Amount  int
	Players []string
}

// Variante 1: Without a two-dimensional array.
// All players are stored in one slice.
//
// calcMinPot calculates the minimum bet
// among all active players.
func calcMinPot(players []Player) (int, error) {
	if len(players) == 0 {
		return 0, errors.New("no players available")
	}

	minPot := -1

	for _, player := range players {
		if player.Bet < 0 {
			return 0, errors.New("negative bet is not allowed")
		}

		if player.Folded {
			continue
		}

		if minPot == -1 || player.Bet < minPot {
			minPot = player.Bet
		}
	}

	if minPot == -1 {
		return 0, errors.New("no active players")
	}

	return minPot, nil
}

// Variante 2: With a two-dimensional array.
// Each row represents a group of players.
//
// calcMinPotMatrix calculates the minimum bet
// among all active players in the matrix.
func calcMinPotMatrix(players [][]Player) (int, error) {
	if len(players) == 0 {
		return 0, errors.New("no players available")
	}

	minPot := -1

	for _, group := range players {
		for _, player := range group {
			if player.Bet < 0 {
				return 0, errors.New("negative bet is not allowed")
			}

			if player.Folded {
				continue
			}

			if minPot == -1 || player.Bet < minPot {
				minPot = player.Bet
			}
		}
	}

	if minPot == -1 {
		return 0, errors.New("no active players")
	}

	return minPot, nil
}
