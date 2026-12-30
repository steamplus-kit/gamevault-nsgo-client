// Package gomoku 实现 15 路五子棋的纯逻辑与启发式 AI。
package gomoku

// Size 是棋盘边长（15 路）。
const Size = 15

// Stone 是棋子颜色。
type Stone uint8

const (
	Empty Stone = iota
	Black       // 玩家
	White       // 电脑
)

// Board 是战果棋盘（行优先）。
type Board [Size * Size]Stone

// At 读取 (r,c)。
func (b *Board) At(r, c int) Stone {
	if r < 0 || r >= Size || c < 0 || c >= Size {
		return Empty
	}
	return b[r*Size+c]
}

// Set 落子。
func (b *Board) Set(r, c int, s Stone) { b[r*Size+c] = s }

// Full 棋盘是否已满。
func (b *Board) Full() bool {
	for _, s := range b {
		if s == Empty {
			return false
		}
	}
	return true
}

// Winner 返回连成五子（及以上）的一方；没有则 Empty。
func (b *Board) Winner() Stone {
	dirs := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			s := b.At(r, c)
			if s == Empty {
				continue
			}
			for _, d := range dirs {
				n := 1
				for k := 1; k < 5; k++ {
					rr, cc := r+d[0]*k, c+d[1]*k
					if rr < 0 || rr >= Size || cc < 0 || cc >= Size || b.At(rr, cc) != s {
						break
					}
					n++
				}
				if n >= 5 {
					return s
				}
			}
		}
	}
	return Empty
}

// pointScore 评估在 (r,c) 落 s 子后，该点沿四个方向的进攻价值。
func pointScore(b *Board, r, c int, s Stone) int {
	dirs := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	total := 0
	for _, d := range dirs {
		count := 1
		open := 0
		for _, sign := range []int{-1, 1} {
			for k := 1; k < 5; k++ {
				rr, cc := r+d[0]*k*sign, c+d[1]*k*sign
				if rr < 0 || rr >= Size || cc < 0 || cc >= Size {
					break
				}
				v := b.At(rr, cc)
				if v == s {
					count++
					continue
				}
				if v == Empty {
					open++
				}
				break
			}
		}
		switch {
		case count >= 5:
			return 1_000_000
		case count == 4 && open >= 2:
			total += 100_000
		case count == 4:
			total += 10_000
		case count == 3 && open >= 2:
			total += 8_000
		case count == 3:
			total += 800
		case count == 2 && open >= 2:
			total += 400
		case count == 2:
			total += 50
		default:
			total += count
		}
	}
	return total
}

// BestMove 返回电脑（ai）的下一步；棋盘为空时下天元。没有可下位置时 ok=false。
func BestMove(b *Board, ai Stone) (r, c int, ok bool) {
	empty := true
	for _, s := range b {
		if s != Empty {
			empty = false
			break
		}
	}
	if empty {
		return Size / 2, Size / 2, true
	}
	human := Black
	if ai == Black {
		human = White
	}
	best := -1
	bestR, bestC := 0, 0
	center := Size / 2
	for cr := 0; cr < Size; cr++ {
		for cc := 0; cc < Size; cc++ {
			if b.At(cr, cc) != Empty {
				continue
			}
			// 只考虑已有棋子附近 2 格内的候选点，兼顾棋力与速度。
			near := false
			for dr := -2; dr <= 2 && !near; dr++ {
				for dc := -2; dc <= 2; dc++ {
					if b.At(cr+dr, cc+dc) != Empty {
						near = true
						break
					}
				}
			}
			if !near {
				continue
			}
			// 进攻（自己成五/活四）略优先于防守，但对手活四/成五必须堵。
			score := pointScore(b, cr, cc, ai)*11 + pointScore(b, cr, cc, human)*10
			// 中心偏好做稳定 tie-break
			score += 20 - (abs(cr-center) + abs(cc-center))
			if score > best {
				best = score
				bestR, bestC = cr, cc
			}
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return bestR, bestC, true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
