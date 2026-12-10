package main

import "testing"

// Variante 1: Ohne zweidimensionales Array

func TestCalcMinPot(t *testing.T) {
	players := []Player{
		{Name: "Player 1", Bet: 100},
		{Name: "Player 2", Bet: 50},
		{Name: "Player 3", Bet: 200},
	}

	result, err := calcMinPot(players)

	if err != nil {
		t.Fatal(err)
	}

	if result != 50 {
		t.Errorf("Expected 50, got %d", result)
	}
}

func TestCalcMinPotWithFoldedPlayer(t *testing.T) {
	players := []Player{
		{Name: "Player 1", Bet: 100},
		{Name: "Player 2", Bet: 10, Folded: true},
		{Name: "Player 3", Bet: 50},
	}

	result, err := calcMinPot(players)

	if err != nil {
		t.Fatal(err)
	}

	if result != 50 {
		t.Errorf("Expected 50, got %d", result)
	}
}

func TestCalcMinPotEmptyPlayers(t *testing.T) {
	_, err := calcMinPot([]Player{})

	if err == nil {
		t.Error("Expected an error for empty players")
	}
}

func TestCalcMinPotNegativeBet(t *testing.T) {
	players := []Player{
		{Name: "Player 1", Bet: -10},
	}

	_, err := calcMinPot(players)

	if err == nil {
		t.Error("Expected an error for negative bet")
	}
}

// Variante 2: Mit zweidimensionalem Array

func TestCalcMinPotMatrix(t *testing.T) {
	players := [][]Player{
		{
			{Name: "Player 1", Bet: 100},
			{Name: "Player 2", Bet: 50},
		},
		{
			{Name: "Player 3", Bet: 200},
			{Name: "Player 4", Bet: 75},
		},
	}

	result, err := calcMinPotMatrix(players)

	if err != nil {
		t.Fatal(err)
	}

	if result != 50 {
		t.Errorf("Expected 50, got %d", result)
	}
}

func TestCalcMinPotMatrixEmpty(t *testing.T) {
	_, err := calcMinPotMatrix([][]Player{})

	if err == nil {
		t.Error("Expected an error for empty matrix")
	}
}

// Benchmark Variante 1: Ohne zweidimensionales Array

func BenchmarkCalcMinPot(b *testing.B) {
	players := []Player{
		{Name: "Player 1", Bet: 100},
		{Name: "Player 2", Bet: 50},
		{Name: "Player 3", Bet: 200},
		{Name: "Player 4", Bet: 75},
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = calcMinPot(players)
	}
}

// Benchmark Variante 2: Mit zweidimensionalem Array

func BenchmarkCalcMinPotMatrix(b *testing.B) {
	players := [][]Player{
		{
			{Name: "Player 1", Bet: 100},
			{Name: "Player 2", Bet: 50},
		},
		{
			{Name: "Player 3", Bet: 200},
			{Name: "Player 4", Bet: 75},
		},
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = calcMinPotMatrix(players)
	}
}
