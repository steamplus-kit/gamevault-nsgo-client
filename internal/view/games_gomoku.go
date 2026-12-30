package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/gomoku"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

type gomokuSnap struct {
	board  gomoku.Board
	status string
	over   bool
	lastR  int
	lastC  int
}

func viewGomoku(cx *core.Scope, st *state.State) core.Node {
	var board gomoku.Board
	var snaps []gomokuSnap
	lastR, lastC := -1, -1

	ver := core.NewSignal(cx, 0)
	width := core.NewSignal(cx, 0)
	status := core.NewSignal(cx, "轮到你落子（黑棋）")
	over := core.NewSignal(cx, false)

	reset := func() {
		board = gomoku.Board{}
		snaps = nil
		lastR, lastC = -1, -1
		over.Set(false)
		status.Set("轮到你落子（黑棋）")
		ver.Set(ver.Get() + 1)
	}

	finish := func(msg string, win bool) {
		over.Set(true)
		status.Set(msg)
		if win {
			st.IncrementGame("gomoku_wins")
		} else if msg == "电脑获胜" {
			st.IncrementGame("gomoku_losses")
		}
	}

	onCell := func(r, c int) {
		if over.GetUntracked() || board.At(r, c) != gomoku.Empty {
			return
		}
		snaps = append(snaps, gomokuSnap{board: board, status: status.GetUntracked(), over: false, lastR: lastR, lastC: lastC})
		board.Set(r, c, gomoku.Black)
		lastR, lastC = r, c
		if board.Winner() == gomoku.Black {
			finish("你赢了！", true)
			ver.Set(ver.Get() + 1)
			return
		}
		if board.Full() {
			finish("平局", false)
			ver.Set(ver.Get() + 1)
			return
		}
		// 电脑（白棋）走一步
		if ar, ac, ok := gomoku.BestMove(&board, gomoku.White); ok {
			board.Set(ar, ac, gomoku.White)
			lastR, lastC = ar, ac
			if board.Winner() == gomoku.White {
				finish("电脑获胜", false)
				ver.Set(ver.Get() + 1)
				return
			}
			if board.Full() {
				finish("平局", false)
				ver.Set(ver.Get() + 1)
				return
			}
		}
		status.Set("轮到你落子（黑棋）")
		ver.Set(ver.Get() + 1)
	}

	undoMove := func() {
		if len(snaps) == 0 {
			return
		}
		s := snaps[len(snaps)-1]
		snaps = snaps[:len(snaps)-1]
		board = s.board
		status.Set("已悔棋 · 轮到你落子（黑棋）")
		over.Set(false)
		lastR, lastC = s.lastR, s.lastC
		ver.Set(ver.Get() + 1)
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Grid3x3, 18, colAccent, ""),
				txt("15 路五子棋 · 你执黑先手", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.Spacer(),
			core.Text{TestID: "gomoku-record", ContentFunc: func() string {
				return fmt.Sprintf("%d 胜 %d 负", st.GomokuWins.Get(), st.GomokuLosses.Get())
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			ui.Button{Text: "悔棋", Icon: lucide.Undo2, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "gomoku-undo",
				OnPress: undoMove},
			ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "gomoku-restart",
				OnPress: reset},
		),
		core.Text{TestID: "gomoku-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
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
			cell := core.Points(avail / gomoku.Size)
			if cell < 16 {
				cell = 22
			}
			if cell > 34 {
				cell = 34
			}
			stone := core.Points(float32(cell) * 0.74)
			rows := make([]core.Node, 0, gomoku.Size)
			for r := 0; r < gomoku.Size; r++ {
				cols := make([]core.Node, 0, gomoku.Size)
				for c := 0; c < gomoku.Size; c++ {
					rr, cc := r, c
					st := board.At(r, c)
					borders := core.Edges{Right: 1, Bottom: 1}
					if c == gomoku.Size-1 {
						borders.Right = 0
					}
					if r == gomoku.Size-1 {
						borders.Bottom = 0
					}
					cellStyle := core.Style{
						Width: core.Pt(cell), Height: core.Pt(cell),
						Background: core.RGB(0xd7b172), BorderColor: core.RGB(0x8f6f3f),
						Borders: borders, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					}
					children := []core.Node{}
					switch st {
					case gomoku.Black, gomoku.White:
						bg := core.RGB(0x15181d)
						border := core.Style{}
						if st == gomoku.White {
							bg = core.RGB(0xf4f6f8)
						}
						if r == lastR && c == lastC {
							border.BorderWidth = 2
							border.BorderColor = core.RGB(0xffd45e)
						}
						children = []core.Node{core.View{Style: border.Merge(core.Style{
							Width: core.Pt(stone), Height: core.Pt(stone), CornerRadius: 999, Background: bg,
						})}}
					}
					cols = append(cols, core.View{
						TestID:   fmt.Sprintf("gomoku-cell-%d-%d", r, c),
						Label:    fmt.Sprintf("落子 %d 行 %d 列", r+1, c+1),
						OnPress:  func(core.PressEvent) { onCell(rr, cc) },
						Style:    cellStyle,
						Children: children,
					})
				}
				rows = append(rows, core.HStack(core.Style{Direction: core.Row, Gap: 0}, cols...))
			}
			return core.VStack(core.Style{
				Gap: 0, Background: core.RGB(0xd7b172), CornerRadius: 6,
				BorderWidth: 2, BorderColor: core.RGB(0x6f5327), Overflow: core.Hidden,
			}, rows...)
		})},
	}

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4}, header, boardView)
}
