package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/sudoku"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func viewSudoku(cx *core.Scope, st *state.State) core.Node {
	seed := uint64(cx.Now().UnixNano())
	var puzzle, solution, current sudoku.Grid
	selected := -1
	solvedOnce := false

	ver := core.NewSignal(cx, 0)
	msg := core.NewSignal(cx, "选一个空格，再点 1–9 填入")

	newPuzzle := func() {
		puzzle, solution = sudoku.Generate(seed, 36)
		seed += 7919
		current = puzzle
		selected = -1
		solvedOnce = false
		msg.Set("选一个空格，再点 1–9 填入")
		ver.Set(ver.Get() + 1)
	}
	newPuzzle()

	markSolved := func() bool {
		if !sudoku.Solved(current) {
			return false
		}
		msg.Set("恭喜完成！点「新游戏」再来一局")
		if !solvedOnce {
			solvedOnce = true
			st.IncrementGame("sudoku_solved")
		}
		return true
	}

	selectCell := func(idx int) {
		if sudoku.Solved(current) || puzzle[idx] != 0 {
			return
		}
		selected = idx
		msg.Set(fmt.Sprintf("已选中第 %d 行第 %d 列", idx/9+1, idx%9+1))
		ver.Set(ver.Get() + 1)
	}
	input := func(n int) {
		if sudoku.Solved(current) {
			msg.Set("已经完成啦，点「新游戏」再来一局")
			ver.Set(ver.Get() + 1)
			return
		}
		if selected < 0 {
			msg.Set("先点选一个空格")
			ver.Set(ver.Get() + 1)
			return
		}
		if puzzle[selected] != 0 {
			msg.Set("题目给定的数字不可修改")
			ver.Set(ver.Get() + 1)
			return
		}
		current[selected] = n
		if markSolved() {
			ver.Set(ver.Get() + 1)
			return
		}
		msg.Set(fmt.Sprintf("已填入 %d（红色表示与同行/列/宫冲突）", n))
		ver.Set(ver.Get() + 1)
	}
	erase := func() {
		if selected >= 0 && puzzle[selected] == 0 {
			current[selected] = 0
			msg.Set("已擦除")
		} else if selected < 0 {
			msg.Set("先点选一个空格")
		}
		ver.Set(ver.Get() + 1)
	}
	hint := func() {
		if sudoku.Solved(current) {
			return
		}
		target := -1
		if selected >= 0 && current[selected] == 0 && puzzle[selected] == 0 {
			target = selected
		} else {
			for i := 0; i < 81; i++ {
				if current[i] == 0 {
					target = i
					break
				}
			}
		}
		if target < 0 {
			return
		}
		current[target] = solution[target]
		selected = target
		if !markSolved() {
			msg.Set(fmt.Sprintf("提示：第 %d 行第 %d 列 = %d", target/9+1, target%9+1, solution[target]))
		}
		ver.Set(ver.Get() + 1)
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Hash, 18, colAcc2(), ""),
				txt("数独挑战", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.Text{TestID: "sudoku-progress", ContentFunc: func() string {
				_ = ver.Get()
				filled := 0
				for _, v := range current {
					if v != 0 {
						filled++
					}
				}
				return fmt.Sprintf("已填 %d / 81 · 空格 %d", filled, 81-filled)
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			core.Spacer(),
			core.Text{TestID: "sudoku-record", ContentFunc: func() string {
				return fmt.Sprintf("已通关 %d 局", st.SudokuSolved.Get())
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			ui.Button{Text: "擦除", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "sudoku-erase", OnPress: erase},
			ui.Button{Text: "提示", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "sudoku-hint", OnPress: hint},
			ui.Button{Text: "新游戏", Icon: lucide.RotateCcw, Size: ui.SizeSmall, TestID: "sudoku-new", OnPress: newPuzzle},
		),
		core.Text{TestID: "sudoku-status", ContentFunc: msg.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	const cellSize = core.Points(36)

	board := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = ver.Get()
		bad := sudoku.Conflicts(current)
		rows := make([]core.Node, 0, 9)
		for r := 0; r < 9; r++ {
			cells := make([]core.Node, 0, 9)
			for c := 0; c < 9; c++ {
				idx := r*9 + c
				val := current[idx]
				given := puzzle[idx] != 0
				bg := colSurface
				if given {
					bg = colBG2()
				}
				if idx == selected {
					bg = colAccSoft()
				}
				fg := colAccent
				if given {
					fg = colInk()
				}
				if bad[idx] {
					fg = colDanger
				}
				text := ""
				if val != 0 {
					text = fmt.Sprintf("%d", val)
				}
				// 3x3 宫分隔线加粗
				borders := core.Edges{Right: 1, Bottom: 1}
				if (c+1)%3 == 0 && c != 8 {
					borders.Right = 3
				}
				if (r+1)%3 == 0 && r != 8 {
					borders.Bottom = 3
				}
				rr, cc := r, c
				cells = append(cells, core.View{
					TestID: fmt.Sprintf("sudoku-cell-%d-%d", rr, cc),
					Label:  fmt.Sprintf("第 %d 行第 %d 列", rr+1, cc+1),
					OnPress: func(core.PressEvent) {
						selectCell(idx)
					},
					Style: core.Style{
						Width: core.Pt(cellSize), Height: core.Pt(cellSize), Background: bg,
						BorderColor: colBorder.Faded(0.7), Borders: borders,
						AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					},
					Children: []core.Node{
						core.Text{Content: text, Style: core.Style{
							FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: fg,
						}},
					},
				})
			}
			rows = append(rows, core.HStack(core.Style{Direction: core.Row, Gap: 0}, cells...))
		}
		return core.VStack(core.Style{
			Gap: 0, BorderWidth: 2, BorderColor: colBorder, CornerRadius: 8, Overflow: core.Hidden,
		}, rows...)
	})

	// 1–9 数字键盘（自绘按钮，避免默认按钮最小宽度在手机端溢出）
	pad := make([]core.Node, 0, 9)
	for n := 1; n <= 9; n++ {
		num := n
		pad = append(pad, core.View{
			TestID:  fmt.Sprintf("sudoku-num-%d", num),
			Label:   fmt.Sprintf("填入 %d", num),
			OnPress: func(core.PressEvent) { input(num) },
			Style: core.Style{
				Width: core.Pt(34), Height: core.Pt(42), CornerRadius: 8,
				Background: colSurface, BorderWidth: 1, BorderColor: colBorder,
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Hover: &core.Style{Background: colAccSoft(), BorderColor: colAccent},
			},
			Children: []core.Node{
				core.Text{Content: fmt.Sprintf("%d", num), Style: core.Style{
					FontSize: fsLg, FontWeight: core.FontWeightSemibold, Color: colInk(),
				}},
			},
		})
	}

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{board}},
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{
			core.HStack(core.Style{Gap: 4, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, pad...),
		}},
	)
}
