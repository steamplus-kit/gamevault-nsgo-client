// Package aircraft 实现「飞机大战」的纯逻辑（固定步长由 nsgo-game/gameloop 驱动）。
// 坐标：逻辑宽 100、高 140，视图层等比缩放到 Canvas。
package aircraft

import "github.com/nsgo-dev/nsgo-game/pkg/random"

const (
	W = 100.0
	H = 140.0
)

// Bullet 是玩家子弹。
type Bullet struct{ X, Y float64 }

// Enemy 是敌机。
type Enemy struct {
	X, Y  float64
	HP    float64
	Speed float64
	ID    int
}

// State 是一局飞机大战。
type State struct {
	W, H    float64
	PlayerX float64
	PlayerY float64
	Bullets []Bullet
	Enemies []Enemy
	Score   int
	Kills   int
	Lives   int
	Alive   bool
	fireT   float64
	spawnT  float64
	nextID  int
	Rng     *random.Stream
}

// New 创建一局（3 条命，玩家在底部中央）。
func New(seed uint64) *State {
	return &State{
		W: W, H: H, PlayerX: W / 2, PlayerY: H - 12, Lives: 3, Alive: true,
		Rng: random.New(seed),
	}
}

// Move 把玩家水平移动 dx 并夹在边界内。
func (s *State) Move(dx float64) {
	s.PlayerX += dx
	if s.PlayerX < 8 {
		s.PlayerX = 8
	}
	if s.PlayerX > s.W-8 {
		s.PlayerX = s.W - 8
	}
}

// Step 推进 dt 秒（含自动开火、敌机生成/移动、碰撞判定）。
func (s *State) Step(dt float64) {
	if !s.Alive {
		return
	}
	// 自动开火
	s.fireT += dt
	for s.fireT >= 0.18 {
		s.fireT -= 0.18
		s.Bullets = append(s.Bullets, Bullet{X: s.PlayerX, Y: s.PlayerY - 6})
	}
	// 敌机生成（随分数加快）
	interval := 0.85 - float64(s.Score)/3000.0
	if interval < 0.35 {
		interval = 0.35
	}
	s.spawnT += dt
	for s.spawnT >= interval {
		s.spawnT -= interval
		x := 10 + s.Rng.Float64()*(s.W-20)
		s.Enemies = append(s.Enemies, Enemy{
			X: x, Y: -4, HP: 1, Speed: 28 + s.Rng.Float64()*22, ID: s.nextID,
		})
		s.nextID++
	}
	// 子弹上移
	keptB := s.Bullets[:0]
	for _, b := range s.Bullets {
		b.Y -= 120 * dt
		if b.Y > -4 {
			keptB = append(keptB, b)
		}
	}
	s.Bullets = keptB
	// 敌机下移；到达底部扣命
	keptE := s.Enemies[:0]
	for _, e := range s.Enemies {
		e.Y += e.Speed * dt
		if e.Y > s.H+4 {
			s.Lives--
			if s.Lives <= 0 {
				s.Lives = 0
				s.Alive = false
			}
			continue
		}
		keptE = append(keptE, e)
	}
	s.Enemies = keptE
	if !s.Alive {
		return
	}
	// 子弹命中敌机
	hitBullet := make([]bool, len(s.Bullets))
	hitEnemy := make([]bool, len(s.Enemies))
	for bi, b := range s.Bullets {
		for ei, e := range s.Enemies {
			if hitEnemy[ei] {
				continue
			}
			dx, dy := b.X-e.X, b.Y-e.Y
			if dx*dx+dy*dy <= 25 {
				hitBullet[bi] = true
				hitEnemy[ei] = true
				s.Enemies[ei].HP--
				break
			}
		}
	}
	// 重建躲避后的列表，并统计击杀
	newB := s.Bullets[:0]
	for i, b := range s.Bullets {
		if !hitBullet[i] {
			newB = append(newB, b)
		}
	}
	s.Bullets = newB
	newE := s.Enemies[:0]
	for i, e := range s.Enemies {
		if hitEnemy[i] {
			if e.HP <= 0 {
				s.Score += 10
				s.Kills++
				continue
			}
		}
		newE = append(newE, e)
	}
	s.Enemies = newE
	// 敌机撞到玩家：扣命并移除该敌机
	hitPlayer := false
	newE2 := s.Enemies[:0]
	for _, e := range s.Enemies {
		dx, dy := e.X-s.PlayerX, e.Y-s.PlayerY
		if dx*dx+dy*dy <= 36 {
			hitPlayer = true
			continue
		}
		newE2 = append(newE2, e)
	}
	s.Enemies = newE2
	if hitPlayer {
		s.Lives--
		if s.Lives <= 0 {
			s.Lives = 0
			s.Alive = false
		}
	}
}
