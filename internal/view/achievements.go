package view

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

const summaryBatch = 200

func achievementsPage(cx *core.Scope, st *state.State, nav *base.Nav[route]) base.NavPage {
	pad := pagePad(cx)

	// 汇总资源：source 是「配置 + 刷新批次 + 库里的 appid 列表」的值快照
	//（可比较、且 fetch 不读信号 —— 信号只能在引擎 goroutine 上读）。
	type achSource struct {
		base, token, ids string
		tick             uint64
	}
	summaries := core.NewResource(cx,
		func() (achSource, bool) {
			lib, ok := st.Library.Get()
			if !ok || st.Library.Err() != nil || len(lib) == 0 {
				return achSource{}, false
			}
			c := st.Config.Get()
			tick := st.RefreshTick.Get()
			ids := make([]string, 0, len(lib))
			for _, g := range lib {
				if g.AppID > 0 {
					ids = append(ids, strconv.FormatUint(uint64(g.AppID), 10))
				}
			}
			// 配置 / 手动刷新变化时强制重新扫描（source 值变化触发 Resource 重载）
			return achSource{base: c.BaseURL, token: c.Token, ids: strings.Join(ids, ","), tick: tick}, len(ids) > 0
		},
		func(ctx context.Context, src achSource, _ core.ResourceInfo) ([]api.AchievementSummary, error) {
			client := api.New(src.base, src.token)
			parts := strings.Split(src.ids, ",")
			out := make([]api.AchievementSummary, 0, len(parts))
			for start := 0; start < len(parts); start += summaryBatch {
				end := start + summaryBatch
				if end > len(parts) {
					end = len(parts)
				}
				batch := make([]uint32, 0, end-start)
				for _, p := range parts[start:end] {
					if v, err := strconv.ParseUint(p, 10, 32); err == nil && v > 0 {
						batch = append(batch, uint32(v))
					}
				}
				got, err := client.AchievementSummaries(ctx, batch)
				if err != nil {
					return nil, err
				}
				out = append(out, got...)
			}
			return out, nil
		})

	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pad), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{
			Value:       st.AchievementQuery.Get,
			OnChange:    st.AchievementQuery.Set,
			Placeholder: "搜索游戏名 / AppID",
			TestID:      "achievements-search",
			Label:       "搜索成就",
			Style:       core.Style{Width: core.Pct(100)},
		},
		core.Text{TestID: "achievements-count", ContentFunc: func() string {
			if summaries.Err() != nil {
				return ""
			}
			sums, ok := summaries.Get()
			if !ok {
				return ""
			}
			n := 0
			for _, s := range sums {
				if s.Available {
					n++
				}
			}
			return fmt.Sprintf("已扫描 %d 款 · 本机有成就定义 %d 款", len(sums), n)
		}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
	)

	content := core.View{
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				lib, libOK := st.Library.Get()
				if err := st.Library.Err(); err != nil {
					return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
				}
				if st.Library.Loading() && !libOK {
					return loadingCard("读取本机游戏库…")
				}
				if len(lib) == 0 {
					return core.VStack(core.Style{Padding: core.All(pad)},
						emptyCard(lucide.Trophy, "没有可统计的游戏", "先确认 Steam 库读取正常（概览页 / 游戏库页）。"))
				}
				sums, ok := summaries.Get()
				if err := summaries.Err(); err != nil {
					return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, summaries.Refetch))
				}
				if summaries.Loading() && !ok {
					return loadingCard("扫描本机成就缓存…")
				}
				return achievementsList(cx, st, lib, sums, nav, pad)
			}),
		},
	}

	body := core.VStack(core.Style{FlexGrow: 1}, toolbar, content)
	return navPage(cx, "成就中心", "page-achievements", nil, nil, body)
}

func achievementsList(cx *core.Scope, st *state.State, lib []api.GameEntry, sums []api.AchievementSummary, nav *base.Nav[route], pad core.Points) core.Node {
	byID := make(map[uint32]api.GameEntry, len(lib))
	for _, g := range lib {
		byID[g.AppID] = g
	}
	q := strings.ToLower(strings.TrimSpace(st.AchievementQuery.Get()))
	rows := make([]api.AchievementSummary, 0, len(sums))
	for _, s := range sums {
		if q != "" {
			name := DisplayNameFrom(s.AppID, byID[s.AppID].NameZh, byID[s.AppID].Name)
			hay := strings.ToLower(fmt.Sprintf("%s %d", name, s.AppID))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		rows = append(rows, s)
	}
	// 排序：有进度（已解锁降序）→ 有定义无进度 → 无缓存；同组按 appid。
	rank := func(s api.AchievementSummary) int {
		if s.Available && s.Unlocked != nil && s.Total > 0 {
			return 0
		}
		if s.Available {
			return 1
		}
		return 2
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		if rank(a) == 0 {
			ra := Percent(uint64(*a.Unlocked), uint64(a.Total))
			rb := Percent(uint64(*b.Unlocked), uint64(b.Total))
			if ra != rb {
				return ra > rb
			}
		}
		return a.AppID < b.AppID
	})
	if len(rows) == 0 {
		return core.VStack(core.Style{Padding: core.All(pad)},
			emptyCard(lucide.Trophy, "没有匹配的成就条目", "换一个搜索词试试。"))
	}
	limit := st.AchievementLimit.Get()
	if limit < state.AchievementPageSize {
		limit = state.AchievementPageSize
	}
	shown := rows
	if len(shown) > limit {
		shown = shown[:limit]
	}

	list := core.List{
		Count:         func() int { return len(shown) },
		Key:           func(i int) any { return shown[i].AppID },
		EstimatedSize: 84,
		Style:         core.Style{FlexGrow: 1, Padding: core.Edges{Left: pad, Right: pad, Top: sp3, Bottom: sp3}},
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				i := row.Index()
				if i < 0 || i >= len(shown) {
					return core.Spacer()
				}
				s := shown[i]
				g, has := byID[s.AppID]
				name := DisplayNameFrom(s.AppID, g.NameZh, g.Name)
				var coverURL string
				if has {
					coverURL = ptrStr(g.CoverURL)
				}
				return achievementListRow(s, name, coverURL, nav)
			})
		},
	}
	children := []core.Node{core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{list}}}
	if len(shown) < len(rows) {
		children = append(children, core.VStack(core.Style{Padding: core.Symmetric(sp3, 0), AlignItems: core.AlignCenter},
			ui.Button{Text: fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(rows)),
				Variant: ui.ButtonSecondary, TestID: "achievements-more",
				OnPress: func() { st.AchievementLimit.Set(limit + state.AchievementPageSize) }}))
	}
	return core.VStack(core.Style{FlexGrow: 1}, children...)
}

func achievementListRow(s api.AchievementSummary, name, coverURL string, nav *base.Nav[route]) core.Node {
	var right core.Node
	if s.Available && s.Unlocked != nil && s.ProgressAvailable {
		unlocked := *s.Unlocked
		right = core.VStack(core.Style{Width: core.Pt(120), Gap: 4, AlignItems: core.AlignEnd},
			txt(fmt.Sprintf("已解锁 %d / %d", unlocked, s.Total), fsSm, core.FontWeightSemibold, colInk()),
			progressBar(Percent(uint64(unlocked), uint64(s.Total)), colAccent),
		)
	} else if s.Available {
		right = chip("进度未知", colWarn(), colWarn().Faded(0.14))
	} else {
		right = chip("本机无成就缓存", colMuted, colMuted.Faded(0.12))
	}
	sub := fmt.Sprintf("AppID %d", s.AppID)
	if s.Available {
		sub += fmt.Sprintf(" · 共 %d 条定义", s.Total)
	}
	if s.Available && s.Unlocked == nil {
		sub += " · 进度未知（不是 0%）"
	}
	id := s.AppID
	return pressableCard(
		fmt.Sprintf("ach-row-%d", id),
		"查看 "+name,
		func() { nav.Push(route{Name: "game", AppID: id}) },
		core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3,
			Padding: core.All(sp2), CornerRadius: 10, Margin: core.Edges{Bottom: sp1},
			Background: colSurface, BorderWidth: 1, BorderColor: colBorder.Faded(0.6),
		},
		coverImage(coverURL, name+" 封面", core.Style{Width: core.Pt(44), Height: core.Pt(64), CornerRadius: 6}),
		core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1)},
			core.Text{Content: name, MaxLines: 1, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: colInk()}},
			txt(sub, fsXs, core.FontWeightNormal, colMuted),
		),
		right,
	)
}
