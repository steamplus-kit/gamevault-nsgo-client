// Package patches 解析补丁索引 patch-db.jsonl（每行一款游戏，口径对齐旧桌面端 lib/patches.ts）。
package patches

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

// RawPatch 是索引里的单条补丁。
type RawPatch struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Category    string   `json:"category"`
	Version     string   `json:"version"`
	URL         string   `json:"url"`
	AltURLs     []string `json:"altUrls"`
	SHA256      string   `json:"sha256"`
	Target      string   `json:"target"`
	StripRoot   bool     `json:"stripRoot"`
	Backup      bool     `json:"backup"`
	NeedsProxy  bool     `json:"needsProxy"`
	Cert        string   `json:"cert"`
	Enabled     bool     `json:"enabled"`
	PostNote    string   `json:"postNote"`
	Manual      bool     `json:"manual"`
	SourceLabel string   `json:"sourceLabel"`
}

// Game 是一款游戏及其补丁列表。
type Game struct {
	AppID   string     `json:"appid"`
	Name    string     `json:"name"`
	R18     bool       `json:"r18"`
	Patches []RawPatch `json:"patches"`
}

// Stat 是游戏中可用于列表的紧凑统计。
type Stat struct {
	AppID   string
	Name    string
	R18     bool
	Total   int
	Lang    int
	Zh      int
	Other   int
	Adult   int
	Patches []RawPatch
}

// IsZh 按补丁名识别汉化补丁（确定性规则：包含「汉化 / 中文 / 汉化组」或 chinese）。
func IsZh(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(name, "汉化") || strings.Contains(name, "中文") || strings.Contains(name, "简体") ||
		strings.Contains(name, "繁體") || strings.Contains(name, "繁体") || strings.Contains(n, "chinese")
}

// ParseIndex 解析 JSONL；返回游戏列表与被丢弃的坏行数。
func ParseIndex(data []byte) ([]Game, int) {
	games := make([]Game, 0, 2600)
	bad := 0
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var g Game
		if err := json.Unmarshal([]byte(line), &g); err != nil || g.AppID == "" || g.Name == "" {
			bad++
			continue
		}
		if g.Patches == nil {
			g.Patches = []RawPatch{}
		}
		games = append(games, g)
	}
	if err := sc.Err(); err != nil {
		bad++
	}
	return games, bad
}

// StatsFrom 汇总每款游戏的补丁统计。
func StatsFrom(games []Game) []Stat {
	out := make([]Stat, 0, len(games))
	for _, g := range games {
		st := Stat{AppID: g.AppID, Name: g.Name, R18: g.R18, Patches: g.Patches}
		for _, p := range g.Patches {
			st.Total++
			switch p.Category {
			case "language":
				st.Lang++
			case "r18":
				st.Adult++
			default:
				st.Other++
			}
			if IsZh(p.Name) {
				st.Zh++
			}
		}
		out = append(out, st)
	}
	return out
}

// CategoryLabel 返回补丁分类中文名。
func CategoryLabel(c string) string {
	switch c {
	case "language":
		return "语言/汉化"
	case "r18":
		return "私享内容"
	case "other":
		return "其他"
	case "":
		return "未分类"
	default:
		return c
	}
}

// TypeLabel 返回补丁包类型中文名。
func TypeLabel(t string) string {
	switch t {
	case "archive":
		return "压缩包"
	case "installer":
		return "安装包"
	case "":
		return "未知类型"
	default:
		return t
	}
}

// CertLabel 返回认证来源标签。
func CertLabel(c string) string {
	switch c {
	case "official":
		return "官方"
	case "vendor":
		return "厂商"
	case "":
		return ""
	default:
		return c
	}
}

// Filter 是补丁列表筛选条件。
type Filter struct {
	Query     string
	Category  string // all / language / other / r18
	ZhOnly    bool
	ShowAdult bool
}

// FilterStats 按条件过滤游戏统计（R18 游戏默认隐藏，需显式 ShowAdult）。
func FilterStats(stats []Stat, f Filter) []Stat {
	q := strings.ToLower(strings.TrimSpace(f.Query))
	out := make([]Stat, 0, len(stats))
	for _, s := range stats {
		if s.R18 && !f.ShowAdult {
			continue
		}
		if f.ZhOnly && s.Zh == 0 {
			continue
		}
		if f.Category == "language" && s.Lang == 0 {
			continue
		}
		if f.Category == "other" && s.Other == 0 {
			continue
		}
		if f.Category == "r18" && s.Adult == 0 {
			continue
		}
		if q != "" {
			hay := strings.ToLower(s.AppID + " " + s.Name)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// VisiblePatches 返回一款游戏对用户可见的补丁（R18 补丁只在 ShowAdult 时显示）。
func VisiblePatches(s Stat, showAdult bool) []RawPatch {
	out := make([]RawPatch, 0, len(s.Patches))
	for _, p := range s.Patches {
		if p.Category == "r18" && !showAdult {
			continue
		}
		if !p.Enabled {
			continue
		}
		out = append(out, p)
	}
	return out
}
