package aircraft

import "testing"

func TestMoveClampAndFire(t *testing.T) {
	s := New(1)
	s.Move(-1000)
	if s.PlayerX != 8 {
		t.Fatalf("left clamp = %v", s.PlayerX)
	}
	s.Move(1000)
	if s.PlayerX != W-8 {
		t.Fatalf("right clamp = %v", s.PlayerX)
	}
	s.Step(0.2)
	if len(s.Bullets) == 0 {
		t.Fatal("auto fire should add bullets")
	}
}

func TestKillScoresAndLives(t *testing.T) {
	s := New(2)
	// 放一架敌机在玩家子弹路径上
	s.PlayerX = 50
	s.Bullets = []Bullet{{X: 50, Y: 60}}
	s.Enemies = []Enemy{{X: 50, Y: 60, HP: 1, Speed: 0, ID: 1}}
	s.Step(0.01)
	if s.Score != 10 || s.Kills != 1 || len(s.Enemies) != 0 {
		t.Fatalf("score=%d kills=%d enemies=%d", s.Score, s.Kills, len(s.Enemies))
	}
	// 敌机漏到底部扣命
	s.Enemies = []Enemy{{X: 10, Y: H + 3, HP: 1, Speed: 100, ID: 2}}
	s.Step(0.1)
	if s.Lives != 2 {
		t.Fatalf("lives = %d, want 2", s.Lives)
	}
	// 撞机扣命，扣到 0 结束
	s.Lives = 1
	s.Enemies = []Enemy{{X: s.PlayerX, Y: s.PlayerY, HP: 1, Speed: 0, ID: 3}}
	s.Step(0.001)
	if s.Alive || s.Lives != 0 {
		t.Fatalf("alive=%v lives=%d", s.Alive, s.Lives)
	}
	// 死后 Step 不再推进
	before := s.Score
	s.Step(1)
	if s.Score != before {
		t.Fatal("dead state should not advance")
	}
}
