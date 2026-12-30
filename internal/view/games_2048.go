package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-game/pkg/undo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/g2048"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var tile2048Colors = map[int][2]core.Color{
	0:    {core.RGB(0x2b3038), core.RGB(0x6f7883)},
	2:    {core.RGB(0xeee4da), core.RGB(0x3a2a14)},
	4:    {core.RGB(0xede0c8), core.RGB(0x3a2a14)},
	8:    {core.RGB(0xf2b179), core.RGB(0x2b1d0e)},
	16:   {core.RGB(0xf59563), core.RGB(0x2b1d0e)},
	32:   {core.RGB(0xf67c5f), core.RGB(0xffffff)},
	64:   {core.RGB(0xf65e3b), core.RGB(0xffffff)},
	128:  {core.RGB(0xedcf72), core.RGB(0xffffff)},
	256:  {core.RGB(0xedcc61), core.RGB(0xffffff)},
	512:  {core.RGB(0xedc850), core.RGB(0xffffff)},
	1024: {core.RGB(0xedc53f), core.RGB(0xffffff)},
	2048: {core.RGB(0xedc22e), core.RGB(0xffffff)},
}

func tile2048Style(v int) (bg, fg core.Color, fontSize core.Points) {
	colors, ok := tile2048Colors[v]
	if !ok {
		colors = [2]core.Color{core.RGB(0x3c3a32), core.RGB(0xffffff)}
	}
	fontSize = fsXl
	switch {
	case v >= 1024:
		fontSize = fsLg
	case v >= 128:
		fontSize = fsLg
	case v < 8:
		fontSize = fsXl
	}
	return colors[0], colors[1], fontSize
}

func view2048(cx *core.Scope, st *state.State) core.Node {
	game := g2048.New(uint64(cx.Now().UnixNano()))
	hist := undo.New[*g2048.Game, undo.Func[*g2048.Game]](game)

	ver := core.NewSignal(cx, 0)
	score := core.NewSignal(cx, 0)
	status := core.NewSignal(cx, "滑动合并数字方块，目标 2048")

	sync := func() {
		score.Set(game.Score)
		st.SubmitScore(state.Game2048, game.Score)
		switch {
		case game.Over():
			status.Set("无路可走 · 点「重开」再来一局")
		case game.Won():
			status.Set("达成 2048！可以继续挑战更高分")
		default:
			status.Set("滑动合并数字方块，目标 2048")
		}
		ver.Set(ver.Get() + 1)
	}

	doMove := func(dir g2048.Dir) {
		if game.Over() {
			return
		}
		// 用 nsgo-game/undo 记录可逆移动：Do/Undo 直接还原整盘快照（含分数与生成的新方块）。
		before := *game
		next := *game
		if !next.Move(dir) {
			return
		}
		after := next
		mv := undo.Func[*g2048.Game]{
			Do:   func(g *g2048.Game) { *g = after },
			Undo: func(g *g2048.Game) { *g = before },
		}
		hist.Do(mv)
		sync()
	}

	undoMove := func() {
		if hist.Undo() {
			score.Set(game.Score)
			ver.Set(ver.Get() + 1)
			status.Set("已撤销一步")
		}
	}

	reset := func() {
		game = g2048.New(uint64(cx.Now().UnixNano()) + uint64(ver.Get()+1)*7919)
		hist = undo.New[*g2048.Game, undo.Func[*g2048.Game]](game)
		hist.Limit = 64
		score.Set(0)
		status.Set("新的一局开始")
		ver.Set(ver.Get() + 1)
	}

	// 顶部：分数 / 最高分 / 状态 / 撤销 / 重开
	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.VStack(core.Style{Gap: 2},
				txt("分数", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "g2048-score", ContentFunc: func() string { return fmt.Sprintf("%d", score.Get()) },
					Style: core.Style{FontSize: fs2xl, FontWeight: core.FontWeightBold, Color: colInk()}},
			),
			core.VStack(core.Style{Gap: 2},
				txt("最高分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "g2048-best", ContentFunc: func() string { return fmt.Sprintf("%d", st.Best2048.Get()) },
					Style: core.Style{FontSize: fs2xl, FontWeight: core.FontWeightBold, Color: colGold()}},
			),
			core.Spacer(),
			ui.Button{
				Text: "撤销", Icon: lucide.Undo2, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "g2048-undo",
				Disabled: func() bool { _ = ver.Get(); return !hist.CanUndo() },
				OnPress:  undoMove,
			},
			ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "g2048-restart",
				OnPress: reset},
		),
		core.Text{TestID: "g2048-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	const tile = core.Points(70)
	const gap = core.Points(8)

	board := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = ver.Get()
		rows := make([]core.Node, 0, 4)
		for r := 0; r < 4; r++ {
			cells := make([]core.Node, 0, 4)
			for c := 0; c < 4; c++ {
				idx := r*4 + c
				v := game.Cells[idx]
				bg, fg, fs := tile2048Style(v)
				label := ""
				if v != 0 {
					label = fmt.Sprintf("%d", v)
				}
				cells = append(cells, core.View{
					TestID: fmt.Sprintf("g2048-tile-%d", idx),
					Style: core.Style{
						Width: core.Pt(tile), Height: core.Pt(tile), CornerRadius: 10,
						Background: bg, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					},
					Children: []core.Node{
						core.Text{Content: label, Style: core.Style{FontSize: fs, FontWeight: core.FontWeightBold, Color: fg}},
					},
				})
			}
			rows = append(rows, core.HStack(core.Style{Gap: gap, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, cells...))
		}
		return core.VStack(core.Style{
			Gap: gap, Padding: core.All(sp3), Background: colBG2(), CornerRadius: 14,
			BorderWidth: 1, BorderColor: colBorder,
		}, rows...)
	})

	dirBtn := func(text, name, testID string, dir g2048.Dir) core.Node {
		return ui.Button{
			Text: text, Label: name, Variant: ui.ButtonSecondary, Size: ui.SizeLarge, TestID: testID,
			Style:   core.Style{Width: core.Pt(64)},
			OnPress: func() { doMove(dir) },
		}
	}

	controls := core.VStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
		dirBtn("↑", "向上滑动", "g2048-up", g2048.Up),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			dirBtn("←", "向左滑动", "g2048-left", g2048.Left),
			dirBtn("↓", "向下滑动", "g2048-down", g2048.Down),
			dirBtn("→", "向右滑动", "g2048-right", g2048.Right),
		),
		txt("也可以用键盘方向键（在本页按方向键即可滑动）", fs2xs, core.FontWeightNormal, colFaint()),
	)

	// 键盘方向键（桌面端）
	cx.OnKeyWith("arrowup", core.KeyOptions{When: core.KeyAlways}, func() { doMove(g2048.Up) })
	cx.OnKeyWith("arrowdown", core.KeyOptions{When: core.KeyAlways}, func() { doMove(g2048.Down) })
	cx.OnKeyWith("arrowleft", core.KeyOptions{When: core.KeyAlways}, func() { doMove(g2048.Left) })
	cx.OnKeyWith("arrowright", core.KeyOptions{When: core.KeyAlways}, func() { doMove(g2048.Right) })

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{board}},
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{controls}},
	)
}
