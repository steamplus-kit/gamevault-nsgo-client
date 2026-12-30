package sudoku

import "testing"

func TestGenerateUniqueAndConsistent(t *testing.T) {
	puzzle, solution := Generate(20261230, 36)
	if !Solved(solution) {
		t.Fatal("solution is not a valid solved grid")
	}
	clues := 0
	for i := 0; i < 81; i++ {
		if puzzle[i] != 0 {
			clues++
			if puzzle[i] != solution[i] {
				t.Fatalf("puzzle clue %d differs from solution", i)
			}
		}
	}
	if clues < 36 {
		t.Fatalf("clues = %d, want >= 36 (unique puzzle may keep extras)", clues)
	}
	if Conflicts(puzzle)[0] || Solved(puzzle) {
		t.Fatal("puzzle should be valid but unsolved")
	}
	probe := puzzle
	if n := countSolutions(&probe, 2); n != 1 {
		t.Fatalf("puzzle must have exactly one solution, got %d", n)
	}
	// 同种子可复现
	p2, s2 := Generate(20261230, 36)
	if p2 != puzzle || s2 != solution {
		t.Fatal("same seed must generate the same puzzle")
	}
	// 不同种子应不同
	p3, _ := Generate(7, 36)
	if p3 == puzzle {
		t.Fatal("different seeds should differ")
	}
}

func TestConflicts(t *testing.T) {
	var g Grid
	g[0] = 5
	g[8] = 5 // 同一行重复
	bad := Conflicts(g)
	if !bad[0] || !bad[8] {
		t.Fatal("row duplicate must be flagged on both cells")
	}
	var ok Grid
	ok[0] = 5
	ok[40] = 5 // (4,4)：不同行/列/宫
	bad = Conflicts(ok)
	if bad[0] || bad[40] {
		t.Fatal("non-conflicting cells flagged")
	}
}
