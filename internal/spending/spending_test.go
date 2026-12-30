package spending

import "testing"

func TestParseCSVAndSummarize(t *testing.T) {
	csv := "日期,条目,金额,类型,币种\n2026-01-05,赛博朋克 2077,¥298.00,购买,CNY\n2026-02-10,退款游戏,-¥50.00,退款,CNY\n2026-02-12,钱包充值,¥100.00,钱包/充值,CNY\n2026/3/2,Portal 2,$4.99,购买,USD\n坏行,,abc,购买,CNY\n"
	res, err := ParseText(csv, "steam.csv")
	if err != nil {
		t.Fatalf("ParseText: %v", err)
	}
	if res.Format != "csv" || len(res.Records) != 4 || res.Skipped != 1 {
		t.Fatalf("format=%s records=%d skipped=%d", res.Format, len(res.Records), res.Skipped)
	}
	if res.Records[0].Kind != KindPurchase || res.Records[0].Amount != 298 || res.Records[0].Currency != "CNY" {
		t.Fatalf("rec0 = %+v", res.Records[0])
	}
	if res.Records[1].Kind != KindRefund || res.Records[1].Amount != 50 {
		t.Fatalf("rec1 = %+v", res.Records[1])
	}
	if res.Records[2].Kind != KindWallet {
		t.Fatalf("rec2 = %+v", res.Records[2])
	}
	sum := Summarize(res.Records)
	if len(sum) != 2 || sum[0].Currency != "CNY" {
		t.Fatalf("summaries = %+v", sum)
	}
	cny := sum[0]
	if cny.Spent != 298 || cny.Refunded != 50 || cny.Net != 248 || cny.Count != 3 {
		t.Fatalf("CNY summary = %+v", cny)
	}
	if len(cny.Monthly) != 2 || cny.Monthly[0].Key != "2026-01" || cny.Monthly[1].Refunded != 50 {
		t.Fatalf("monthly = %+v", cny.Monthly)
	}
	if cny.Top[0].Title != "赛博朋克 2077" || cny.Top[0].Amount != 298 {
		t.Fatalf("top = %+v", cny.Top)
	}
	if sum[1].Currency != "USD" || sum[1].Spent != 4.99 {
		t.Fatalf("USD summary = %+v", sum[1])
	}
}

func TestParseJSONDiscipline(t *testing.T) {
	js := `[{"date":"2026-04-01","title":"Game A","amount":"¥1,500","type":"购买"},{"date":"bad","title":"x","amount":"1"}]`
	res, err := ParseText(js, "x.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 1 || res.Skipped != 1 {
		t.Fatalf("records=%d skipped=%d", len(res.Records), res.Skipped)
	}
	// ¥ 整数 → 日元（与插件同口径）
	if res.Records[0].Currency != "JPY" || res.Records[0].Amount != 1500 {
		t.Fatalf("rec = %+v", res.Records[0])
	}
	if _, err := ParseText("", ""); err == nil {
		t.Fatal("empty must fail")
	}
	if _, err := ParseText("foo,bar\n1,2\n", ""); err == nil {
		t.Fatal("unrecognized CSV must fail")
	}
	if _, err := ParseText(`[{"foo":1}]`, ""); err == nil {
		t.Fatal("unrecognized JSON must fail")
	}
	// 多币种不合并；未知币种垫底
	sum := Summarize([]Record{
		{Date: "2026-01-01", Title: "A", Amount: 10, Currency: "未知", Kind: KindPurchase},
		{Date: "2026-01-02", Title: "B", Amount: 20, Currency: "CNY", Kind: KindPurchase},
	})
	if len(sum) != 2 || sum[0].Currency != "CNY" || sum[1].Currency != "未知" {
		t.Fatalf("currency order = %+v", sum)
	}
}
