package xiangqi

import "testing"

func idx(r, c int) int { return r*Cols + c }

func TestInitialMovesAndRules(t *testing.T) {
	b := NewBoard()
	// 红马在 (9,1)：初始被边相/兵挡？马 (9,1) 可跳 (7,0),(7,2)（腿位 (8,1) 空，相在 8,0/8,2 不在腿位）
	moves := b.LegalMoves(idx(9, 1))
	if len(moves) != 2 {
		t.Fatalf("initial red horse moves = %v", moves)
	}
	// 红炮 (7,1) 沿列向上：可走到 (6,1)? (6,1) 空，但兵在 (6,0),(6,2) 不挡；再往上有黑炮 (2,1) 作为炮架? 中间 (5,1),(4,1),(3,1) 空，不能吃。可直走若干格
	if got := len(b.LegalMoves(idx(7, 1))); got < 5 {
		t.Fatalf("initial red cannon should have several moves, got %d", got)
	}
	// 兵只能向前一步
	pm := b.LegalMoves(idx(6, 0))
	if len(pm) != 1 || pm[0] != idx(5, 0) {
		t.Fatalf("red pawn moves = %v", pm)
	}
}

func TestHorseLegBlocked(t *testing.T) {
	var b Board
	b[idx(5, 4)] = Piece{Red, Horse}
	b[idx(4, 4)] = Piece{Red, Pawn} // 蹩上方马腿
	moves := b.LegalMoves(idx(5, 4))
	for _, to := range moves {
		if to == idx(3, 3) || to == idx(3, 5) {
			t.Fatalf("blocked horse leg should forbid %d", to)
		}
	}
}

func TestCannonCaptureNeedsScreen(t *testing.T) {
	var b Board
	b[idx(5, 0)] = Piece{Red, Cannon}
	b[idx(3, 0)] = Piece{Black, Pawn} // 炮架
	b[idx(1, 0)] = Piece{Black, Rook} // 目标
	b[idx(9, 3)] = Piece{Red, King}
	b[idx(0, 5)] = Piece{Black, King}
	if b.InCheck(Red) {
		t.Fatal("red should not start in check")
	}
	moves := b.LegalMoves(idx(5, 0))
	foundCapture := false
	for _, to := range moves {
		if to == idx(1, 0) {
			foundCapture = true
		}
		if to == idx(3, 0) {
			t.Fatal("cannon cannot capture the screen itself")
		}
	}
	if !foundCapture {
		t.Fatalf("cannon should capture rook over one screen, moves=%v", moves)
	}
}

func TestFlyingGeneralForbidden(t *testing.T) {
	var b Board
	b[idx(9, 4)] = Piece{Red, King}
	b[idx(0, 4)] = Piece{Black, King}
	b[idx(5, 4)] = Piece{Red, Rook}
	// 红车离开第 4 列会让两将照面 → 该走法非法
	for _, to := range b.LegalMoves(idx(5, 4)) {
		if to%Cols != 4 {
			t.Fatalf("rook move %d would expose kings facing", to)
		}
	}
	if !b.InCheck(Red) == false {
		t.Fatal("red should not be in check while rook blocks the file")
	}
}

func TestAIWinsAndCaptures(t *testing.T) {
	// 空盘：黑车无保护、红车可吃；红方 AI 应优先吃车（depth 2）
	var b Board
	b[idx(9, 4)] = Piece{Red, King}
	b[idx(0, 3)] = Piece{Black, King}
	b[idx(5, 0)] = Piece{Red, Rook}
	b[idx(5, 5)] = Piece{Black, Rook}
	// 黑将 (0,3) 与红将 (9,4) 不同列，合法
	mv, ok := b.BestMove(Red, 2)
	if !ok {
		t.Fatal("no move")
	}
	if mv.From != idx(5, 0) || mv.To != idx(5, 5) {
		// 若黑车有保护或吃子导致被将才可例外；这里黑车无保护，应吃掉
		// 允许 AI 选择更强杀着（不存在），否则报错
		t.Fatalf("AI should capture hanging rook, got %+v", mv)
	}
	// 一步杀：黑方将可被红车沿底线/纵线将死场景略；验证 Winner 与 HasResult
	captured := b.Apply(Move{idx(5, 0), idx(5, 5)})
	if captured.Kind != Rook {
		t.Fatalf("captured = %+v", captured)
	}
	b.Undo(Move{idx(5, 0), idx(5, 5)}, captured)
	if b[idx(5, 0)].Kind != Rook || b[idx(5, 5)].Kind != Rook {
		t.Fatal("undo should restore both rook positions")
	}
}

func TestCheckAndResult(t *testing.T) {
	// 红车在第 0 列将军黑将（黑将 (0,4) 不同列？构造同列）：黑将 (0,4)，红车 (9,4)，中间无子 → 飞将检查
	var b Board
	b[idx(0, 4)] = Piece{Black, King}
	b[idx(9, 4)] = Piece{Red, King}
	if !b.InCheck(Black) || !b.InCheck(Red) {
		t.Fatal("facing kings should be check for both")
	}
	// 吃将结束
	var c Board
	c[idx(0, 4)] = Piece{Black, King}
	c[idx(9, 4)] = Piece{Red, King}
	c[idx(5, 4)] = Piece{Red, Rook}
	c.Apply(Move{idx(5, 4), idx(0, 4)})
	if w := c.Winner(); w != Red {
		t.Fatalf("winner = %v, want Red", w)
	}
	if w, done := c.HasResult(Black); !done || w != Red {
		t.Fatalf("HasResult = (%v,%v)", w, done)
	}
}
