package g2048

import (
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

func newStream(seed uint64) *random.Stream { return random.New(seed) }

func TestSlideMerge(t *testing.T) {
	g := &Game{Rng: newStream(1)}
	g.Cells = [16]int{
		2, 2, 4, 4,
		0, 0, 0, 0,
		2, 0, 2, 0,
		4, 4, 4, 4,
	}
	if !g.Slide(Left) {
		t.Fatal("expected move")
	}
	want := [16]int{
		4, 8, 0, 0,
		0, 0, 0, 0,
		4, 0, 0, 0,
		8, 8, 0, 0,
	}
	if g.Cells != want {
		t.Fatalf("cells = %v, want %v", g.Cells, want)
	}
	if g.Score != 4+8+4+8+8 {
		t.Fatalf("score = %d, want 32", g.Score)
	}
	// 已经靠左且无可合并时不应发生变化
	still := &Game{Rng: newStream(9)}
	still.Cells = [16]int{2, 4, 8, 16}
	if still.Slide(Left) {
		t.Fatal("already-left board with no merges should be a no-op")
	}
}

func TestSlideRightAndDown(t *testing.T) {
	g := &Game{Rng: newStream(2)}
	g.Cells = [16]int{
		2, 2, 0, 0,
		0, 0, 0, 0,
		1, 0, 0, 0,
		0, 0, 0, 0,
	}
	g.Slide(Right)
	if g.Cells[0] != 0 || g.Cells[1] != 0 || g.Cells[2] != 0 || g.Cells[3] != 4 {
		t.Fatalf("right slide: %v", g.Cells[:4])
	}
	g2 := &Game{Rng: newStream(3)}
	g2.Cells = [16]int{
		2, 0, 0, 0,
		2, 0, 0, 0,
		0, 0, 0, 0,
		0, 0, 0, 0,
	}
	g2.Slide(Down)
	if g2.Cells[12] != 4 || g2.Cells[0] != 0 || g2.Cells[4] != 0 {
		t.Fatalf("down slide: %v", g2.Cells)
	}
}

func TestMoveSpawnsAndGameOver(t *testing.T) {
	g := New(42)
	n := 0
	for _, v := range g.Cells {
		if v != 0 {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("new game should have 2 tiles, got %d", n)
	}
	if !g.Move(Left) && !g.Move(Right) && !g.Move(Up) && !g.Move(Down) {
		t.Fatal("fresh board should allow a move")
	}
	full := &Game{Rng: newStream(7)}
	full.Cells = [16]int{
		2, 4, 2, 4,
		4, 2, 4, 2,
		2, 4, 2, 4,
		4, 2, 4, 2,
	}
	if !full.Over() {
		t.Fatal("checkerboard with no merges must be over")
	}
	almost := &Game{Rng: newStream(8)}
	almost.Cells = [16]int{
		2, 4, 2, 4,
		4, 2, 4, 2,
		2, 4, 2, 4,
		4, 2, 4, 4,
	}
	if almost.Over() {
		t.Fatal("last row has a mergeable pair")
	}
}
