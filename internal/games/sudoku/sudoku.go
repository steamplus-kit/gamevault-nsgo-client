// Package sudoku 实现数独生成（唯一解）与冲突检测的纯逻辑。
package sudoku

import "github.com/nsgo-dev/nsgo-game/pkg/random"

// Grid 是 9x9 盘面，0 表示空格。
type Grid [81]int

// Copy 返回副本。
func (g Grid) Copy() Grid { return g }

func (g *Grid) ok(idx, v int) bool {
	r, c := idx/9, idx%9
	for i := 0; i < 9; i++ {
		if g[r*9+i] == v || g[i*9+c] == v {
			return false
		}
	}
	br, bc := (r/3)*3, (c/3)*3
	for dr := 0; dr < 3; dr++ {
		for dc := 0; dc < 3; dc++ {
			if g[(br+dr)*9+bc+dc] == v {
				return false
			}
		}
	}
	return true
}

// countSolutions 统计解的个数（最多数到 limit，用于唯一性判定）。
func countSolutions(g *Grid, limit int) int {
	best := -1
	for i := 0; i < 81; i++ {
		if g[i] != 0 {
			continue
		}
		if best < 0 {
			best = i
		}
	}
	if best < 0 {
		return 1
	}
	count := 0
	for v := 1; v <= 9; v++ {
		if !g.ok(best, v) {
			continue
		}
		g[best] = v
		count += countSolutions(g, limit-count)
		g[best] = 0
		if count >= limit {
			break
		}
	}
	return count
}

func perm(rng *random.Stream, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	random.Shuffle(rng, out)
	return out
}

// Generate 生成一个唯一解谜题（clues 为保留提示数，范围 17..81）与对应解答。
func Generate(seed uint64, clues int) (puzzle, solution Grid) {
	if clues < 17 {
		clues = 17
	}
	if clues > 81 {
		clues = 81
	}
	rng := random.New(seed)

	// 回溯生成完整解
	var fill func(idx int) bool
	fill = func(idx int) bool {
		if idx == 81 {
			return true
		}
		digits := perm(rng, 9)
		for _, d := range digits {
			v := d + 1
			if solution.ok(idx, v) {
				solution[idx] = v
				if fill(idx + 1) {
					return true
				}
				solution[idx] = 0
			}
		}
		return false
	}
	_ = fill(0)

	puzzle = solution
	order := perm(rng, 81)
	clueCount := 81
	for _, idx := range order {
		if clueCount <= clues {
			break
		}
		saved := puzzle[idx]
		puzzle[idx] = 0
		probe := puzzle
		if countSolutions(&probe, 2) != 1 {
			puzzle[idx] = saved // 破坏唯一性，保留提示
			continue
		}
		clueCount--
	}
	return puzzle, solution
}

// Conflicts 标记与同行/列/宫重复的格子。
func Conflicts(g Grid) [81]bool {
	var bad [81]bool
	for i := 0; i < 81; i++ {
		if g[i] == 0 {
			continue
		}
		r, c := i/9, i%9
		for j := 0; j < 81; j++ {
			if j == i || g[j] != g[i] {
				continue
			}
			r2, c2 := j/9, j%9
			if r == r2 || c == c2 || (r/3 == r2/3 && c/3 == c2/3) {
				bad[i] = true
				bad[j] = true
			}
		}
	}
	return bad
}

// Solved 是否全部填满且无冲突。
func Solved(g Grid) bool {
	for _, v := range g {
		if v == 0 {
			return false
		}
	}
	bad := Conflicts(g)
	for _, b := range bad {
		if b {
			return false
		}
	}
	return true
}
