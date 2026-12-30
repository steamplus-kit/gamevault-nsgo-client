package view

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/spending"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

const spendingMaxStore = 5000 // 本机存储 5MiB 上限内的保守行数

func loadSpendingRecords(cx *core.Scope) []spending.Record {
	raw, ok := cx.Storage().GetItem(state.KeySpending)
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	var recs []spending.Record
	if json.Unmarshal([]byte(raw), &recs) != nil {
		return nil
	}
	return recs
}

func spendingPage(cx *core.Scope, st *state.State, back func()) base.NavPage {
	records := core.NewSignalFunc(cx, loadSpendingRecords(cx), func(a, b []spending.Record) bool { return slices.Equal(a, b) })
	msg := core.NewSignal(cx, "")

	source := ""
	if v, ok := cx.Storage().GetItem(state.KeySpendingSrc); ok {
		source = v
	}
	importedAt := ""
	if v, ok := cx.Storage().GetItem(state.KeySpendingAt); ok {
		importedAt = v
	}

	clearAll := func() {
		records.Set(nil)
		cx.Storage().RemoveItem(state.KeySpending)
		cx.Storage().RemoveItem(state.KeySpendingSrc)
		cx.Storage().RemoveItem(state.KeySpendingAt)
		source, importedAt = "", ""
		msg.Set("已清空本机消费记录")
	}

	importFiles := func() {
		cx.PickFiles(core.PickFilesOptions{
			Multiple: false, Limit: 1, Types: []string{".csv", ".json"}, TypesName: "消费记录 (CSV / JSON)",
			Title: "选择 Steam 消费记录（CSV / JSON）",
		}, func(files []core.File, err error) {
			if err != nil {
				msg.Set("选择文件失败：" + err.Error())
				return
			}
			if len(files) == 0 {
				return
			}
			f := files[0]
			go func() {
				var data []byte
				var rerr error
				switch {
				case f.Path != "":
					data, rerr = os.ReadFile(f.Path)
				case f.Opener != nil:
					rc, oerr := f.Opener()
					if oerr != nil {
						rerr = oerr
					} else {
						data, rerr = io.ReadAll(io.LimitReader(rc, 8<<20))
						_ = rc.Close()
					}
				default:
					rerr = fmt.Errorf("文件没有可读路径")
				}
				if rerr != nil {
					cx.Post(func() { msg.Set("读取文件失败：" + rerr.Error()) })
					return
				}
				res, perr := spending.ParseText(string(data), f.Name)
				if perr != nil {
					cx.Post(func() { msg.Set("解析失败：" + perr.Error()) })
					return
				}
				kept := res.Records
				truncated := 0
				if len(kept) > spendingMaxStore {
					truncated = len(kept) - spendingMaxStore
					kept = kept[:spendingMaxStore]
				}
				blob, _ := json.Marshal(kept)
				at := time.Now().Format(time.RFC3339)
				cx.Post(func() {
					if werr := cx.Storage().SetItem(state.KeySpending, string(blob)); werr != nil {
						msg.Set("写入本机存储失败：" + werr.Error())
						return
					}
					_ = cx.Storage().SetItem(state.KeySpendingSrc, f.Name)
					_ = cx.Storage().SetItem(state.KeySpendingAt, at)
					source, importedAt = f.Name, at
					records.Set(kept)
					text := fmt.Sprintf("已导入 %d 条记录（来源 %s，格式 %s，跳过坏行 %d）", len(kept), f.Name, res.Format, res.Skipped)
					if truncated > 0 {
						text += fmt.Sprintf("；超过 %d 条上限，截断 %d 条", spendingMaxStore, truncated)
					}
					msg.Set(text)
				})
			}()
		})
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			icon(lucide.Coins, 18, colGold(), ""),
			txt("消费分析", fsLg, core.FontWeightSemibold, colInk()),
			chip("数据只存本机 · 多币种不合并", colMuted, colMuted.Faded(0.1)),
			core.Spacer(),
			ui.Button{Text: "导入 CSV / JSON", Icon: lucide.Package, Size: ui.SizeSmall, TestID: "spending-import", OnPress: importFiles},
			ui.Button{Text: "清空记录", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "spending-clear", OnPress: clearAll},
		),
		muted("支持 Steam 购买历史 CSV（表头含 日期/条目/金额/类型/币种 等中英别名）或同字段 JSON 数组。识别不出格式会直接报错，不「尽量解析」；¥ 整数按日元、带小数按人民币；钱包充值/礼物不计支出；退款单列并从净额扣除。"),
		core.Show{When: func() bool { return msg.Get() != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{TestID: "spending-msg", ContentFunc: msg.Get, Style: core.Style{FontSize: fsSm, Color: colAccent}}
		}},
	)

	body := core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		recs := records.Get()
		children := []core.Node{header}
		if len(recs) == 0 {
			children = append(children, emptyCard(lucide.Coins, "尚未导入消费记录", "点「导入 CSV / JSON」选择 Steam 购买历史文件；数据只保存在本机，不上传。"))
			return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp3}, children...))
		}
		if source != "" {
			children = append(children, muted(fmt.Sprintf("当前来源：%s · 导入时间 %s · 共 %d 条记录", source, importedAt, len(recs))))
		}
		sums := spending.Summarize(recs)
		cards := make([]core.Node, 0, len(sums))
		for _, s := range sums {
			sum := s
			monthlyRows := []core.Node{}
			start := 0
			if len(sum.Monthly) > 12 {
				start = len(sum.Monthly) - 12
			}
			for _, m := range sum.Monthly[start:] {
				monthlyRows = append(monthlyRows, core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
					core.Text{Content: m.Key, Style: core.Style{Width: core.Pt(72), FontSize: fsXs, Color: colMuted}},
					txt("支出 "+spending.FormatMoney(m.Spent, sum.Currency), fsXs, core.FontWeightMedium, colInk()),
					txt("退款 "+spending.FormatMoney(m.Refunded, sum.Currency), fsXs, core.FontWeightNormal, colFaint()),
				))
			}
			topRows := []core.Node{}
			for _, t := range sum.Top {
				topRows = append(topRows, core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
					core.Text{Content: t.Title, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsSm, Color: colInk()}},
					txt(spending.FormatMoney(t.Amount, sum.Currency), fsSm, core.FontWeightMedium, colMuted),
				))
			}
			kindChips := []core.Node{}
			for _, k := range sum.Kinds {
				kindChips = append(kindChips, chip(fmt.Sprintf("%s %s ×%d", spending.KindLabel(k.Kind), spending.FormatMoney(k.Amount, sum.Currency), k.Count),
					colMuted, colMuted.Faded(0.1)))
			}
			cards = append(cards, core.VStack(cardStyle(),
				core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
					chip(sum.Currency, colAccent, colAccSoft()),
					txt("净支出", fsSm, core.FontWeightMedium, colMuted),
					core.Text{TestID: "spend-net-" + sum.Currency, Content: spending.FormatMoney(sum.Net, sum.Currency),
						Style: core.Style{FontSize: fsXl, FontWeight: core.FontWeightBold, Color: colInk()}},
					core.Spacer(),
					txt(fmt.Sprintf("%s 条记录 · %s ~ %s", fmt.Sprint(sum.Count), sum.FirstDate, sum.LastDate), fs2xs, core.FontWeightNormal, colFaint()),
				),
				core.HStack(core.Style{Gap: sp3, Wrap: core.Wrap, AlignItems: core.AlignCenter},
					txt("支出 "+spending.FormatMoney(sum.Spent, sum.Currency), fsSm, core.FontWeightMedium, colInk()),
					txt("退款 "+spending.FormatMoney(sum.Refunded, sum.Currency), fsSm, core.FontWeightMedium, colWarn()),
				),
				core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: kindChips},
				func() core.Node {
					if len(monthlyRows) == 0 {
						return core.Spacer()
					}
					return core.VStack(core.Style{Gap: 3},
						txt("月度（最多显示最近 12 个月）", fsSm, core.FontWeightSemibold, colInk()),
						core.VStack(core.Style{Gap: 3}, monthlyRows...),
					)
				}(),
				func() core.Node {
					if len(topRows) == 0 {
						return core.Spacer()
					}
					return core.VStack(core.Style{Gap: 3},
						txt("消费最高条目", fsSm, core.FontWeightSemibold, colInk()),
						core.VStack(core.Style{Gap: 3}, topRows...),
					)
				}(),
			))
		}
		children = append(children, core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3, AlignItems: core.AlignStart}, Children: cards})
		return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
			core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp3}, children...))
	})

	scroll := core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{body}}
	return navPage(cx, "消费分析", "page-spending", back, nil, scroll)
}
