package fishing

import "testing"

func TestCastTickCatch(t *testing.T) {
	s := New(9)
	if s.CastLine() == false || s.Fish == nil || !s.Cast {
		t.Fatal("cast should start a fish")
	}
	if s.CastLine() {
		t.Fatal("double cast should be refused while a line is out")
	}
	// 把鱼漂移到窗口中央 → 提竿成功
	s.Marker = s.ZoneFrom + s.ZoneW/2
	if !s.InZone() {
		t.Fatal("marker at zone centre should be in zone")
	}
	msg := s.Catch()
	if s.Catches != 1 || s.Score != s.Fish.Value || s.Best == nil || s.Best.Name != s.Fish.Name {
		t.Fatalf("after catch: score=%d catches=%d best=%+v msg=%q", s.Score, s.Catches, s.Best, msg)
	}
	if s.Cast {
		t.Fatal("cast should end after catch")
	}
	// 未抛竿时提竿应提示
	if got := s.Catch(); got == "" {
		t.Fatal("catch without cast should give a hint")
	}
}

func TestMissAndTimeout(t *testing.T) {
	s := New(10)
	s.CastLine()
	// 在窗口外提竿 → 跑鱼不得分
	s.Marker = 0
	if s.InZone() {
		// 极小概率窗口从 0.12 开始，marker=0 永远不在窗口内
		t.Fatal("marker 0 must be outside zone")
	}
	s.Catch()
	if s.Score != 0 || s.Catches != 0 {
		t.Fatalf("miss should not score: %d %d", s.Score, s.Catches)
	}
	// 超时鱼跑掉
	s.CastLine()
	s.Tick(5)
	if s.Cast {
		t.Fatal("line should be gone after marker passes the end")
	}
	if s.InZone() {
		t.Fatal("timed out cast cannot be in zone")
	}
	// 权重抽取应能抽到不同鱼种
	seen := map[string]bool{}
	for i := uint64(0); i < 200; i++ {
		st := New(i + 1)
		st.CastLine()
		seen[st.Fish.Name] = true
	}
	if len(seen) < 4 {
		t.Fatalf("fish distribution too narrow: %v", seen)
	}
}
