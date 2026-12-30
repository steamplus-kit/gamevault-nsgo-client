package delisted

import "testing"

func TestParseAndLookup(t *testing.T) {
	raw := []byte(`{"v":1,"cats":[["Delisted","已下架"],["Free","免费不可用"]],"games":[["730",0,"2024-01-02"],["bad",1,""],["440",9,"x"],["220",1]]}`)
	idx, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(idx.Cats) != 2 || idx.Bad != 2 {
		t.Fatalf("cats=%d bad=%d", len(idx.Cats), idx.Bad)
	}
	e, ok := Lookup(idx, 730)
	if !ok || e.Label != "已下架" || e.Date != "2024-01-02" || !e.IsGone() {
		t.Fatalf("730 entry: %+v ok=%v", e, ok)
	}
	if e.Detail() != "已下架 · 2024-01-02" {
		t.Fatalf("detail=%q", e.Detail())
	}
	e2, ok := Lookup(idx, 220)
	if !ok || e2.CI != 1 || e2.Date != "" || !e2.IsGone() {
		t.Fatalf("220 entry: %+v ok=%v", e2, ok)
	}
	if _, ok := Lookup(idx, 999); ok {
		t.Fatal("unknown appid must not be found")
	}
	if _, err := Parse([]byte(`{"v":2}`)); err == nil {
		t.Fatal("unknown version should fail")
	}
}
