package view

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/bubbles"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var bubbleColors = []core.Color{
	core.RGB(0xff7eb6),
	core.RGB(0x66c0f4),
	core.RGB(0x8f7bff),
	core.RGB(0xffd45e),
	core.RGB(0x6fcf7f),
}

func viewBubbles(cx *core.Scope, st *state.State) core.Node {
	const totalSeconds = 30
	seed := uint64(cx.Now().UnixNano())
	game := bubbles.New(seed)
	seed++

	ver := core.NewSignal(cx, 0)
	score := core.NewSignal(cx, 0)
	timeLeft := core.NewSignal(cx, totalSeconds)
	running := core.NewSignal(cx, false)
	status := core.NewSignal(cx, "点「开始挑战」，30 秒内点爆尽可能多的泡泡")

	// 计时用 nsgo-game/gameloop（每秒 1 次固定更新）。
	var loop *gameloop.Loop
	loop = &gameloop.Loop{
		Rate:   1,
		Paused: true,
		Update: func(dt time.Duration) {
			left := timeLeft.GetUntracked() - 1
			if left < 0 {
				left = 0
			}
			timeLeft.Set(left)
			if left == 0 {
				loop.SetPaused(true)
				running.Set(false)
				best := st.BestBubbles.GetUntracked()
				status.Set(fmt.Sprintf("时间到！本局 %d 分（最高 %d）", score.GetUntracked(), max(best, score.GetUntracked())))
			}
		},
	}
	loop.Run(cx)

	start := func() {
		game = bubbles.New(seed)
		seed++
		score.Set(0)
		timeLeft.Set(totalSeconds)
		running.Set(true)
		status.Set("计时中 · 点爆泡泡！")
		ver.Set(ver.Get() + 1)
		loop.SetPaused(false)
	}

	pop := func(idx int) {
		if !running.GetUntracked() {
			status.Set("先点「开始挑战」，或在时间到后重新开始")
			ver.Set(ver.Get() + 1)
			return
		}
		if game.Pop(idx) {
			score.Set(game.Score)
			st.SubmitScore(state.GameBubbles, game.Score)
			ver.Set(ver.Get() + 1)
		}
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Circle, 18, colAmber(), ""),
				txt("解压泡泡", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.VStack(core.Style{Gap: 2},
				txt("得分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "bubbles-score", ContentFunc: func() string { return fmt.Sprintf("%d", score.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colInk()}},
			),
			core.VStack(core.Style{Gap: 2},
				txt("最高", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "bubbles-best", ContentFunc: func() string { return fmt.Sprintf("%d", st.BestBubbles.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colGold()}},
			),
			core.VStack(core.Style{Gap: 2},
				txt("剩余时间", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "bubbles-time", ContentFunc: func() string { return fmt.Sprintf("%d 秒", timeLeft.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colAccent}},
			),
			core.Spacer(),
			ui.Button{Text: "开始挑战", Icon: lucide.Play, Size: ui.SizeSmall, TestID: "bubbles-start", OnPress: start},
		),
		core.Text{TestID: "bubbles-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	const size = core.Points(52)
	const gap = core.Points(10)

	grid := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = ver.Get()
		rows := make([]core.Node, 0, bubbles.Rows)
		for r := 0; r < bubbles.Rows; r++ {
			cells := make([]core.Node, 0, bubbles.Cols)
			for c := 0; c < bubbles.Cols; c++ {
				idx := r*bubbles.Cols + c
				col := bubbleColors[(game.Cells[idx]-1)%len(bubbleColors)]
				cells = append(cells, core.View{
					TestID:  fmt.Sprintf("bubble-%d", idx),
					Label:   fmt.Sprintf("泡泡 %d", idx+1),
					OnPress: func(core.PressEvent) { pop(idx) },
					Style: core.Style{
						Width: core.Pt(size), Height: core.Pt(size), CornerRadius: 999,
						Background: col, BorderWidth: 3, BorderColor: col.Faded(0.55),
						Shadows: []core.BoxShadow{ui.Shadow(0, 3, 8, 0, core.RGBA(0x000000, 0.28))},
						Hover:   &core.Style{BorderColor: core.RGB(0xffffff)},
					},
				})
			}
			rows = append(rows, core.HStack(core.Style{Direction: core.Row, Gap: gap, JustifyContent: core.JustifyCenter}, cells...))
		}
		return core.VStack(core.Style{
			Gap: gap, Padding: core.All(sp4), Background: colBG2(), CornerRadius: 16,
			BorderWidth: 1, BorderColor: colBorder, AlignItems: core.AlignCenter,
		}, rows...)
	})

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{grid}},
	)
}
