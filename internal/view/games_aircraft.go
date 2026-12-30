package view

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/aircraft"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func viewAircraft(cx *core.Scope, st *state.State) core.Node {
	seed := uint64(cx.Now().UnixNano())
	game := aircraft.New(seed)
	seed += 104729

	alpha := core.NewSignal(cx, 0.0)
	score := core.NewSignal(cx, 0)
	lives := core.NewSignal(cx, 3)
	status := core.NewSignal(cx, "按「开始」出击（自动开火，左右移动躲避）")
	heldLeft := core.NewSignal(cx, false)
	heldRight := core.NewSignal(cx, false)

	var loop *gameloop.Loop
	loop = &gameloop.Loop{
		Rate:     60,
		Paused:   true,
		OnDemand: true,
		DrawRate: 60,
		Draw:     func(a float64) { alpha.Set(a) },
	}
	loop.Update = func(dt time.Duration) {
		if !game.Alive {
			return
		}
		sec := dt.Seconds()
		if heldLeft.GetUntracked() {
			game.Move(-70 * sec)
		}
		if heldRight.GetUntracked() {
			game.Move(70 * sec)
		}
		game.Step(sec)
		score.Set(game.Score)
		lives.Set(game.Lives)
		if !game.Alive {
			loop.SetPaused(true)
			heldLeft.Set(false)
			heldRight.Set(false)
			st.SubmitScore(state.GameAircraft, game.Score)
			status.Set(fmt.Sprintf("游戏结束 · 得分 %d · 点「重开」再来", game.Score))
		}
	}
	loop.Run(cx)

	start := func() {
		if !game.Alive {
			game = aircraft.New(seed)
			seed += 104729
			score.Set(0)
			lives.Set(3)
		}
		loop.SetPaused(false)
		status.Set("游戏中 · 自动开火，左右移动躲避敌机")
		alpha.Set(alpha.Get() + 0.000001)
	}
	pauseToggle := func() {
		if !game.Alive {
			return
		}
		next := !loop.Paused
		loop.SetPaused(next)
		if next {
			status.Set("已暂停")
		} else {
			status.Set("游戏中 · 自动开火，左右移动躲避敌机")
		}
	}
	restart := func() {
		game = aircraft.New(seed)
		seed += 104729
		score.Set(0)
		lives.Set(3)
		loop.SetPaused(false)
		status.Set("新的一局开始 · 自动开火，左右移动躲避敌机")
		alpha.Set(alpha.Get() + 0.000001)
	}
	nudge := func(dx float64) {
		if game.Alive {
			game.Move(dx)
		}
	}

	cx.OnKeyWith("arrowleft", core.KeyOptions{When: core.KeyAlways}, func() { nudge(-10) })
	cx.OnKeyWith("arrowright", core.KeyOptions{When: core.KeyAlways}, func() { nudge(10) })
	cx.OnKeyWith("a", core.KeyOptions{When: core.KeyAlways}, func() { nudge(-10) })
	cx.OnKeyWith("d", core.KeyOptions{When: core.KeyAlways}, func() { nudge(10) })

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Plane, 18, colAccent, ""),
				txt("飞机大战", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.VStack(core.Style{Gap: 1},
				txt("得分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "plane-score", ContentFunc: func() string { return fmt.Sprintf("%d", score.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colInk()}},
			),
			core.VStack(core.Style{Gap: 1},
				txt("生命", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "plane-lives", ContentFunc: func() string { return fmt.Sprintf("♥ %d", lives.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colDanger}},
			),
			core.VStack(core.Style{Gap: 1},
				txt("最高分", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "plane-best", ContentFunc: func() string { return fmt.Sprintf("%d", st.BestAircraft.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colGold()}},
			),
			core.Spacer(),
			ui.Button{Text: "开始", Icon: lucide.Play, Size: ui.SizeSmall, TestID: "plane-start", OnPress: start},
			ui.Button{Text: "暂停", Icon: lucide.Pause, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "plane-pause", OnPress: pauseToggle},
			ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "plane-restart", OnPress: restart},
		),
		core.Text{TestID: "plane-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	canvas := core.Canvas{
		TestID: "plane-canvas",
		Label:  "飞机大战游戏画面",
		Style: core.Style{
			Width: core.Pt(300), Height: core.Pt(420), Background: core.RGB(0x0b1220),
			CornerRadius: 14, BorderWidth: 1, BorderColor: core.RGB(0x2a3d50),
		},
		Draw: func(d *core.Drawing, size core.Size) {
			_ = alpha.Get()
			sc := float32(size.Width) / float32(aircraft.W)
			// 星空背景
			for i := 0; i < 36; i++ {
				x := float32((i*37)%97) * sc
				y := float32((i*53)%136) * sc
				d.SetFillColor(core.RGBA(0x9fb3c8, 0.35))
				d.FillRect(x, y, 1.2, 1.2)
			}
			// 子弹
			d.SetFillColor(core.RGB(0xffd45e))
			for _, b := range game.Bullets {
				d.FillRect(float32(b.X-0.9)*sc, float32(b.Y-3)*sc, 1.8*sc, 5*sc)
			}
			// 敌机
			for _, e := range game.Enemies {
				d.SetFillColor(core.RGB(0xff5c7a))
				d.BeginPath()
				d.RoundRect(float32(e.X-5)*sc, float32(e.Y-4)*sc, 10*sc, 8*sc, 2.5*sc)
				d.Fill()
				d.SetFillColor(core.RGB(0x1b1e23))
				d.FillRect(float32(e.X-1.5)*sc, float32(e.Y-1)*sc, 3*sc, 2*sc)
			}
			// 玩家战机（三角机头 + 机翼）
			px, py := float32(game.PlayerX), float32(game.PlayerY)
			col := core.RGB(0x66c0f4)
			if !game.Alive {
				col = core.RGB(0xeb5757)
			}
			d.SetFillColor(col)
			d.BeginPath()
			d.MoveTo(px*sc, (py-7)*sc)
			d.LineTo((px+6)*sc, (py+6)*sc)
			d.LineTo(px*sc, (py+3)*sc)
			d.LineTo((px-6)*sc, (py+6)*sc)
			d.ClosePath()
			d.Fill()
			d.SetFillColor(core.RGB(0xffd45e))
			d.FillRect((px-1)*sc, (py+3)*sc, 2*sc, 4*sc)
		},
	}

	moveBtn := func(text, name, testID string, left bool) core.Node {
		set := func(v bool) {
			if left {
				heldLeft.Set(v)
			} else {
				heldRight.Set(v)
			}
		}
		return core.View{
			TestID:      testID,
			Label:       name,
			OnPressDown: func(core.PressEvent) { set(true) },
			OnPressUp:   func(core.PressEvent) { set(false) },
			OnPress: func(core.PressEvent) {
				if left {
					nudge(-10)
				} else {
					nudge(10)
				}
			},
			Style: core.Style{
				Width: core.Pt(72), Height: core.Pt(52), CornerRadius: 12,
				Background: colSurface, BorderWidth: 1, BorderColor: colBorder,
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Hover: &core.Style{Background: colAccSoft(), BorderColor: colAccent},
			},
			Children: []core.Node{txt(text, fsLg, core.FontWeightSemibold, colInk())},
		}
	}

	controls := core.HStack(core.Style{Gap: sp4, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		moveBtn("◀", "向左移动", "plane-left", true),
		moveBtn("▶", "向右移动", "plane-right", false),
	)

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []core.Node{canvas}},
		controls,
		muted("自动开火；按住 ◀ / ▶ 连续移动（桌面端方向键 / A·D 也可）。每击落一架 +10 分，漏过或撞上敌机扣 1 命，3 命用完结束。由 nsgo-game/gameloop 60Hz 固定步长驱动。"),
	)
}
