// Package snake 实现贪吃蛇的纯逻辑（固定步长由 view 层的 nsgo-game/gameloop 驱动）。
package snake

import "github.com/nsgo-dev/nsgo-game/pkg/random"

// Dir 是移动方向。
type Dir int

const (
	Up Dir = iota
	Right
	Down
	Left
)

// Point 是格子坐标。
type Point struct{ X, Y int }

// State 是一局贪吃蛇。
type State struct {
	W, H  int
	Body  []Point
	Dir   Dir
	Next  Dir
	Food  Point
	Score int
	Alive bool
	Won   bool
	Rng   *random.Stream
}

// New 创建一局：蛇在中央，头朝右，长度 3。
func New(w, h int, seed uint64) *State {
	s := &State{W: w, H: h, Dir: Right, Next: Right, Alive: true, Rng: random.New(seed)}
	cy := h / 2
	cx := w / 2
	// Body[0] 是蛇头
	s.Body = []Point{{cx, cy}, {cx - 1, cy}, {cx - 2, cy}}
	s.spawnFood()
	return s
}

func (s *State) occupied(p Point) bool {
	for _, b := range s.Body {
		if b == p {
			return true
		}
	}
	return false
}

func (s *State) spawnFood() bool {
	empty := make([]Point, 0, s.W*s.H)
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			p := Point{x, y}
			if !s.occupied(p) {
				empty = append(empty, p)
			}
		}
	}
	if len(empty) == 0 {
		return false
	}
	s.Food = empty[s.Rng.Intn(len(empty))]
	return true
}

// Turn 改变下一步方向；反向会被忽略。
func (s *State) Turn(d Dir) {
	opposite := map[Dir]Dir{Up: Down, Down: Up, Left: Right, Right: Left}
	if s.Dir == opposite[d] || d == s.Dir {
		return
	}
	s.Next = d
}

// Step 前进一步（固定 1 tick）。
func (s *State) Step() {
	if !s.Alive {
		return
	}
	s.Dir = s.Next
	head := s.Body[0]
	next := head
	switch s.Dir {
	case Up:
		next.Y--
	case Right:
		next.X++
	case Down:
		next.Y++
	case Left:
		next.X--
	}
	if next.X < 0 || next.X >= s.W || next.Y < 0 || next.Y >= s.H {
		s.Alive = false
		return
	}
	eating := next == s.Food
	// 不自撞：不吃食物时尾巴会让位
	limit := len(s.Body)
	if !eating {
		limit--
	}
	for i := 0; i < limit; i++ {
		if s.Body[i] == next {
			s.Alive = false
			return
		}
	}
	s.Body = append([]Point{next}, s.Body...)
	if eating {
		s.Score++
		if len(s.Body) == s.W*s.H {
			s.Won = true
			s.Alive = false
			return
		}
		s.spawnFood()
	} else {
		s.Body = s.Body[:len(s.Body)-1]
	}
}
