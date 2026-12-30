// Package xiangqi 实现中国象棋（9×10）的完整走子规则、将军判定与 alpha-beta AI。
package xiangqi

import "math"

const (
	Cols = 9
	Rows = 10
)

// Color 是阵营：红方在下（玩家），黑方在上（电脑）。
type Color uint8

const (
	Red Color = iota + 1
	Black
)

func (c Color) Other() Color {
	if c == Red {
		return Black
	}
	return Red
}

// Kind 是棋子种类。
type Kind uint8

const (
	King Kind = iota + 1
	Advisor
	Elephant
	Horse
	Rook
	Cannon
	Pawn
)

// Piece 是一枚棋子（0 表示空）。
type Piece struct {
	Color Color
	Kind  Kind
}

// Board 是 10 行 × 9 列的行优先棋盘。
type Board [Rows * Cols]Piece

// Move 是 from→to 的一步。
type Move struct{ From, To int }

// NewBoard 返回开局盘面。
func NewBoard() *Board {
	b := &Board{}
	back := []Kind{Rook, Horse, Elephant, Advisor, King, Advisor, Elephant, Horse, Rook}
	for c, k := range back {
		b[c] = Piece{Black, k}
		b[9*Cols+c] = Piece{Red, k}
	}
	b[2*Cols+1] = Piece{Black, Cannon}
	b[2*Cols+7] = Piece{Black, Cannon}
	b[7*Cols+1] = Piece{Red, Cannon}
	b[7*Cols+7] = Piece{Red, Cannon}
	for _, c := range []int{0, 2, 4, 6, 8} {
		b[3*Cols+c] = Piece{Black, Pawn}
		b[6*Cols+c] = Piece{Red, Pawn}
	}
	return b
}

// At 读取 (r,c)。
func (b *Board) At(r, c int) Piece {
	if r < 0 || r >= Rows || c < 0 || c >= Cols {
		return Piece{}
	}
	return b[r*Cols+c]
}

func (b *Board) set(idx int, p Piece) { b[idx] = p }

func inPalace(color Color, r, c int) bool {
	if c < 3 || c > 5 {
		return false
	}
	if color == Red {
		return r >= 7 && r <= 9
	}
	return r >= 0 && r <= 2
}

func (b *Board) findKing(color Color) int {
	for i, p := range b {
		if p.Color == color && p.Kind == King {
			return i
		}
	}
	return -1
}

// countBetween 返回同一行/列两点之间（不含端点）的棋子数。
func (b *Board) countBetween(a, c int) int {
	ar, ac := a/Cols, a%Cols
	cr, cc := c/Cols, c%Cols
	n := 0
	switch {
	case ar == cr:
		step := 1
		if cc < ac {
			step = -1
		}
		for x := ac + step; x != cc; x += step {
			if b[ar*Cols+x] != (Piece{}) {
				n++
			}
		}
	case ac == cc:
		step := 1
		if cr < ar {
			step = -1
		}
		for y := ar + step; y != cr; y += step {
			if b[y*Cols+ac] != (Piece{}) {
				n++
			}
		}
	default:
		return 99
	}
	return n
}

// kingsFace 判断两将是否在同列且中间无子（飞将非法局面）。
func (b *Board) kingsFace() bool {
	rk, bk := b.findKing(Red), b.findKing(Black)
	if rk < 0 || bk < 0 {
		return false
	}
	if rk%Cols != bk%Cols {
		return false
	}
	return b.countBetween(rk, bk) == 0
}

// pseudoMoves 生成伪合法走子（不检查走后己方被将军）。
func (b *Board) pseudoMoves(from int) []int {
	p := b[from]
	if p.Color == 0 {
		return nil
	}
	r, c := from/Cols, from%Cols
	out := make([]int, 0, 16)
	add := func(rr, cc int) bool {
		if rr < 0 || rr >= Rows || cc < 0 || cc >= Cols {
			return false
		}
		dst := b[rr*Cols+cc]
		if dst.Color == p.Color {
			return false
		}
		out = append(out, rr*Cols+cc)
		return dst.Color == 0
	}
	switch p.Kind {
	case King:
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			rr, cc := r+d[0], c+d[1]
			if inPalace(p.Color, rr, cc) {
				add(rr, cc)
			}
		}
		// 飞将：对脸且中间无子时可直取对方将
		other := p.Color.Other()
		if ok := b.findKing(other); ok >= 0 && ok%Cols == c {
			if b.countBetween(from, ok) == 0 {
				out = append(out, ok)
			}
		}
	case Advisor:
		for _, d := range [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			rr, cc := r+d[0], c+d[1]
			if inPalace(p.Color, rr, cc) {
				add(rr, cc)
			}
		}
	case Elephant:
		for _, d := range [][2]int{{2, 2}, {2, -2}, {-2, 2}, {-2, -2}} {
			rr, cc := r+d[0], c+d[1]
			if rr < 0 || rr >= Rows || cc < 0 || cc >= Cols {
				continue
			}
			// 象不过河
			if p.Color == Red && rr < 5 {
				continue
			}
			if p.Color == Black && rr > 4 {
				continue
			}
			if b[(r+d[0]/2)*Cols+(c+d[1]/2)] != (Piece{}) {
				continue // 塞象眼
			}
			add(rr, cc)
		}
	case Horse:
		for _, d := range [][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}} {
			rr, cc := r+d[0], c+d[1]
			// 蹩马腿：先走一步正交
			var legR, legC int
			if d[0] == 2 || d[0] == -2 {
				legR, legC = r+d[0]/2, c
			} else {
				legR, legC = r, c+d[1]/2
			}
			if legR < 0 || legR >= Rows || legC < 0 || legC >= Cols || b[legR*Cols+legC] != (Piece{}) {
				continue
			}
			add(rr, cc)
		}
	case Rook:
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			rr, cc := r+d[0], c+d[1]
			for rr >= 0 && rr < Rows && cc >= 0 && cc < Cols {
				if b[rr*Cols+cc].Color == p.Color {
					break
				}
				out = append(out, rr*Cols+cc)
				if b[rr*Cols+cc].Color != 0 {
					break
				}
				rr += d[0]
				cc += d[1]
			}
		}
	case Cannon:
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			rr, cc := r+d[0], c+d[1]
			jumped := false
			for rr >= 0 && rr < Rows && cc >= 0 && cc < Cols {
				target := b[rr*Cols+cc]
				if !jumped {
					if target.Color == 0 {
						out = append(out, rr*Cols+cc)
					} else {
						jumped = true
					}
				} else if target.Color != 0 {
					if target.Color != p.Color {
						out = append(out, rr*Cols+cc)
					}
					break
				}
				rr += d[0]
				cc += d[1]
			}
		}
	case Pawn:
		// 红向上（row-1），黑向下（row+1）
		dir := -1
		crossed := r <= 4
		if p.Color == Black {
			dir = 1
			crossed = r >= 5
		}
		add(r+dir, c)
		if crossed {
			add(r, c-1)
			add(r, c+1)
		}
	}
	return out
}

// InCheck 判断 color 是否被将军（将缺失也视为被将）。
func (b *Board) InCheck(color Color) bool {
	k := b.findKing(color)
	if k < 0 {
		return true
	}
	if b.kingsFace() {
		return true
	}
	other := color.Other()
	for i, p := range b {
		if p.Color != other {
			continue
		}
		for _, to := range b.pseudoMoves(i) {
			if to == k {
				return true
			}
		}
	}
	return false
}

// LegalMoves 返回 from 处的真合法走子（走后己方不被将军）。
func (b *Board) LegalMoves(from int) []int {
	p := b[from]
	if p.Color == 0 {
		return nil
	}
	out := make([]int, 0, 16)
	for _, to := range b.pseudoMoves(from) {
		saved := b[to]
		b[to] = p
		b[from] = Piece{}
		ok := !b.InCheck(p.Color)
		b[from] = p
		b[to] = saved
		if ok {
			out = append(out, to)
		}
	}
	return out
}

// AllLegalMoves 返回 color 的全部合法走子。
func (b *Board) AllLegalMoves(color Color) []Move {
	out := make([]Move, 0, 48)
	for i, p := range b {
		if p.Color != color {
			continue
		}
		for _, to := range b.LegalMoves(i) {
			out = append(out, Move{From: i, To: to})
		}
	}
	return out
}

// Apply 执行走子并返回被吃棋子（用于悔棋还原）。
func (b *Board) Apply(m Move) Piece {
	captured := b[m.To]
	b[m.To] = b[m.From]
	b[m.From] = Piece{}
	return captured
}

// Undo 还原一步。
func (b *Board) Undo(m Move, captured Piece) {
	moved := b[m.To]
	b[m.To] = captured
	b[m.From] = moved
}

// Winner 返回胜方（对方将已被吃）；没有则返回 0。
func (b *Board) Winner() Color {
	if b.findKing(Red) < 0 {
		return Black
	}
	if b.findKing(Black) < 0 {
		return Red
	}
	return 0
}

// HasResult 判断对局是否结束（将被吃，或轮到 turn 无合法走子）。
func (b *Board) HasResult(turn Color) (Color, bool) {
	if w := b.Winner(); w != 0 {
		return w, true
	}
	if len(b.AllLegalMoves(turn)) == 0 {
		return turn.Other(), true
	}
	return 0, false
}

var pieceValue = map[Kind]int{
	King: 100000, Rook: 900, Cannon: 450, Horse: 400, Elephant: 200, Advisor: 200, Pawn: 100,
}

// evaluate 返回从 side 视角的静态评估（子力 + 兵过河奖励）。
func (b *Board) evaluate(side Color) int {
	score := 0
	for i, p := range b {
		if p.Color == 0 {
			continue
		}
		v := pieceValue[p.Kind]
		r := i / Cols
		if p.Kind == Pawn {
			if p.Color == Red && r <= 4 {
				v += 30
			}
			if p.Color == Black && r >= 5 {
				v += 30
			}
		}
		if p.Color == side {
			score += v
		} else {
			score -= v
		}
	}
	return score
}

const mateScore = 900000

func (b *Board) negamax(side Color, depth, alpha, beta int) int {
	if b.findKing(side) < 0 {
		return -mateScore - depth
	}
	if depth == 0 {
		return b.evaluate(side)
	}
	moves := b.AllLegalMoves(side)
	if len(moves) == 0 {
		return -mateScore - depth
	}
	// 吃子优先排序，提高 alpha-beta 剪枝效率
	for i := 1; i < len(moves); i++ {
		best := moves[i]
		bestCap := 0
		if c := b[best.To]; c.Color != 0 {
			bestCap = pieceValue[c.Kind]
		}
		j := i - 1
		for j >= 0 {
			capJ := 0
			if c := b[moves[j].To]; c.Color != 0 {
				capJ = pieceValue[c.Kind]
			}
			if capJ >= bestCap {
				break
			}
			moves[j+1] = moves[j]
			j--
		}
		moves[j+1] = best
	}
	bestScore := -math.MaxInt32
	other := side.Other()
	for _, m := range moves {
		captured := b.Apply(m)
		v := -b.negamax(other, depth-1, -beta, -alpha)
		b.Undo(m, captured)
		if v > bestScore {
			bestScore = v
		}
		if v > alpha {
			alpha = v
		}
		if alpha >= beta {
			break
		}
	}
	return bestScore
}

// BestMove 返回 color 的最佳走子（alpha-beta 搜索 depth 层，吃子优先）。
func (b *Board) BestMove(color Color, depth int) (Move, bool) {
	if depth < 1 {
		depth = 1
	}
	moves := b.AllLegalMoves(color)
	if len(moves) == 0 {
		return Move{}, false
	}
	// 吃子优先
	for i := 1; i < len(moves); i++ {
		best := moves[i]
		bc := 0
		if c := b[best.To]; c.Color != 0 {
			bc = pieceValue[c.Kind]
		}
		j := i - 1
		for j >= 0 {
			cj := 0
			if c := b[moves[j].To]; c.Color != 0 {
				cj = pieceValue[c.Kind]
			}
			if cj >= bc {
				break
			}
			moves[j+1] = moves[j]
			j--
		}
		moves[j+1] = best
	}
	bestScore := -math.MaxInt32
	var bestMove Move
	other := color.Other()
	alpha, beta := -math.MaxInt32+1, math.MaxInt32-1
	for _, m := range moves {
		captured := b.Apply(m)
		v := -b.negamax(other, depth-1, -beta, -alpha)
		b.Undo(m, captured)
		if v > bestScore {
			bestScore = v
			bestMove = m
		}
		if v > alpha {
			alpha = v
		}
	}
	return bestMove, true
}
