// Package delisted 解析绝版/已移除应用索引（口径对齐旧桌面端 lib/delisted.ts）。
// 「不可购买/已封禁/免费不可用/未发售/仅实体版/预购独占/测试应用」都不等于「已下架」；
// 只有 cats[0]（Delisted）才算已下架；索引里没有的 appid = 未知，不是「在售」。
package delisted

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Cat 是索引里的分类（[en, zh]）。
type Cat struct{ En, Zh string }

// Entry 是一款游戏在索引里的条目。
type Entry struct {
	CI    int
	En    string
	Label string
	Date  string // YYYY-MM-DD；索引没给就是空串，绝不编造
}

// Badge 返回短角标（无条目返回空串）。
func (e Entry) Badge() string {
	if e.Label != "" {
		return e.Label
	}
	if e.En != "" {
		return e.En
	}
	return "已移除"
}

// Detail 返回带日期的详情文案。
func (e Entry) Detail() string {
	if e.Date == "" {
		return e.Badge()
	}
	return e.Badge() + " · " + e.Date
}

// IsGone 商店侧是否已经拿不到（下架/不可购买/已封禁/免费不可用）。
func (e Entry) IsGone() bool { return e.CI >= 0 && e.CI <= 3 }

// Index 是解析后的索引。
type Index struct {
	Cats []Cat
	Map  map[string]Entry
	Bad  int
}

func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return ""
}

func normAppid(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 10 {
		return ""
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return ""
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n == 0 {
		return ""
	}
	return s
}

// Parse 解析 delisted-index.json（v=1）。
func Parse(raw []byte) (*Index, error) {
	var doc struct {
		V     json.RawMessage   `json:"v"`
		Cats  []json.RawMessage `json:"cats"`
		Games []json.RawMessage `json:"games"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("绝版索引 JSON 解析失败：%w", err)
	}
	if text(doc.V) != "1" {
		return nil, fmt.Errorf("绝版索引版本不认识（v=%s）", text(doc.V))
	}
	if len(doc.Cats) == 0 || doc.Games == nil {
		return nil, fmt.Errorf("绝版索引缺 cats / games")
	}
	idx := &Index{Map: map[string]Entry{}}
	for _, c := range doc.Cats {
		var pair []string
		if json.Unmarshal(c, &pair) == nil {
			en := ""
			if len(pair) > 0 {
				en = pair[0]
			}
			zh := en
			if len(pair) > 1 && pair[1] != "" {
				zh = pair[1]
			}
			idx.Cats = append(idx.Cats, Cat{En: en, Zh: zh})
			continue
		}
		s := text(c)
		idx.Cats = append(idx.Cats, Cat{En: s, Zh: s})
	}
	for _, rowRAW := range doc.Games {
		var row []json.RawMessage
		if json.Unmarshal(rowRAW, &row) != nil || len(row) < 2 {
			idx.Bad++
			continue
		}
		appid := normAppid(text(row[0]))
		ci, err := strconv.Atoi(strings.TrimSpace(text(row[1])))
		if appid == "" || err != nil || ci < 0 || ci >= len(idx.Cats) {
			idx.Bad++
			continue
		}
		date := ""
		if len(row) > 2 {
			date = text(row[2])
			if len(date) > 10 {
				date = date[:10]
			}
		}
		cat := idx.Cats[ci]
		idx.Map[appid] = Entry{CI: ci, En: cat.En, Label: cat.Zh, Date: date}
	}
	return idx, nil
}

// Lookup 查询一款游戏；找不到返回 (zero,false) —— 未知 ≠ 在售。
func Lookup(idx *Index, appid uint32) (Entry, bool) {
	if idx == nil || appid == 0 {
		return Entry{}, false
	}
	e, ok := idx.Map[strconv.FormatUint(uint64(appid), 10)]
	return e, ok
}
