package view

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var knownSources = []string{"epic", "xbox", "gog", "ea", "ubisoft"}

func platformSource(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	for _, k := range knownSources {
		if s == k {
			return s
		}
	}
	return "other"
}

func filterPlatforms(list []api.PlatformEntry, query, source string) []api.PlatformEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]api.PlatformEntry, 0, len(list))
	for _, p := range list {
		if source != "" && source != "all" && platformSource(p.Source) != source {
			continue
		}
		if q != "" {
			hay := strings.ToLower(p.Title + " " + p.Source + " " + p.SourceID + " " + ptrStr(p.SteamMatchName))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

func platformsPage(cx *core.Scope, st *state.State, nav *base.Nav[route]) base.NavPage {
	pad := pagePad(cx)
	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pad), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{
			Value:       st.PlatformSearch.Get,
			OnChange:    st.PlatformSearch.Set,
			Placeholder: "搜索平台条目标题 / Source ID",
			TestID:      "platform-search",
			Label:       "搜索多平台条目",
			Style:       core.Style{Width: core.Pct(100)},
		},
		core.View{
			Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3, AlignItems: core.AlignCenter},
			Children: []core.Node{
				ui.Tabs[string]{
					Options: []ui.Option[string]{
						{Value: "all", Label: "全部"},
						{Value: "epic", Label: "Epic"},
						{Value: "xbox", Label: "Xbox"},
						{Value: "gog", Label: "GOG"},
						{Value: "ea", Label: "EA"},
						{Value: "ubisoft", Label: "Ubisoft"},
						{Value: "other", Label: "其他"},
					},
					Size:     ui.SizeSmall,
					Value:    st.PlatformSource.Get,
					OnChange: func(v string) { st.PlatformSource.Set(v); st.PlatformLimit.Set(state.PlatformPageSize) },
					Label:    "平台来源",
					TestID:   "platform-source",
				},
				core.Spacer(),
				core.Text{TestID: "platform-count", ContentFunc: func() string {
					list, ok := st.Platforms.Get()
					if !ok {
						return ""
					}
					n := len(filterPlatforms(list, st.PlatformSearch.Get(), st.PlatformSource.Get()))
					return fmt.Sprintf("共 %d 条 · 匹配 %d", len(list), n)
				}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			},
		},
	)

	content := core.View{
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node { return platformsContent(cx, st, nav) }),
		},
	}
	body := core.VStack(core.Style{FlexGrow: 1}, toolbar, content)
	return navPage(cx, "多平台", "page-platforms", nil, nil, body)
}

func platformsContent(cx *core.Scope, st *state.State, nav *base.Nav[route]) core.Node {
	list, ok := st.Platforms.Get()
	err := st.Platforms.Err()
	pad := pagePad(cx)
	if err != nil {
		return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, st.Platforms.Refetch))
	}
	if st.Platforms.Loading() && !ok {
		return loadingCard("读取多平台条目…")
	}
	if len(list) == 0 {
		return core.VStack(core.Style{Padding: core.All(pad)},
			emptyCard(lucide.Compass, "没有多平台条目", "确认 localapi 已配置对应平台的数据源（如 GV_GOG_USERNAME 或设置页的 GOG 用户名）。"))
	}

	// 汇总条（所有来源计数）
	counts := map[string]int{}
	for _, p := range list {
		counts[platformSource(p.Source)]++
	}
	summaryChips := []core.Node{}
	for _, s := range knownSources {
		if counts[s] > 0 {
			summaryChips = append(summaryChips, chip(fmt.Sprintf("%s %d", PlatformSourceLabel(s), counts[s]), PlatformSourceColor(s), PlatformSourceColor(s).Faded(0.14)))
		}
	}
	if counts["other"] > 0 {
		summaryChips = append(summaryChips, chip(fmt.Sprintf("其他 %d", counts["other"]), colMuted, colMuted.Faded(0.12)))
	}

	filtered := filterPlatforms(list, st.PlatformSearch.Get(), st.PlatformSource.Get())
	if len(filtered) == 0 {
		return core.VStack(core.Style{Padding: core.All(pad), Gap: sp3},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2}, Children: summaryChips},
			emptyCard(lucide.Compass, "没有匹配的条目", "换一个搜索词或来源筛选。"),
		)
	}
	limit := st.PlatformLimit.Get()
	if limit < state.PlatformPageSize {
		limit = state.PlatformPageSize
	}
	shown := filtered
	if len(shown) > limit {
		shown = shown[:limit]
	}

	rows := core.List{
		Count:         func() int { return len(shown) },
		Key:           func(i int) any { return shown[i].MediaKey },
		EstimatedSize: 96,
		Style:         core.Style{FlexGrow: 1, Padding: core.Edges{Left: pad, Right: pad, Top: sp3, Bottom: sp3}},
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				i := row.Index()
				if i < 0 || i >= len(shown) {
					return core.Spacer()
				}
				return platformRow(shown[i], nav)
			})
		},
	}

	children := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, Padding: core.Edges{Left: pad, Right: pad, Top: sp3}}, Children: summaryChips},
		core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{rows}},
	}
	if len(shown) < len(filtered) {
		children = append(children, core.VStack(core.Style{Padding: core.Symmetric(sp3, 0), AlignItems: core.AlignCenter},
			ui.Button{Text: fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(filtered)),
				Variant: ui.ButtonSecondary, TestID: "platform-more",
				OnPress: func() { st.PlatformLimit.Set(limit + state.PlatformPageSize) }}))
	}
	return core.VStack(core.Style{FlexGrow: 1}, children...)
}

func ownedLabels(owned *bool) (string, core.Color) {
	if owned == nil {
		return "平台拥有态未知（不等于已拥有）", colWarn()
	}
	if *owned {
		return "平台侧已拥有", colOK()
	}
	return "平台侧明确未拥有", colMuted
}

func steamOwnedLabel(p api.PlatformEntry) (string, core.Color) {
	if p.SteamOwned == nil {
		return "Steam 归属未知（标题未匹配 ≠ 未拥有）", colWarn()
	}
	if *p.SteamOwned {
		label := "也在 Steam 库里"
		if p.SteamMatchName != nil && *p.SteamMatchName != "" {
			label += "：" + *p.SteamMatchName
		}
		if p.SteamAppID != nil {
			label += fmt.Sprintf(" (#%d)", *p.SteamAppID)
		}
		return label, colOK()
	}
	return "不在 Steam 库里（按 appid 判定）", colMuted
}

func platformRow(p api.PlatformEntry, nav *base.Nav[route]) core.Node {
	src := platformSource(p.Source)
	srcColor := PlatformSourceColor(src)
	ownedText, ownedColor := ownedLabels(p.Owned)
	steamText, steamColor := steamOwnedLabel(p)

	meta := []core.Node{
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			chip(PlatformSourceLabel(p.Source), srcColor, srcColor.Faded(0.16)),
			chip(ownedText, ownedColor, ownedColor.Faded(0.12)),
			chip("时长 "+Playtime(p.PlaytimeMinutes), colMuted, colMuted.Faded(0.1)),
		),
		txt(steamText, fsXs, core.FontWeightNormal, steamColor),
	}

	onPress := func() {}
	label := "查看 " + p.Title
	if p.SteamAppID != nil {
		id := *p.SteamAppID
		onPress = func() { nav.Push(route{Name: "game", AppID: id}) }
	}

	row := pressableCard(
		"platform-"+src+"-"+p.SourceID,
		label,
		onPress,
		core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3,
			Padding: core.All(sp2), CornerRadius: 10, Margin: core.Edges{Bottom: sp2},
			Background: colSurface, BorderWidth: 1, BorderColor: colBorder.Faded(0.6),
		},
		coverImage(ptrStr(p.CoverURL), p.Title+" 封面", core.Style{Width: core.Pt(56), Height: core.Pt(80), CornerRadius: 8}),
		core.VStack(core.Style{Gap: 3, FlexGrow: 1, FlexShrink: core.Shrink(1)},
			core.Text{Content: p.Title, MaxLines: 2, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
			txt("Source ID："+p.SourceID, fs2xs, core.FontWeightNormal, colFaint()),
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: meta},
		),
		func() core.Node {
			if p.SteamAppID != nil {
				return icon(lucide.ChevronLeft, 14, colFaint(), "")
			}
			return core.Spacer()
		}(),
	)
	return row
}
