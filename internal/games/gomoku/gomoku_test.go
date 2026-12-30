package gomoku

import "testing"

func TestWinner(t *testing.T) {
	var b Board
	for i := 0; i < 5; i++ {
		b.Set(7, 3+i, Black)
	}
	if b.Winner() != Black {
		t.Fatalf("winner = %v, want Black", b.Winner())
	}
	var d Board
	for i := 0; i < 5; i++ {
		d.Set(2+i, 2+i, White)
	}
	if d.Winner() != White {
		t.Fatalf("diagonal winner = %v, want White", d.Winner())
	}
	var none Board
	for i := 0; i < 4; i++ {
		none.Set(0, i, Black)
	}
	none.Set(0, 5, Black)
	if none.Winner() != Empty {
		t.Fatal("four in a row with a gap must not win")
	}
}

func TestBestMoveCompletesFive(t *testing.T) {
	var b Board
	for i := 0; i < 4; i++ {
		b.Set(5, 4+i, White)
	}
	b.Set(0, 0, Black)
	r, c, ok := BestMove(&b, White)
	if !ok {
		t.Fatal("expected a move")
	}
	if r != 5 || (c != 3 && c != 8) {
		t.Fatalf("AI should complete five at (5,3)/(5,8), got (%d,%d)", r, c)
	}
}

func TestBestMoveBlocksOpenFour(t *testing.T) {
	var b Board
	// 玩家黑棋活四 (7,5)-(7,8)，两端 (7,4)/(7,9) 必须堵一个
	for i := 5; i <= 8; i++ {
		b.Set(7, i, Black)
	}
	b.Set(0, 0, White)
	r, c, ok := BestMove(&b, White)
	if !ok {
		t.Fatal("expected a move")
	}
	if !(r == 7 && (c == 4 || c == 9)) {
		t.Fatalf("AI must block at (7,4)/(7,9), got (%d,%d)", r, c)
	}
}

func TestBestMoveEmptyBoardCenter(t *testing.T) {
	var b Board
	r, c, ok := BestMove(&b, White)
	if !ok || r != Size/2 || c != Size/2 {
		t.Fatalf("empty board move = (%d,%d,%v)", r, c, ok)
	}
}

func TestFull(t *testing.T) {
	var b Board
	for i := range b {
		b[i] = Black
	}
	if !b.Full() {
		t.Fatal("board should be full")
	}
}
