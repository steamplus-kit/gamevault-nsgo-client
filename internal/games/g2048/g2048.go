// Package g2048 实现 2048 的纯逻辑（确定性随机，便于单测与复现）。
package g2048

import "github.com/nsgo-dev/nsgo-game/pkg/random"

// Dir 是滑动方向。
type Dir int

const (
	Up Dir = iota
	Right
	Down
	Left
)

// Game 是一局 2048。
type Game struct {
	Cells [16]int
	Score int
	Rng   *random.Stream
}

// New 开始新的一局（开局生成两个方块）。
func New(seed uint64) *Game {
	g := &Game{Rng: random.New(seed)}
	g.Spawn()
	g.Spawn()
	return g
}

// Spawn 在随机空格生成 2（90%）或 4（10%）；没有空格返回 false。
func (g *Game) Spawn() bool {
	empty := make([]int, 0, 16)
	for i, v := range g.Cells {
		if v == 0 {
			empty = append(empty, i)
		}
	}
	if len(empty) == 0 {
		return false
	}
	idx := empty[g.Rng.Intn(len(empty))]
	if g.Rng.Intn(10) == 0 {
		g.Cells[idx] = 4
	} else {
		g.Cells[idx] = 2
	}
	return true
}

// lines 返回四个方向上的 4 条线（每条线按「靠近滑动目标」的顺序排列）。
func lines(dir Dir) [4][4]int {
	var out [4][4]int
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			switch dir {
			case Left:
				out[i][j] = i*4 + j
			case Right:
				out[i][j] = i*4 + (3 - j)
			case Up:
				out[i][j] = j*4 + i
			case Down:
				out[i][j] = (3-j)*4 + i
			}
		}
	}
	return out
}

// Slide 只做方向滑动与合并（不生成新方块），返回是否发生变化。
func (g *Game) Slide(dir Dir) bool {
	moved := false
	for _, line := range lines(dir) {
		vals := make([]int, 0, 4)
		for _, idx := range line {
			if g.Cells[idx] != 0 {
				vals = append(vals, g.Cells[idx])
			}
		}
		merged := make([]int, 0, 4)
		for i := 0; i < len(vals); i++ {
			if i+1 < len(vals) && vals[i] == vals[i+1] {
				v := vals[i] * 2
				merged = append(merged, v)
				g.Score += v
				i++
				continue
			}
			merged = append(merged, vals[i])
		}
		for j := 0; j < 4; j++ {
			v := 0
			if j < len(merged) {
				v = merged[j]
			}
			if g.Cells[line[j]] != v {
				moved = true
				g.Cells[line[j]] = v
			}
		}
	}
	return moved
}

// Move 执行一次移动：发生滑动后生成新方块。返回是否有效移动。
func (g *Game) Move(dir Dir) bool {
	if !g.Slide(dir) {
		return false
	}
	g.Spawn()
	return true
}

// Won 是否已合成 2048。
func (g *Game) Won() bool {
	for _, v := range g.Cells {
		if v >= 2048 {
			return true
		}
	}
	return false
}

// CanMove 是否还存在任一方向的有效移动。
func (g *Game) CanMove() bool {
	for _, d := range []Dir{Up, Right, Down, Left} {
		cp := *g
		if cp.Slide(d) {
			return true
		}
	}
	return false
}

// Over 是否已无路可走。
func (g *Game) Over() bool { return !g.CanMove() }
