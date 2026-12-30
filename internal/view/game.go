package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func gamePage(cx *core.Scope, st *state.State, appid uint32, nav *base.Nav[route], back func()) base.NavPage {
	var entry api.GameEntry
	found := false
	if lib, ok := st.Library.Get(); ok {
		for _, g := range lib {
			if g.AppID == appid {
				entry, found = g, true
				break
			}
		}
	}
	title := DisplayName(entry)
	if !found {
		title = fmt.Sprintf("AppID %d", appid)
	}

	src := func() (state.Config, bool) { c := st.Config.Get(); return c, true }
	ach := core.NewResource(cx, src,
		func(ctx context.Context, c state.Config, _ core.ResourceInfo) (api.GameAchievements, error) {
			return api.New(c.BaseURL, c.Token).Achievements(ctx, appid)
		})
	price := core.NewResource(cx, src,
		func(ctx context.Context, c state.Config, _ core.ResourceInfo) (api.PriceInfo, error) {
			return api.New(c.BaseURL, c.Token).PriceInfo(ctx, appid)
		})
	badges := core.NewResource(cx, src,
		func(ctx context.Context, c state.Config, _ core.ResourceInfo) (api.GameBadges, error) {
			return api.New(c.BaseURL, c.Token).Badges(ctx, appid)
		})

	openMsg := core.NewSignal(cx, "")
	itemsLimit := core.NewSignal(cx, 20)

	open := func(url string) {
		cx.OpenURL(url, func(opened bool) {
			if opened {
				openMsg.Set("已交给系统打开：" + url)
			} else {
				openMsg.Set("无法打开：" + url)
			}
		})
	}

	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				pad := pagePad(cx)
				children := []core.Node{
					gameHero(cx, entry, found, appid, open, openMsg),
				}
				// 成就
				children = append(children, achievementCard(cx, ach, itemsLimit))
				// 价格 + 卡牌/徽章（宽屏并排，窄屏堆叠）
				priceCard := priceCardNode(cx, price, open, openMsg)
				badgeCard := badgesCardNode(cx, badges, open, openMsg)
				children = append(children, core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp4, AlignItems: core.AlignStart},
					Children: []core.Node{
						core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(280), MinWidth: core.Pt(260)}, Children: []core.Node{priceCard}},
						core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(280), MinWidth: core.Pt(260)}, Children: []core.Node{badgeCard}},
					},
				})
				return core.View{
					Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
					Children: []core.Node{
						core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1100), Padding: core.All(pad), Gap: sp4}, children...),
					},
				}
			}),
		},
	}
	return navPage(cx, title, "page-game", back, nil, body)
}

func gameHero(cx *core.Scope, g api.GameEntry, found bool, appid uint32, open func(string), openMsg *core.Signal[string]) core.Node {
	if !found {
		g = api.GameEntry{AppID: appid}
	}
	name := DisplayName(g)
	cover := coverImage(ptrStr(g.CoverURL), name+" 封面",
		core.Style{Width: core.Pt(150), Height: core.Pt(225), CornerRadius: 12})
	info := []core.Node{
		core.Text{TestID: "game-title", Content: name, Style: core.Style{FontSize: fs2xl, FontWeight: core.FontWeightBold, Color: colInk()}},
	}
	// 副标题：另一个名字（英文名 / 中文名）与 AppID
	sub := fmt.Sprintf("AppID %d", g.AppID)
	if zh := ptrStr(g.NameZh); zh != "" && zh != name {
		sub = zh + " · " + sub
	} else if en := ptrStr(g.Name); en != "" && en != name {
		sub = en + " · " + sub
	}
	info = append(info, txt(sub, fsSm, core.FontWeightNormal, colMuted))

	chips := []core.Node{installedBadge(g.Installed)}
	if g.AppType != nil && *g.AppType != "" {
		chips = append(chips, chip(*g.AppType, colAccent, colAccSoft()))
	}
	if found && g.SizeOnDisk != nil {
		chips = append(chips, chip(SizeOnDisk(g.SizeOnDisk), colAccent, colAccSoft()))
	}
	chips = append(chips, chip("Steam 归属："+BoolTri(g.SteamOwned, "拥有", "明确没有"), colMuted, colMuted.Faded(0.1)))
	info = append(info, core.View{
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
		Children: chips,
	})

	kv := []core.Node{
		kvRow("游玩时长", Playtime(g.PlaytimeMinutes), PlaytimeColor(g.PlaytimeMinutes)),
		kvRow("最近游玩", LastPlayed(g.LastPlayedAt), colText),
		kvRow("安装目录", orUnknown(ptrStr(g.InstallDir)), colText),
		kvRow("磁盘占用", SizeOnDisk(g.SizeOnDisk), colText),
	}
	if !found {
		kv = append(kv, muted("库里没有这个 AppID 的条目：上方字段均为「未知」，成就会单独按 appid 读取。"))
	}
	info = append(info, core.VStack(core.Style{Gap: sp1}, kv...))

	actions := []core.Node{}
	if cx.Env().OS() != core.OSAndroid {
		gameID := g.AppID
		actions = append(actions, ui.Button{
			Text: "启动游戏", Icon: lucide.Play, Size: ui.SizeSmall, TestID: "launch-game",
			OnPress: func() {
				if u, ok := steamRunURL(uint64(gameID)); ok {
					open(u)
				} else {
					openMsg.Set("AppID 非法，无法拼装启动地址")
				}
			},
		})
	}
	actions = append(actions,
		ui.Button{Text: "Steam 商店", Icon: lucide.ArrowUpRight, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "open-store",
			OnPress: func() { open(fmt.Sprintf("https://store.steampowered.com/app/%d/", g.AppID)) }},
		ui.Button{Text: "社区中心", Icon: lucide.ArrowUpRight, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "open-community",
			OnPress: func() { open(fmt.Sprintf("https://steamcommunity.com/app/%d/", g.AppID)) }},
	)
	info = append(info, core.View{
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
		Children: actions,
	})
	info = append(info, core.Show{
		When: func() bool { return openMsg.Get() != "" },
		Then: func(*core.Scope) core.Node {
			return txtFunc(openMsg.Get, fsXs, core.FontWeightNormal, colMuted)
		},
	})

	return core.View{
		Style: cardStyle().Merge(core.Style{
			Direction: core.Row, Wrap: core.Wrap, Gap: sp5, AlignItems: core.AlignStart,
			Gradients: []core.Gradient{
				core.LinearGradient(135, colAccent.Faded(0.13), colAccent.Faded(0.03), core.Transparent),
			},
		}),
		Children: []core.Node{
			cover,
			core.VStack(core.Style{FlexGrow: 1, FlexBasis: core.Pt(260), MinWidth: core.Pt(220), Gap: sp3}, info...),
		},
	}
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return unknownText
	}
	return s
}

func resourceState(err error, loading bool, ok bool, retry func()) (core.Node, bool) {
	// ★ Resource 出错时会保留上一次的值：错误必须优先于缓存值展示，
	//   否则「保存了错误 token」后界面仍显示旧库（错把陈旧数据当现状）。
	if loading && !ok {
		return loadingCard("读取中…"), false
	}
	if err != nil {
		return errorCard(err, retry), false
	}
	return nil, ok
}

func achievementCard(cx *core.Scope, ach *core.Resource[api.GameAchievements], limitSig *core.Signal[int]) core.Node {
	loading := ach.Loading()
	data, ok := ach.Get()
	err := ach.Err()
	head := []core.Node{txt("成就", fsLg, core.FontWeightSemibold, colInk())}
	children := []core.Node{core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter}, head...)}
	if node, ready := resourceState(err, loading, ok, ach.Refetch); !ready {
		if node != nil {
			children = append(children, node)
		}
		return core.VStack(cardStyle(), children...)
	}

	// 汇总区：口径与 core 完全一致（available=false ≠ 没有成就；unlocked=nil = 未知）
	if !data.Available {
		children = append(children, core.HStack(core.Style{Gap: sp2, Wrap: core.Wrap, AlignItems: core.AlignCenter},
			chip("本机尚无成就缓存", colWarn(), colWarn().Faded(0.14)),
			core.Text{Content: "这是「未落盘」而不是「没有成就」。", Style: core.Style{FontSize: fsSm, Color: colMuted}},
		))
	} else if data.Unlocked == nil || !data.ProgressAvailable {
		children = append(children, core.HStack(core.Style{Gap: sp2, Wrap: core.Wrap, AlignItems: core.AlignCenter},
			chip("进度未知", colWarn(), colWarn().Faded(0.14)),
			txt(fmt.Sprintf("共 %d 条定义，但本机没有进度缓存（未知 ≠ 0%%）。", data.Total), fsSm, core.FontWeightNormal, colMuted),
		))
	} else {
		unlocked := *data.Unlocked
		children = append(children,
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				core.Text{TestID: "ach-summary", Content: fmt.Sprintf("已解锁 %d / %d", unlocked, data.Total),
					Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
				core.Spacer(),
				txt(fmt.Sprintf("%d%%", int(Percent(uint64(unlocked), uint64(data.Total))*100)), fsSm, core.FontWeightMedium, colAccent),
			),
			progressBar(Percent(uint64(unlocked), uint64(data.Total)), colAccent),
		)
	}
	if data.Note != nil && *data.Note != "" {
		children = append(children, txt(*data.Note, fsXs, core.FontWeightNormal, colFaint()))
	}

	if len(data.Items) == 0 {
		children = append(children, muted("没有可展示的成就条目。"))
		return core.VStack(cardStyle(), children...)
	}
	limit := limitSig.Get()
	if limit <= 0 {
		limit = 20
	}
	show := data.Items
	if len(show) > limit {
		show = show[:limit]
	}
	for _, it := range show {
		children = append(children, achievementRow(it))
	}
	if len(data.Items) > len(show) {
		children = append(children, core.HStack(core.Style{Padding: core.Edges{Top: sp2}},
			ui.Button{
				Text:    fmt.Sprintf("展开全部成就（还有 %d 条）", len(data.Items)-len(show)),
				Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "ach-more",
				OnPress: func() { limitSig.Set(len(data.Items)) },
			}))
	}
	return core.VStack(cardStyle(), children...)
}

func achievementRow(it api.AchievementItem) core.Node {
	unlocked := it.Unlocked != nil && *it.Unlocked
	unknown := it.Unlocked == nil
	// 隐藏成就未解锁（含未知）前不剧透名称与描述（AGENTS §3.13）
	masked := it.Hidden && !unlocked
	name := it.Name
	desc := it.Description
	if masked {
		name = "隐藏成就"
		desc = "尚未解锁，内容保密"
	}
	if name == "" {
		name = it.APIName
	}
	if desc == "" {
		desc = "（无描述）"
	}

	var thumb core.Node
	if masked {
		thumb = core.View{
			Style: core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 8, Background: colPanel2(),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{icon(lucide.Lock, 18, colFaint(), "")},
		}
	} else {
		url := ""
		if unlocked {
			url = ptrStr(it.IconURL)
		} else {
			url = ptrStr(it.IconGrayURL)
		}
		thumb = coverImage(url, name+" 图标", core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 8})
	}

	var status core.Node
	switch {
	case unknown:
		status = chip("进度未知", colFaint(), colFaint().Faded(0.12))
	case unlocked:
		status = chip("已解锁", colOK(), colOK().Faded(0.14))
		if it.UnlockTS != nil && *it.UnlockTS > 0 {
			status = core.VStack(core.Style{Gap: 2, AlignItems: core.AlignEnd},
				status, txt(UnixTime(it.UnlockTS), fs2xs, core.FontWeightNormal, colFaint()))
		}
	default:
		status = chip("未解锁", colMuted, colMuted.Faded(0.12))
	}

	nameColor := core.ColorText
	if masked {
		nameColor = colFaint()
	}
	return core.HStack(core.Style{
		Gap: sp3, AlignItems: core.AlignStart, Padding: core.Symmetric(sp2, 0),
		Borders: core.Edges{Top: 1}, BorderColor: colBorder.Faded(0.5),
	},
		thumb,
		core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1)},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				core.Text{Content: name, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: nameColor}},
				func() core.Node {
					if it.Hidden {
						return chip("隐藏", colGold(), colGold().Faded(0.14))
					}
					return core.Spacer()
				}(),
			),
			core.Text{Content: desc, MaxLines: 3, Style: core.Style{FontSize: fsXs, Color: colMuted}},
		),
		status,
	)
}

func priceCardNode(cx *core.Scope, res *core.Resource[api.PriceInfo], open func(string), _ *core.Signal[string]) core.Node {
	children := []core.Node{core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
		icon(lucide.Coins, 16, colGold(), ""),
		txt("价格", fsLg, core.FontWeightSemibold, colInk()),
	)}
	if node, ready := resourceState(res.Err(), res.Loading(), func() bool { _, ok := res.Get(); return ok }(), res.Refetch); !ready {
		if node != nil {
			children = append(children, node)
		}
		return core.VStack(cardStyle(), children...)
	}
	p, _ := res.Get()
	cur := Money(p.CurrentCents, p.CurrentCurrency)
	low := Money(p.HistoricalLowCents, p.HistoricalLowCurrency)
	rows := []core.Node{
		kvRow("当前价", cur, colInk()),
	}
	if p.DiscountPercent != nil && *p.DiscountPercent > 0 {
		rows = append(rows, kvRow("当前折扣", fmt.Sprintf("-%d%%", *p.DiscountPercent), colOK()))
	}
	rows = append(rows, kvRow("史低价", low, colInk()))
	if p.HistoricalLowCurrency != nil && p.CurrentCurrency != nil && *p.HistoricalLowCurrency != *p.CurrentCurrency {
		rows = append(rows, txt("※ 当前价与史低币种不同，分开标注，不做汇率换算。", fs2xs, core.FontWeightNormal, colFaint()))
	}
	rows = append(rows, kvRow("史低时间", UnixTime(p.HistoricalLowAt), colMuted))
	if p.Note != nil && *p.Note != "" {
		rows = append(rows, txt(*p.Note, fsXs, core.FontWeightNormal, colFaint()))
	}
	rows = append(rows, core.HStack(core.Style{Padding: core.Edges{Top: sp1}},
		ui.Button{Text: "查看商店页", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() {
			open(fmt.Sprintf("https://store.steampowered.com/app/%d/", p.AppID))
		}},
	))
	children = append(children, rows...)
	return core.VStack(cardStyle(), children...)
}

func badgesCardNode(cx *core.Scope, res *core.Resource[api.GameBadges], open func(string), _ *core.Signal[string]) core.Node {
	children := []core.Node{core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
		icon(lucide.Star, 16, colGold(), ""),
		txt("卡牌与徽章", fsLg, core.FontWeightSemibold, colInk()),
	)}
	ok := false
	if _, has := res.Get(); has {
		ok = true
	}
	if node, ready := resourceState(res.Err(), res.Loading(), ok, res.Refetch); !ready {
		if node != nil {
			children = append(children, node)
		}
		return core.VStack(cardStyle(), children...)
	}
	b, _ := res.Get()
	rows := []core.Node{
		kvRow("集换式卡牌", BoolTri(b.HasCards, "支持", "不支持"), colText),
		kvRow("Steam 成就", BoolTri(b.HasAchievements, "支持", "不支持"), colText),
		kvRow("商店成就数", func() string {
			if b.AchievementsTotal == nil {
				return unknownText
			}
			return fmt.Sprintf("%d", *b.AchievementsTotal)
		}(), colText),
	}
	if len(b.Categories) > 0 {
		chips := make([]core.Node, 0, len(b.Categories)+1)
		chips = append(chips, txt("商店分类", fsSm, core.FontWeightMedium, colMuted))
		for i, c := range b.Categories {
			if i >= 6 {
				break
			}
			chips = append(chips, chip(c, colMuted, colMuted.Faded(0.1)))
		}
		rows = append(rows, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp1, AlignItems: core.AlignCenter}, Children: chips})
	}
	if b.Note != nil && *b.Note != "" {
		rows = append(rows, txt(*b.Note, fsXs, core.FontWeightNormal, colFaint()))
	}
	rows = append(rows, txt("徽章等级 / 卡牌持有数属于账号级社区数据，需要 Steam 登录态，本客户端不登录、不猜测。", fs2xs, core.FontWeightNormal, colFaint()))
	btns := []core.Node{}
	if b.CardsURL != "" {
		btns = append(btns, ui.Button{Text: "卡牌 / 徽章社区页", Icon: lucide.ArrowUpRight, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			OnPress: func() { open(b.CardsURL) }})
	}
	if b.AchievementsURL != "" {
		btns = append(btns, ui.Button{Text: "成就社区页", Icon: lucide.ArrowUpRight, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			OnPress: func() { open(b.AchievementsURL) }})
	}
	if len(btns) > 0 {
		rows = append(rows, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, Padding: core.Edges{Top: sp1}}, Children: btns})
	}
	children = append(children, rows...)
	return core.VStack(cardStyle(), children...)
}
