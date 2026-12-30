package bubbles

import "testing"

func TestPop(t *testing.T) {
	g := New(11)
	if g.Score != 0 {
		t.Fatalf("score=%d", g.Score)
	}
	for i, c := range g.Cells {
		if c < 1 || c > Colors {
			t.Fatalf("cell %d color %d out of range", i, c)
		}
	}
	before := g.Cells[3]
	if !g.Pop(3) {
		t.Fatal("pop should succeed")
	}
	if g.Score != 1 || g.Pops != 1 {
		t.Fatalf("score=%d pops=%d", g.Score, g.Pops)
	}
	if g.Cells[3] == before {
		t.Fatal("popped bubble should respawn with a different color")
	}
	if g.Pop(-1) || g.Pop(Count) {
		t.Fatal("out-of-range pop must fail")
	}
}
