package main

import "testing"

func TestSolve1(t *testing.T) {
	input := []string{"L68", "L30", "R48", "L5", "R3060", "L555", "L1", "L99", "R14", "L82"}
	expected := 3
	solution, err := solve1(input)
	if err != nil {
		t.Error(err)
	}
	if expected != solution {
		t.Errorf("Expected %v found %v", expected, solution)
	}
}

func TestSolve2_1_number(t *testing.T) {
	input := []string{"L250"}
	expected := 3
	solution, err := solve2(input)
	if err != nil {
		t.Error(err)
	}
	if expected != solution {
		t.Errorf("Expected %v found %v", expected, solution)
	}
}

func TestSolve2(t *testing.T) {
	input := []string{"L68", "L30", "R48", "L5", "R60", "L55", "L1", "L99", "R14", "L82"}
	expected := 6
	solution, err := solve2(input)
	if err != nil {
		t.Error(err)
	}
	if expected != solution {
		t.Errorf("Expected %v found %v", expected, solution)
	}
}
