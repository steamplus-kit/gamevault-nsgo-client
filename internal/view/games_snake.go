package view

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/snake"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func viewSnake(cx *core.Scope, st *state.State) core.Node {
	const boardW, boardH = 14, 14
	const cell = core.Points(24)

	seedCounter := uint64(cx.Now().UnixNano())
	game := snake.New(boardW, boardH, seedCounter)
	seedCounter++

	ver := core.NewSignal(cx, 0)
	alpha := core.NewSignal(cx, 0.0)
	score := core.NewSignal(cx, 0)
	paused := core.NewSignal(cx, true)
	status := core.NewSignal(cx, "按「开始」出发（方向键 / 下方按钮转向）")

	var loop *gameloop.Loop
	loop = &gameloop.Loop{
		Rate:   7,
		Paused: true,
		Update: func(dt time.Duration) {
			if !game.Alive {
				return
			}
			game.Step()
			score.Set(game.Score)
			ver.Set(ver.Get() + 1)
			if !game.Alive {
				loop.SetPaused(true)
				paused.Set(true)
				st.SubmitScore(state.GameSnake, game.Score)
				if game.Won {
					status.Set(fmt.Sprintf("通关！得分 %d", game.Score))
				} else {
					status.Set(fmt.Sprintf("游戏结束 · 得分 %d · 点「重开」再来", game.Score))
				}
			}
		},
		Draw: func(a float64) {
			alpha.Set(a)
		},
	}
	loop.Run(cx)

	start := func() {
		if !game.Alive {
			game = snake.New(boardW, boardH, seedCounter)
			seedCounter++
			score.Set(0)
		}
		loop.SetPaused(false)
		paused.Set(false)
		status.Set("游戏中 · 吃到橙色果实得分")
		ver.Set(ver.Get() + 1)
	}
	toggle := func() {
		if !game.Alive {
			return
		}
		next := !paused.GetUntracked()
		paused.Set(next)
		loop.SetPaused(next)
		if next {
			status.Set("已暂停")
		} else {
			status.Set("游戏中")
		}
	}
	restart := func() {
		game = snake.New(boardW, boardH, seedCounter)
		seedCounter++
		score.Set(0)
		paused.Set(false)
		loop.SetPaused(false)
		status.Set("新的一局开始")
		ver.Set(ver.Get() + 1)
	}
	turn := func(d snake.Dir) { game.Turn(d) }

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Activity, 18, colOK(), ""),
				txt("贪吃蛇", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.VStack(core.Style{Gap: 2},
				txt("得分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "snake-score", ContentFunc: func() string { return fmt.Sprintf("%d", score.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colInk()}},
			),
			core.VStack(core.Style{Gap: 2},
				txt("最高分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "snake-best", ContentFunc: func() string { return fmt.Sprintf("%d", st.BestSnake.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colGold()}},
			),
			core.Spacer(),
			ui.Button{Text: "开始", Icon: lucide.Play, Size: ui.SizeSmall, TestID: "snake-start", OnPress: start},
			ui.Button{Text: "暂停", Icon: lucide.Pause, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "snake-pause", OnPress: toggle},
			ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "snake-restart", OnPress: restart},
		),
		core.Text{TestID: "snake-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	canvas := core.Canvas{
		TestID: "snake-canvas",
		Label:  "贪吃蛇棋盘",
		Style: core.Style{
			Width: core.Pt(cell * boardW), Height: core.Pt(cell * boardH),
			Background: core.RGB(0x101722), CornerRadius: 12,
			BorderWidth: 1, BorderColor: core.RGB(0x2a3d50),
		},
		Draw: func(d *core.Drawing, size core.Size) {
			// 订阅：状态版本（逻辑步进）与帧插值 alpha 都会触发重绘
			_ = ver.Get()
			_ = alpha.Get()
			cs := float32(size.Width) / float32(boardW)
			// 棋盘格底纹
			for y := 0; y < boardH; y++ {
				for x := 0; x < boardW; x++ {
					c := core.RGB(0x101722)
					if (x+y)%2 == 1 {
						c = core.RGB(0x141d2b)
					}
					d.SetFillColor(c)
					d.FillRect(float32(x)*cs, float32(y)*cs, cs, cs)
				}
			}
			// 食物
			if game.Alive {
				fx := (float32(game.Food.X) + 0.5) * cs
				fy := (float32(game.Food.Y) + 0.5) * cs
				d.SetFillColor(core.RGB(0xff9a4a))
				d.BeginPath()
				d.Arc(fx, fy, cs*0.34, 0, float32(math.Pi*2), false)
				d.Fill()
			}
			// 蛇身（头亮、身暗）
			for i, b := range game.Body {
				col := core.RGB(0x3b8ec9)
				if i == 0 {
					col = core.RGB(0x66c0f4)
					if !game.Alive {
						col = core.RGB(0xeb5757)
					}
				}
				d.SetFillColor(col)
				d.BeginPath()
				d.RoundRect(float32(b.X)*cs+1.5, float32(b.Y)*cs+1.5, cs-3, cs-3, cs*0.28)
				d.Fill()
			}
		},
	}

	dirBtn := func(text, name, testID string, d snake.Dir) core.Node {
		return ui.Button{
			Text: text, Label: name, Variant: ui.ButtonSecondary, Size: ui.SizeLarge, TestID: testID,
			Style:   core.Style{Width: core.Pt(64)},
			OnPress: func() { turn(d) },
		}
	}

	controls := core.VStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
		dirBtn("↑", "向上", "snake-up", snake.Up),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			dirBtn("←", "向左", "snake-left", snake.Left),
			dirBtn("↓", "向下", "snake-down", snake.Down),
			dirBtn("→", "向右", "snake-right", snake.Right),
		),
		txt("桌面端也支持 WASD / 方向键", fs2xs, core.FontWeightNormal, colFaint()),
	)

	cx.OnKeyWith("w", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Up) })
	cx.OnKeyWith("arrowup", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Up) })
	cx.OnKeyWith("s", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Down) })
	cx.OnKeyWith("arrowdown", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Down) })
	cx.OnKeyWith("a", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Left) })
	cx.OnKeyWith("arrowleft", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Left) })
	cx.OnKeyWith("d", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Right) })
	cx.OnKeyWith("arrowright", core.KeyOptions{When: core.KeyAlways}, func() { turn(snake.Right) })

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{canvas}},
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{controls}},
	)
}
