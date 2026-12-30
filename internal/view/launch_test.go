package view

import "testing"

func TestSteamRunURL(t *testing.T) {
	u, ok := steamRunURL(730)
	if !ok || u != "steam://rungameid/730" {
		t.Fatalf("got %q ok=%v", u, ok)
	}
	if _, ok := steamRunURL(0); ok {
		t.Fatal("appid 0 must be rejected")
	}
	if _, ok := steamRunURL(10_000_000_000); ok {
		t.Fatal("appid over max must be rejected")
	}
}
