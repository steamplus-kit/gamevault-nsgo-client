// Package fishing 实现「钓鱼游戏」的纯逻辑：抛竿 → 鱼漂移动 → 在鱼讯窗口内提竿。
package fishing

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// Fish 是一种鱼。
type Fish struct {
	Name   string
	Rarity string
	Value  int
	Weight float64 // 抽中的相对权重
}

// Fishes 是鱼种表（稀有度越高价值越高、权重越低）。
var Fishes = []Fish{
	{"鲫鱼", "普通", 10, 32},
	{"鲤鱼", "普通", 20, 26},
	{"鲈鱼", "稀有", 45, 18},
	{"鳜鱼", "稀有", 60, 12},
	{"锦鲤", "史诗", 120, 7},
	{"鲟鱼", "史诗", 200, 3.5},
	{"哲罗鲑", "传说", 400, 1.5},
}

// State 是一局钓鱼。
type State struct {
	Score    int
	Catches  int
	Best     *Fish
	Marker   float64 // 0..1 鱼漂位置
	ZoneFrom float64 // 鱼讯窗口起点
	ZoneW    float64
	Cast     bool
	Fish     *Fish
	Result   string
	Rng      *random.Stream
}

// New 创建游戏状态。
func New(seed uint64) *State { return &State{Rng: random.New(seed)} }

func (s *State) pickFish() *Fish {
	total := 0.0
	for _, f := range Fishes {
		total += f.Weight
	}
	r := s.Rng.Float64() * total
	acc := 0.0
	for i := range Fishes {
		acc += Fishes[i].Weight
		if r <= acc {
			return &Fishes[i]
		}
	}
	return &Fishes[0]
}

// CastLine 抛竿：抽一条鱼并生成鱼讯窗口（窗口宽 0.24，位置随机）。
func (s *State) CastLine() bool {
	if s.Cast {
		return false
	}
	s.Fish = s.pickFish()
	s.ZoneW = 0.24
	s.ZoneFrom = 0.12 + s.Rng.Float64()*(1-0.12-s.ZoneW-0.05)
	s.Marker = 0
	s.Cast = true
	s.Result = fmt.Sprintf("抛竿成功：有鱼咬钩了！在绿色鱼讯窗口内提竿。")
	return true
}

// Tick 推进鱼漂 dt 秒（速度约每秒 0.42 全程）。
func (s *State) Tick(dt float64) {
	if !s.Cast {
		return
	}
	s.Marker += dt * 0.42
	if s.Marker >= 1 {
		s.Marker = 1
		s.Cast = false
		s.Result = "太慢了，鱼跑掉了……重新抛竿吧。"
	}
}

// InZone 当前鱼漂是否在鱼讯窗口内。
func (s *State) InZone() bool {
	return s.Cast && s.Marker >= s.ZoneFrom && s.Marker <= s.ZoneFrom+s.ZoneW
}

// Catch 提竿：窗口内成功得分并记录最大鱼；否则跑鱼。
func (s *State) Catch() string {
	if !s.Cast {
		return "先抛竿再提竿。"
	}
	success := s.InZone()
	s.Cast = false
	if success {
		f := s.Fish
		s.Score += f.Value
		s.Catches++
		if s.Best == nil || f.Value > s.Best.Value {
			cp := *f
			s.Best = &cp
		}
		s.Result = fmt.Sprintf("钓到「%s」（%s）+%d 金币！", f.Name, f.Rarity, f.Value)
	} else {
		s.Result = "时机不对，鱼跑掉了……"
	}
	return s.Result
}
