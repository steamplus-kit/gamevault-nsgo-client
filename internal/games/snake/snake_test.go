package snake

import "testing"

func TestInitialStateAndMove(t *testing.T) {
	s := New(12, 12, 1)
	if !s.Alive || len(s.Body) != 3 || s.Score != 0 {
		t.Fatalf("bad initial state: %+v", s)
	}
	if s.occupied(s.Food) {
		t.Fatal("food must not overlap the snake")
	}
	headX := s.Body[0].X
	s.Step()
	if s.Body[0].X != headX+1 {
		t.Fatalf("head should move right: %+v", s.Body[0])
	}
}

func TestWallCollision(t *testing.T) {
	s := New(8, 8, 2)
	for i := 0; i < 10; i++ {
		s.Step()
	}
	if s.Alive {
		t.Fatal("snake must die hitting the wall")
	}
}

func TestTurnIgnoresReverse(t *testing.T) {
	s := New(10, 10, 3)
	s.Turn(Left) // 当前向右，反向应被忽略
	if s.Next != Right {
		t.Fatalf("reverse turn should be ignored, next=%v", s.Next)
	}
	s.Turn(Down)
	if s.Next != Down {
		t.Fatalf("turn down failed: %v", s.Next)
	}
}

func TestEatingGrows(t *testing.T) {
	s := New(10, 10, 4)
	// 把食物放到蛇头正前方
	s.Food = Point{s.Body[0].X + 1, s.Body[0].Y}
	s.Step()
	if s.Score != 1 || len(s.Body) != 4 {
		t.Fatalf("score=%d len=%d, want 1 and 4", s.Score, len(s.Body))
	}
}

func TestSelfCollision(t *testing.T) {
	s := &State{W: 10, H: 10, Alive: true, Dir: Left, Next: Left, Rng: New(10, 10, 9).Rng}
	// 蛇头 (2,2) 向左下一步是 (1,2) —— 不是尾巴（尾巴是 (1,1)），撞到身体中段
	s.Body = []Point{{2, 2}, {2, 3}, {1, 3}, {1, 2}, {1, 1}}
	s.Food = Point{9, 9}
	s.Step()
	if s.Alive {
		t.Fatal("expected self collision")
	}
}
