package view

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/fishing"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func viewFishing(cx *core.Scope, st *state.State) core.Node {
	seed := uint64(cx.Now().UnixNano())
	game := fishing.New(seed)
	seed += 7919

	marker := core.NewSignal(cx, 0.0)
	cast := core.NewSignal(cx, false)
	score := core.NewSignal(cx, 0)
	bestText := core.NewSignal(cx, "还没有渔获")
	result := core.NewSignal(cx, "点「抛竿」开始，在鱼漂进入绿色鱼讯窗口时点「提竿」。")
	status := core.NewSignal(cx, "准备就绪")

	var loop *gameloop.Loop
	loop = &gameloop.Loop{
		Rate:   30,
		Paused: true,
		Update: func(dt time.Duration) {
			game.Tick(dt.Seconds())
			marker.Set(game.Marker)
			if !game.Cast {
				loop.SetPaused(true)
				cast.Set(false)
				result.Set(game.Result)
				status.Set("鱼跑了……重新抛竿吧")
			}
		},
	}
	loop.Run(cx)

	doCast := func() {
		if !game.CastLine() {
			status.Set("已经抛竿了，等鱼讯再提竿")
			return
		}
		marker.Set(0)
		cast.Set(true)
		result.Set(game.Result)
		status.Set("鱼漂移动中 · 在绿色窗口内点「提竿」")
		loop.SetPaused(false)
	}
	doCatch := func() {
		prev := game.Catches
		msg := game.Catch()
		loop.SetPaused(true)
		cast.Set(false)
		result.Set(msg)
		score.Set(game.Score)
		if game.Best != nil {
			bestText.Set(fmt.Sprintf("%s（%s，+%d）", game.Best.Name, game.Best.Rarity, game.Best.Value))
		}
		if game.Catches > prev {
			status.Set(fmt.Sprintf("钓到了！累计 %d 条 · 继续抛竿", game.Catches))
		} else if msg == "先抛竿再提竿。" {
			status.Set("还没抛竿")
		} else {
			status.Set("没钓到，再试一次")
		}
		st.SubmitScore(state.GameFishing, game.Score)
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				icon(lucide.Fish, 18, colAccent, ""),
				txt("钓鱼游戏", fsBase, core.FontWeightSemibold, colInk()),
			),
			core.VStack(core.Style{Gap: 1},
				txt("金币", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "fishing-score", ContentFunc: func() string { return fmt.Sprintf("%d", score.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colInk()}},
			),
			core.VStack(core.Style{Gap: 1},
				txt("本机最高金币", fsXs, core.FontWeightNormal, colMuted),
				core.Text{TestID: "fishing-best-score", ContentFunc: func() string { return fmt.Sprintf("%d", st.BestFishing.Get()) },
					Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colGold()}},
			),
			core.Spacer(),
			ui.Button{Text: "抛竿", Icon: lucide.Compass, Size: ui.SizeSmall, TestID: "fishing-cast", OnPress: doCast},
			ui.Button{Text: "提竿", Icon: lucide.Target, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "fishing-catch", OnPress: doCatch},
		),
		core.Text{TestID: "fishing-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
		core.VStack(core.Style{Gap: 2},
			txt("最大渔获", fsXs, core.FontWeightNormal, colMuted),
			core.Text{TestID: "fishing-best-fish", ContentFunc: bestText.Get, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: colText}},
		),
		core.Text{TestID: "fishing-result", ContentFunc: result.Get, Style: core.Style{FontSize: fsSm, Color: colAccent}},
	)

	track := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = cast.Get()
		m := marker.Get()
		from := game.ZoneFrom * 100
		w := game.ZoneW * 100
		zone := []core.Node{}
		if cast.Get() {
			zone = []core.Node{
				core.View{Style: core.Style{
					Position: core.Absolute, Left: core.Pct(float32(from)), Top: core.Pt(0), Bottom: core.Pt(0),
					Width: core.Pct(float32(w)), Background: colOK().Faded(0.55), CornerRadius: 999,
				}},
				core.View{Style: core.Style{
					Position: core.Absolute, Left: core.Pct(float32(m * 100)), Top: core.Pt(-4),
					Width: core.Pt(5), Height: core.Pt(38), Background: colGold(), CornerRadius: 3,
				}},
			}
		}
		return core.VStack(core.Style{Width: core.Pct(100), Gap: sp2},
			core.View{Style: core.Style{
				Width: core.Pct(100), Height: core.Pt(30), Background: colBG2(), CornerRadius: 999,
				BorderWidth: 1, BorderColor: colBorder, Overflow: core.Visible,
			}, Children: zone},
			core.HStack(core.Style{Gap: sp2, Wrap: core.Wrap, AlignItems: core.AlignCenter},
				chip("普通 10–20", colMuted, colMuted.Faded(0.1)),
				chip("稀有 45–60", colAccent, colAccSoft()),
				chip("史诗 120–200", colAcc2(), colAcc2().Faded(0.14)),
				chip("传说 400", colGold(), colGold().Faded(0.14)),
				core.Spacer(),
				txt("7 种鱼 · 权重抽取（越稀有越难遇）", fs2xs, core.FontWeightNormal, colFaint()),
			),
		)
	})

	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4},
		header,
		track,
		muted("玩法：抛竿后在鱼漂越过绿色鱼讯窗口之前点「提竿」。窗口时机由 nsgo-game/gameloop 30Hz 固定步长推进；钓到的鱼按价值加金币并记录最大渔获。"),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			txt("当前鱼种：", fsXs, core.FontWeightNormal, colMuted),
			core.Text{ContentFunc: func() string {
				if cast.Get() && game.Fish != nil {
					return fmt.Sprintf("%s（%s）", game.Fish.Name, game.Fish.Rarity)
				}
				return "—"
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
		),
	)
}
