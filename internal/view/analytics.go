package view

import (
	"fmt"
	"sort"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func analyticsPage(cx *core.Scope, st *state.State, back func()) base.NavPage {
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				pad := pagePad(cx)
				lib, ok := st.Library.Get()
				if err := st.Library.Err(); err != nil {
					return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, st.Library.Refetch))
				}
				if st.Library.Loading() && !ok {
					return loadingCard("计算数据分析…")
				}
				if len(lib) == 0 {
					return core.VStack(core.Style{Padding: core.All(pad)},
						emptyCard(lucide.ChartColumn, "没有可分析的游戏", "先让游戏库读取成功。"))
				}
				return analyticsBody(cx, lib, cx.Now(), pad)
			}),
		},
	}
	return navPage(cx, "数据分析", "page-analytics", back, nil, body)
}

func analyticsBody(cx *core.Scope, lib []api.GameEntry, now time.Time, pad core.Points) core.Node {
	var known []api.GameEntry
	var sum uint64
	unknown := 0
	for _, g := range lib {
		if g.PlaytimeMinutes == nil {
			unknown++
			continue
		}
		sum += *g.PlaytimeMinutes
		known = append(known, g)
	}

	avgVal := unknownText
	if len(known) > 0 {
		avg := sum / uint64(len(known))
		avgVal = Playtime(&avg)
	}
	totalVal := unknownText
	if len(known) > 0 {
		totalVal = Playtime(&sum)
	}

	kpis := core.View{
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3},
		Children: []core.Node{
			kpiTile("analytics-total", "累计时长", totalVal, fmt.Sprintf("基于 %d 款有时长记录的游戏", len(known)), lucide.Clock, colAccent),
			kpiTile("analytics-avg", "平均时长", avgVal, "只对已知时长求平均", lucide.ChartColumn, colAcc2()),
			kpiTile("analytics-known", "有记录", fmt.Sprintf("%d", len(known)), "playtimeMinutes 非 null", lucide.Library, colOK()),
			kpiTile("analytics-unknown", "无记录", fmt.Sprintf("%d", unknown), "未知 ≠ 0，不计入统计", lucide.CircleAlert, colWarn()),
		},
	}

	children := []core.Node{
		txt("数据分析", fsXl, core.FontWeightBold, colInk()),
		txt("全部指标由本机游戏库实时计算；拿不到的字段保持「未知」，绝不补 0。", fsSm, core.FontWeightNormal, colMuted),
		kpis,
	}

	// Top 10 游玩时长
	sort.SliceStable(known, func(i, j int) bool { return *known[i].PlaytimeMinutes > *known[j].PlaytimeMinutes })
	top := known
	if len(top) > 10 {
		top = top[:10]
	}
	if len(top) > 0 {
		maxMin := *top[0].PlaytimeMinutes
		rows := make([]core.Node, 0, len(top))
		for i, g := range top {
			ratio := Percent(*g.PlaytimeMinutes, maxMin)
			rows = append(rows, core.VStack(core.Style{Gap: 4},
				core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
					txt(fmt.Sprintf("%d", i+1), fsSm, core.FontWeightBold, colAccent),
					core.Text{Content: DisplayName(g), MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsBase, Color: colInk()}},
					txt(Playtime(g.PlaytimeMinutes), fsSm, core.FontWeightMedium, colMuted),
				),
				progressBar(ratio, colChart(i)),
			))
		}
		children = append(children, sectionCard("游玩时长 Top 10", nil, rows...))
	} else {
		children = append(children, sectionCard("游玩时长 Top 10", nil, muted("没有时长记录，无法排名。")))
	}

	// 时长分布
	buckets := []struct {
		label string
		min   uint64
		max   uint64
	}{
		{"< 1 小时（含 0）", 0, 59},
		{"1–10 小时", 60, 599},
		{"10–50 小时", 600, 2999},
		{"50–100 小时", 3000, 5999},
		{"≥ 100 小时", 6000, ^uint64(0)},
	}
	counts := make([]int, len(buckets))
	for _, g := range known {
		v := *g.PlaytimeMinutes
		for i, b := range buckets {
			if v >= b.min && v <= b.max {
				counts[i]++
				break
			}
		}
	}
	maxCount := 1
	for _, c := range counts {
		if c > maxCount {
			maxCount = c
		}
	}
	var bucketRows []core.Node
	for i, b := range buckets {
		bucketRows = append(bucketRows, core.VStack(core.Style{Gap: 4},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				core.Text{Content: b.label, Style: core.Style{FlexGrow: 1, FontSize: fsSm, Color: colInk()}},
				txt(fmt.Sprintf("%d 款", counts[i]), fsSm, core.FontWeightMedium, colMuted),
			),
			progressBar(float32(counts[i])/float32(maxCount), colChart(i+1)),
		))
	}
	children = append(children, sectionCard("游玩时长分布", nil, bucketRows...))

	// 近 12 个月最近游玩
	monthCounts := map[string]int{}
	for _, g := range lib {
		t := LastPlayedTime(g.LastPlayedAt)
		if t.IsZero() {
			continue
		}
		monthCounts[t.Local().Format("2006-01")]++
	}
	type monthStat struct {
		key   string
		count int
	}
	var months []monthStat
	cursor := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	for i := 0; i < 12; i++ {
		key := cursor.Format("2006-01")
		months = append(months, monthStat{key: key, count: monthCounts[key]})
		cursor = cursor.AddDate(0, -1, 0)
	}
	maxMonth := 1
	for _, m := range months {
		if m.count > maxMonth {
			maxMonth = m.count
		}
	}
	var monthRows []core.Node
	for _, m := range months {
		monthRows = append(monthRows, core.VStack(core.Style{Gap: 3},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				core.Text{Content: m.key, Style: core.Style{FlexGrow: 1, FontSize: fsSm, Color: colInk()}},
				txt(fmt.Sprintf("%d 款", m.count), fsSm, core.FontWeightMedium, colMuted),
			),
			progressBar(float32(m.count)/float32(maxMonth), colAccent),
		))
	}
	children = append(children, sectionCard("近 12 个月最近游玩（按 lastPlayedAt 月份）", nil, monthRows...))

	return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
		core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp4}, children...))
}
