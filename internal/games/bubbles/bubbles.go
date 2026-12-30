// Package bubbles 实现「解压泡泡」的纯逻辑：点爆一个泡泡即得分并刷新颜色。
package bubbles

import "github.com/nsgo-dev/nsgo-game/pkg/random"

const (
	Rows   = 6
	Cols   = 5
	Count  = Rows * Cols
	Colors = 5
)

// Game 是一局解压泡泡。
type Game struct {
	Cells [Count]int // 1..Colors
	Score int
	Pops  int
	Rng   *random.Stream
}

// New 创建棋盘（每格随机颜色）。
func New(seed uint64) *Game {
	g := &Game{Rng: random.New(seed)}
	for i := range g.Cells {
		g.Cells[i] = 1 + g.Rng.Intn(Colors)
	}
	return g
}

// Pop 点爆第 idx 个泡泡：得分 +1，并换一个不同的新颜色。
func (g *Game) Pop(idx int) bool {
	if idx < 0 || idx >= Count {
		return false
	}
	g.Score++
	g.Pops++
	old := g.Cells[idx]
	for i := 0; i < 8; i++ {
		c := 1 + g.Rng.Intn(Colors)
		if c != old {
			g.Cells[idx] = c
			break
		}
	}
	return true
}
