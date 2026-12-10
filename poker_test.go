package main

import (
	"math"
	"testing"
)

func testHeroCards() []Card {
	return []Card{{Rank: 14, Suit: "S"}, {Rank: 14, Suit: "H"}}
}

func TestCalcWinProbRange(t *testing.T) {
	got, err := calcWinProb(testHeroCards(), nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got < 0 || got > 1 {
		t.Fatalf("probability must be between 0 and 1, got %f", got)
	}
}

func TestCalcWinProbMatrixRange(t *testing.T) {
	got, err := calcWinProbMatrix(testHeroCards(), nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got < 0 || got > 1 {
		t.Fatalf("probability must be between 0 and 1, got %f", got)
	}
}

func TestBothVariantsSameResult(t *testing.T) {
	a, err := calcWinProb(testHeroCards(), nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := calcWinProbMatrix(testHeroCards(), nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(a-b) > 1e-12 {
		t.Fatalf("variants differ: 1D=%f, 2D=%f", a, b)
	}
}

func TestInvalidPlayerCount(t *testing.T) {
	if _, err := calcWinProb(testHeroCards(), nil, 1); err == nil {
		t.Fatal("expected an error for one player")
	}
}

func TestInvalidPlayerCards(t *testing.T) {
	if _, err := calcWinProb([]Card{{Rank: 14, Suit: "S"}}, nil, 2); err == nil {
		t.Fatal("expected an error when the hero does not have two cards")
	}
}

func TestDuplicateCardsRejected(t *testing.T) {
	cards := []Card{{Rank: 14, Suit: "S"}, {Rank: 14, Suit: "S"}}
	if _, err := calcWinProb(cards, nil, 2); err == nil {
		t.Fatal("expected duplicate cards to be rejected")
	}
}

func TestStraightFlushRanking(t *testing.T) {
	cards := []Card{
		{Rank: 9, Suit: "S"}, {Rank: 10, Suit: "S"}, {Rank: 11, Suit: "S"},
		{Rank: 12, Suit: "S"}, {Rank: 13, Suit: "S"}, {Rank: 2, Suit: "H"},
		{Rank: 3, Suit: "D"},
	}
	got := evaluateSeven(cards)
	if got[0] != 8 || got[1] != 13 {
		t.Fatalf("expected king-high straight flush, got %v", got)
	}
}

func TestWheelStraight(t *testing.T) {
	cards := []Card{
		{Rank: 14, Suit: "S"}, {Rank: 2, Suit: "H"}, {Rank: 3, Suit: "D"},
		{Rank: 4, Suit: "C"}, {Rank: 5, Suit: "S"}, {Rank: 9, Suit: "H"},
		{Rank: 11, Suit: "D"},
	}
	got := evaluateSeven(cards)
	if got[0] != 4 || got[1] != 5 {
		t.Fatalf("expected five-high straight, got %v", got)
	}
}

func BenchmarkCalcWinProb(b *testing.B) {
	cards := testHeroCards()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calcWinProb(cards, nil, 4)
	}
}

func BenchmarkCalcWinProbMatrix(b *testing.B) {
	cards := testHeroCards()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calcWinProbMatrix(cards, nil, 4)
	}
}
