package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/xiangqi"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func xiangqiChar(p xiangqi.Piece) string {
	if p.Color == 0 {
		return ""
	}
	red := map[xiangqi.Kind]string{
		xiangqi.King: "帅", xiangqi.Advisor: "仕", xiangqi.Elephant: "相",
		xiangqi.Horse: "马", xiangqi.Rook: "车", xiangqi.Cannon: "炮", xiangqi.Pawn: "兵",
	}
	black := map[xiangqi.Kind]string{
		xiangqi.King: "将", xiangqi.Advisor: "士", xiangqi.Elephant: "象",
		xiangqi.Horse: "马", xiangqi.Rook: "车", xiangqi.Cannon: "炮", xiangqi.Pawn: "卒",
	}
	if p.Color == xiangqi.Red {
		return red[p.Kind]
	}
	return black[p.Kind]
}

type xqSnap struct {
	board    xiangqi.Board
	status   string
	over     bool
	lastFrom int
	lastTo   int
}

func viewXiangqi(cx *core.Scope, st *state.State) core.Node {
	board := xiangqi.NewBoard()
	var snaps []xqSnap
	selected := -1
	lastFrom, lastTo := -1, -1
	over := false

	ver := core.NewSignal(cx, 0)
	width := core.NewSignal(cx, 0)
	status := core.NewSignal(cx, "轮到你走棋（红方）。点自己的棋子，再点落点。")
	overSig := core.NewSignal(cx, false)

	updateStatus := func(turn xiangqi.Color) {
		if board.InCheck(turn) {
			if turn == xiangqi.Red {
				status.Set("将军！轮到你走棋（红方）—— 必须应将。")
			} else {
				status.Set("你将军了！电脑正在思考……")
			}
			return
		}
		if turn == xiangqi.Red {
			status.Set("轮到你走棋（红方）。")
		} else {
			status.Set("电脑思考中……")
		}
	}

	finish := func(winner xiangqi.Color, msg string) {
		over = true
		overSig.Set(true)
		status.Set(msg)
		if winner == xiangqi.Red {
			st.IncrementGame("xiangqi_wins")
		} else if winner == xiangqi.Black {
			st.IncrementGame("xiangqi_losses")
		}
	}

	reset := func() {
		board = xiangqi.NewBoard()
		snaps = nil
		selected = -1
		lastFrom, lastTo = -1, -1
		over = false
		overSig.Set(false)
		status.Set("新对局开始 · 轮到你走棋（红方）。点自己的棋子，再点落点。")
		ver.Set(ver.Get() + 1)
	}

	onCell := func(idx int) {
		if over {
			return
		}
		p := board[idx]
		if selected < 0 {
			if p.Color == xiangqi.Red {
				if len(board.LegalMoves(idx)) == 0 {
					status.Set("这枚棋子当前没有合法走法。")
					ver.Set(ver.Get() + 1)
					return
				}
				selected = idx
				status.Set(fmt.Sprintf("已选中「%s」（第 %d 行第 %d 列），请选择落点。", xiangqiChar(p), idx/xiangqi.Cols+1, idx%xiangqi.Cols+1))
			} else if p.Color == xiangqi.Black {
				status.Set("那是黑方棋子，你执红方。")
			} else {
				status.Set("请先选中一枚红方棋子。")
			}
			ver.Set(ver.Get() + 1)
			return
		}
		if idx == selected {
			selected = -1
			status.Set("已取消选中。")
			ver.Set(ver.Get() + 1)
			return
		}
		if p.Color == xiangqi.Red {
			// 换选己方另一枚棋子
			selected = idx
			status.Set(fmt.Sprintf("已选中「%s」，请选择落点。", xiangqiChar(p)))
			ver.Set(ver.Get() + 1)
			return
		}
		legal := false
		for _, to := range board.LegalMoves(selected) {
			if to == idx {
				legal = true
				break
			}
		}
		if !legal {
			status.Set("这个落点不合法（或走后会被将军）。")
			ver.Set(ver.Get() + 1)
			return
		}
		// 记录悔棋快照（走子前）
		snaps = append(snaps, xqSnap{board: *board, status: status.GetUntracked(), over: false, lastFrom: lastFrom, lastTo: lastTo})
		mv := xiangqi.Move{From: selected, To: idx}
		board.Apply(mv)
		lastFrom, lastTo = mv.From, mv.To
		selected = -1
		if w, done := board.HasResult(xiangqi.Black); done {
			if w == xiangqi.Red {
				finish(xiangqi.Red, "将死！你赢了 🎉")
			} else {
				finish(xiangqi.Black, "对局结束。")
			}
			ver.Set(ver.Get() + 1)
			return
		}
		// 电脑（黑方）应手
		if aiMove, ok := board.BestMove(xiangqi.Black, 2); ok {
			board.Apply(aiMove)
			lastFrom, lastTo = aiMove.From, aiMove.To
			if w, done := board.HasResult(xiangqi.Red); done {
				if w == xiangqi.Black {
					finish(xiangqi.Black, "电脑获胜，点「重开」再来一局。")
				} else {
					finish(xiangqi.Red, "你赢了 🎉")
				}
				ver.Set(ver.Get() + 1)
				return
			}
			updateStatus(xiangqi.Red)
		}
		ver.Set(ver.Get() + 1)
	}

	undoMove := func() {
		if len(snaps) == 0 {
			return
		}
		s := snaps[len(snaps)-1]
		snaps = snaps[:len(snaps)-1]
		board = &s.board
		selected = -1
		lastFrom, lastTo = s.lastFrom, s.lastTo
		over = false
		overSig.Set(false)
		status.Set("已悔棋 · 轮到你走棋（红方）。")
		ver.Set(ver.Get() + 1)
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Swords, 18, colDanger, ""),
				txt("象棋大战 · 你执红方先手", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.Spacer(),
			core.Text{TestID: "xiangqi-record", ContentFunc: func() string {
				return fmt.Sprintf("%d 胜 %d 负", st.XiangqiWins.Get(), st.XiangqiLosses.Get())
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			ui.Button{Text: "悔棋", Icon: lucide.Undo2, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "xiangqi-undo", OnPress: undoMove},
			ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "xiangqi-restart", OnPress: reset},
		),
		core.Text{TestID: "xiangqi-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
		muted("完整走子规则（马腿/象眼/炮架/兵过河/飞将/将军过滤）+ alpha-beta 2 层 AI。"),
	)

	boardView := core.View{
		Style: core.Style{AlignItems: core.AlignCenter},
		OnLayout: func(b core.Bounds) {
			if w := int(b.Size.Width); w > 0 && w != width.GetUntracked() {
				width.Set(w)
			}
		},
		Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			_ = ver.Get()
			avail := width.Get()
			cell := core.Points(avail / xiangqi.Cols)
			if cell < 28 {
				cell = 34
			}
			if cell > 44 {
				cell = 44
			}
			rowList := make([]core.Node, 0, xiangqi.Rows)
			for r := 0; r < xiangqi.Rows; r++ {
				cols := make([]core.Node, 0, xiangqi.Cols)
				for c := 0; c < xiangqi.Cols; c++ {
					idx := r*xiangqi.Cols + c
					rr, cc := r, c
					piece := board.At(r, c)
					bg := core.RGB(0xe8cf9e)
					// 楚河汉界（第 5 行）略深
					if r == 4 || r == 5 {
						bg = core.RGB(0xdfc188)
					}
					if idx == selected {
						bg = core.RGB(0xf3e3b8)
					}
					// 选中棋子的合法落点提示
					if selected >= 0 && idx != selected {
						for _, to := range board.LegalMoves(selected) {
							if to == idx {
								bg = core.RGB(0xc9e6b8)
								break
							}
						}
					}
					borders := core.Edges{Right: 1, Bottom: 1}
					if c == xiangqi.Cols-1 {
						borders.Right = 0
					}
					if r == xiangqi.Rows-1 {
						borders.Bottom = 0
					}
					children := []core.Node{}
					if piece.Color != 0 {
						fg := core.RGB(0x1a1a1a)
						ring := core.RGB(0x2b2b2b)
						if piece.Color == xiangqi.Red {
							fg = core.RGB(0xb3261e)
							ring = core.RGB(0xb3261e)
						}
						stone := core.Points(float32(cell) * 0.78)
						w := core.Points(1)
						if idx == lastFrom || idx == lastTo {
							w = 2
							ring = core.RGB(0xf59e0b)
						}
						children = []core.Node{core.View{
							Style: core.Style{
								Width: core.Pt(stone), Height: core.Pt(stone), CornerRadius: 999,
								Background: core.RGB(0xf7ecd2), BorderWidth: w, BorderColor: ring,
								AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
							},
							Children: []core.Node{core.Text{Content: xiangqiChar(piece), Style: core.Style{
								FontSize: core.Points(float32(cell) * 0.5), FontWeight: core.FontWeightBold, Color: fg,
							}}},
						}}
					}
					cols = append(cols, core.View{
						TestID:  fmt.Sprintf("xiangqi-cell-%d-%d", rr, cc),
						Label:   fmt.Sprintf("棋盘第 %d 行第 %d 列", rr+1, cc+1),
						OnPress: func(core.PressEvent) { onCell(idx) },
						Style: core.Style{
							Width: core.Pt(cell), Height: core.Pt(cell), Background: bg,
							BorderColor: core.RGB(0x9a7a4a), Borders: borders,
							AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
						},
						Children: children,
					})
				}
				rowList = append(rowList, core.HStack(core.Style{Direction: core.Row, Gap: 0}, cols...))
			}
			return core.VStack(core.Style{
				Gap: 0, Background: core.RGB(0xe8cf9e), CornerRadius: 6,
				BorderWidth: 2, BorderColor: core.RGB(0x6f5327), Overflow: core.Hidden,
			}, rowList...)
		})},
	}

	_ = overSig

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4}, header, boardView)
}
