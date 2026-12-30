// Package spending 解析消费记录（Steam 购买历史 CSV / JSON）并按币种汇总。
// 纪律：识别不出格式就报错（绝不「尽量解析」）；多币种不合并；识别不出币种记「未知」。
package spending

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Kind 是消费类型。
type Kind string

const (
	KindPurchase Kind = "purchase"
	KindRefund   Kind = "refund"
	KindWallet   Kind = "wallet"
	KindMarket   Kind = "market"
	KindGift     Kind = "gift"
	KindIngame   Kind = "ingame"
	KindOther    Kind = "other"
)

// KindLabel 返回类型中文名。
func KindLabel(k Kind) string {
	switch k {
	case KindPurchase:
		return "购买"
	case KindRefund:
		return "退款"
	case KindWallet:
		return "钱包/充值"
	case KindMarket:
		return "市场"
	case KindGift:
		return "礼物/赠送"
	case KindIngame:
		return "游戏内消费"
	default:
		return "其他"
	}
}

// Record 是一条消费记录。
type Record struct {
	Date     string  `json:"date"` // YYYY-MM-DD
	Title    string  `json:"title"`
	Amount   float64 `json:"amount"` // 正数；方向看 Kind
	Currency string  `json:"currency"`
	Type     string  `json:"type"`
	Kind     Kind    `json:"kind"`
}

// ParseResult 是解析结果。
type ParseResult struct {
	Records []Record
	Format  string // csv / json
	Skipped int
}

// ParseError 带稳定错误码。
type ParseError struct {
	Code   string
	Detail string
}

func (e *ParseError) Error() string { return e.Code + ": " + e.Detail }

const maxRows = 100_000

// ParseText 按首字符分派 JSON / CSV。
func ParseText(text, filename string) (*ParseResult, error) {
	if strings.TrimSpace(text) == "" {
		return nil, &ParseError{"empty_file", "文件是空的"}
	}
	head := strings.TrimSpace(text)[0]
	if head == '[' || head == '{' {
		return parseJSON(text)
	}
	return parseCSV(text)
}

var headerAliases = map[string][]string{
	"date":     {"date", "日期", "日期时间", "时间", "date/time", "订单日期", "购买日期"},
	"title":    {"条目", "物品", "内容", "商品", "游戏", "产品", "描述", "项目", "item", "title", "name", "description", "product", "detail"},
	"amount":   {"合计", "金额", "花费", "总价", "支出", "amount", "price", "total", "cost"},
	"type":     {"类型", "操作", "种类", "分类", "type", "category", "action"},
	"currency": {"币种", "货币", "currency"},
}

func normHeader(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), ""))
}

func matchField(header string) string {
	n := normHeader(header)
	for field, list := range headerAliases {
		for _, a := range list {
			if n == normHeader(a) {
				return field
			}
		}
	}
	return ""
}

// ParseAnyDate 接受 YYYY-M-D / YYYY/M/D / YYYY.M.D / YYYY年M月D日 / ISO8601。
func ParseAnyDate(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	layouts := []string{
		"2006-1-2", "2006/1/2", "2006.1.2", "2006年1月2日", "2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02", time.RFC3339,
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// ParseAmount 解析金额文本（去千分位/货币符号）；返回正数金额与识别到的币种线索。
func ParseAmount(raw string) (amount float64, symbolCurrency string, ok bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, "", false
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = strings.TrimSpace(s[1:])
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg = true
		s = strings.Trim(s, "()")
	}
	switch {
	case strings.Contains(s, "$"), strings.Contains(s, "US$"):
		symbolCurrency = "USD"
	case strings.Contains(s, "€"):
		symbolCurrency = "EUR"
	case strings.Contains(s, "£"):
		symbolCurrency = "GBP"
	case strings.Contains(s, "¥"), strings.Contains(s, "￥"):
		// 与插件同口径：带小数 = 人民币，整数 = 日元
		if strings.Contains(s, ".") {
			symbolCurrency = "CNY"
		} else {
			symbolCurrency = "JPY"
		}
	}
	cleaned := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' {
			return r
		}
		return -1
	}, s)
	if cleaned == "" || cleaned == "." {
		return 0, symbolCurrency, false
	}
	v, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, symbolCurrency, false
	}
	if v < 0 {
		v = -v
	}
	_ = neg // 方向由 Kind 表达，金额一律取正值
	return v, symbolCurrency, true
}

// NormalizeCurrency 归一币种码。
func NormalizeCurrency(raw string) string {
	n := strings.ToUpper(strings.TrimSpace(raw))
	switch n {
	case "CNY", "RMB", "人民币", "¥", "￥":
		return "CNY"
	case "USD", "US$", "$", "美元":
		return "USD"
	case "EUR", "€", "欧元":
		return "EUR"
	case "JPY", "日元", "円", "JP¥":
		return "JPY"
	case "GBP", "£", "英镑":
		return "GBP"
	case "HKD", "港币":
		return "HKD"
	case "TWD", "新台币":
		return "TWD"
	case "":
		return "未知"
	default:
		return n
	}
}

// ClassifyKind 按类型文本归类。
func ClassifyKind(t string) Kind {
	s := strings.ToLower(strings.TrimSpace(t))
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(s, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("refund", "退款", "退货"):
		return KindRefund
	case has("wallet", "钱包", "充值", "recharge"):
		return KindWallet
	case has("market", "市场", "社区市场"):
		return KindMarket
	case has("gift", "礼物", "赠送"):
		return KindGift
	case has("ingame", "in-game", "游戏内", "内购"):
		return KindIngame
	case has("purchase", "购买", "消费", "buy"):
		return KindPurchase
	case s == "":
		return KindPurchase
	default:
		return KindOther
	}
}

func parseJSON(text string) (*ParseResult, error) {
	var rows []map[string]any
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		return nil, &ParseError{"unrecognized_format", "JSON 不是对象数组：" + err.Error()}
	}
	if len(rows) > maxRows {
		return nil, &ParseError{"too_many_rows", fmt.Sprintf("记录超过 %d 行上限", maxRows)}
	}
	res := &ParseResult{Format: "json"}
	for _, row := range rows {
		fields := map[string]string{}
		for k, v := range row {
			if f := matchField(k); f != "" {
				fields[f] = fmt.Sprint(v)
			}
		}
		rec, ok := buildRecord(fields)
		if !ok {
			res.Skipped++
			continue
		}
		res.Records = append(res.Records, rec)
	}
	if len(res.Records) == 0 {
		return nil, &ParseError{"unrecognized_format", "JSON 里没有可识别的消费记录"}
	}
	return res, nil
}

func parseCSV(text string) (*ParseResult, error) {
	// 去 BOM
	text = strings.TrimPrefix(text, "\ufeff")
	firstLine := text
	if i := strings.IndexAny(text, "\r\n"); i >= 0 {
		firstLine = text[:i]
	}
	delim := ','
	best := strings.Count(firstLine, ",")
	for _, d := range []rune{'\t', ';'} {
		if c := strings.Count(firstLine, string(d)); c > best {
			best, delim = c, d
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, &ParseError{"unrecognized_format", "CSV 解析失败：" + err.Error()}
	}
	if len(rows) < 2 {
		return nil, &ParseError{"unrecognized_format", "CSV 缺少表头或数据行"}
	}
	if len(rows) > maxRows+1 {
		return nil, &ParseError{"too_many_rows", fmt.Sprintf("记录超过 %d 行上限", maxRows)}
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		if f := matchField(h); f != "" {
			if _, exists := col[f]; !exists {
				col[f] = i
			}
		}
	}
	if _, ok := col["amount"]; !ok {
		return nil, &ParseError{"unrecognized_format", "CSV 表头里找不到金额列"}
	}
	if _, ok := col["date"]; !ok {
		if _, ok2 := col["title"]; !ok2 {
			return nil, &ParseError{"unrecognized_format", "CSV 表头里找不到日期/条目列"}
		}
	}
	res := &ParseResult{Format: "csv"}
	cell := func(row []string, field string) string {
		i, ok := col[field]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	for _, row := range rows[1:] {
		fields := map[string]string{
			"date": cell(row, "date"), "title": cell(row, "title"), "amount": cell(row, "amount"),
			"type": cell(row, "type"), "currency": cell(row, "currency"),
		}
		rec, ok := buildRecord(fields)
		if !ok {
			res.Skipped++
			continue
		}
		res.Records = append(res.Records, rec)
	}
	if len(res.Records) == 0 {
		return nil, &ParseError{"unrecognized_format", "CSV 里没有可识别的消费记录"}
	}
	if res.Skipped > 0 && res.Skipped*2 > len(res.Records)+res.Skipped {
		return nil, &ParseError{"too_many_bad_rows", fmt.Sprintf("坏行过多（%d 行被丢弃）", res.Skipped)}
	}
	return res, nil
}

func buildRecord(fields map[string]string) (Record, bool) {
	date, ok := ParseAnyDate(fields["date"])
	if !ok {
		return Record{}, false
	}
	amount, sym, ok := ParseAmount(fields["amount"])
	if !ok {
		return Record{}, false
	}
	cur := NormalizeCurrency(fields["currency"])
	if cur == "未知" && sym != "" {
		cur = sym
	}
	typ := strings.TrimSpace(fields["type"])
	kind := ClassifyKind(typ)
	if typ == "" {
		kind = KindPurchase
	}
	return Record{
		Date: date, Title: strings.TrimSpace(fields["title"]), Amount: amount,
		Currency: cur, Type: typ, Kind: kind,
	}, true
}

// KindAmount 是按类型聚合。
type KindAmount struct {
	Kind   Kind    `json:"kind"`
	Amount float64 `json:"amount"`
	Count  int     `json:"count"`
}

// MonthlyPoint 是月度点。
type MonthlyPoint struct {
	Key      string  `json:"key"` // YYYY-MM
	Label    string  `json:"label"`
	Spent    float64 `json:"spent"`
	Refunded float64 `json:"refunded"`
}

// TopItem 是消费最高的条目。
type TopItem struct {
	Title  string  `json:"title"`
	Amount float64 `json:"amount"`
	Count  int     `json:"count"`
}

// CurrencySummary 是单币种汇总（多币种绝不合并）。
type CurrencySummary struct {
	Currency  string         `json:"currency"`
	Spent     float64        `json:"spent"`
	Refunded  float64        `json:"refunded"`
	Net       float64        `json:"net"`
	Count     int            `json:"count"`
	FirstDate string         `json:"firstDate"`
	LastDate  string         `json:"lastDate"`
	Monthly   []MonthlyPoint `json:"monthly"`
	Top       []TopItem      `json:"top"`
	Kinds     []KindAmount   `json:"kinds"`
}

func monthKey(date string) string {
	if len(date) >= 7 {
		return date[:7]
	}
	return date
}

// Summarize 按币种分组汇总（与旧桌面端 summarizeSpending 同口径：
// 钱包/礼物不计支出；退款单列并从净额扣除；月度最多 36 个月；未知币种排最后）。
func Summarize(records []Record) []CurrencySummary {
	groups := map[string][]Record{}
	order := []string{}
	for _, r := range records {
		if _, ok := groups[r.Currency]; !ok {
			order = append(order, r.Currency)
		}
		groups[r.Currency] = append(groups[r.Currency], r)
	}
	out := make([]CurrencySummary, 0, len(order))
	for _, cur := range order {
		rows := groups[cur]
		s := CurrencySummary{Currency: cur, Count: len(rows)}
		monthly := map[string]*MonthlyPoint{}
		top := map[string]*TopItem{}
		kinds := map[Kind]*KindAmount{}
		getMonth := func(k string) *MonthlyPoint {
			p := monthly[k]
			if p == nil {
				p = &MonthlyPoint{Key: k, Label: k}
				monthly[k] = p
			}
			return p
		}
		for _, r := range rows {
			if r.Kind == KindRefund {
				s.Refunded += r.Amount
				getMonth(monthKey(r.Date)).Refunded += r.Amount
			} else if r.Kind != KindWallet && r.Kind != KindGift {
				s.Spent += r.Amount
				getMonth(monthKey(r.Date)).Spent += r.Amount
				title := r.Title
				if title == "" {
					title = "（无条目）"
				}
				t := top[title]
				if t == nil {
					t = &TopItem{Title: title}
					top[title] = t
				}
				t.Amount += r.Amount
				t.Count++
			}
			k := kinds[r.Kind]
			if k == nil {
				k = &KindAmount{Kind: r.Kind}
				kinds[r.Kind] = k
			}
			k.Amount += r.Amount
			k.Count++
			if s.FirstDate == "" || r.Date < s.FirstDate {
				s.FirstDate = r.Date
			}
			if s.LastDate == "" || r.Date > s.LastDate {
				s.LastDate = r.Date
			}
		}
		s.Net = s.Spent - s.Refunded
		if s.FirstDate != "" && s.LastDate != "" {
			fy, _ := strconv.Atoi(s.FirstDate[:4])
			fm, _ := strconv.Atoi(s.FirstDate[5:7])
			ly, _ := strconv.Atoi(s.LastDate[:4])
			lm, _ := strconv.Atoi(s.LastDate[5:7])
			y, m := fy, fm
			for (y < ly || (y == ly && m <= lm)) && len(s.Monthly) < 36 {
				key := fmt.Sprintf("%04d-%02d", y, m)
				if p := monthly[key]; p != nil {
					s.Monthly = append(s.Monthly, *p)
				} else {
					s.Monthly = append(s.Monthly, MonthlyPoint{Key: key, Label: key})
				}
				m++
				if m > 12 {
					m = 1
					y++
				}
			}
		}
		for _, t := range top {
			s.Top = append(s.Top, *t)
		}
		sort.SliceStable(s.Top, func(i, j int) bool { return s.Top[i].Amount > s.Top[j].Amount })
		if len(s.Top) > 8 {
			s.Top = s.Top[:8]
		}
		for _, k := range kinds {
			s.Kinds = append(s.Kinds, *k)
		}
		sort.SliceStable(s.Kinds, func(i, j int) bool { return s.Kinds[i].Amount > s.Kinds[j].Amount })
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Currency == "未知" {
			return false
		}
		if out[j].Currency == "未知" {
			return true
		}
		return out[i].Net > out[j].Net
	})
	return out
}

// FormatMoney 按币种格式化金额。
func FormatMoney(v float64, currency string) string {
	switch currency {
	case "CNY":
		return fmt.Sprintf("¥%.2f", v)
	case "USD":
		return fmt.Sprintf("$%.2f", v)
	case "EUR":
		return fmt.Sprintf("€%.2f", v)
	case "JPY":
		return fmt.Sprintf("¥%.0f", v)
	case "GBP":
		return fmt.Sprintf("£%.2f", v)
	default:
		return fmt.Sprintf("%.2f %s", v, currency)
	}
}
