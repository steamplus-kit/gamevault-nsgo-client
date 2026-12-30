// Package cricket 实现「赛博蛐蛐」回合制机甲斗虫的纯逻辑。
package cricket

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// 行动编号。
const (
	ActionBite = iota // 撕咬：普通攻击，攒能量
	ActionDash        // 超频冲撞：需要 50 能量，高伤害
	ActionCool        // 散热回复：回复生命，有冷却
)

// ActionNames 是行动文案。
var ActionNames = []string{"撕咬", "超频冲撞（50 能量）", "散热回复"}

// Fighter 是一只赛博蛐蛐。
type Fighter struct {
	Name   string
	HP     int
	MaxHP  int
	ATK    int
	DEF    int
	SPD    int
	Energy int
}

// Battle 是一局对战。
type Battle struct {
	Player, Enemy Fighter
	Log           []string
	Over          bool
	Winner        string // "player" / "enemy" / ""
	HealCD        int    // 玩家散热回复冷却（回合）
	Turn          int
	Rng           *random.Stream
}

// New 创建一局（固定对手配置，随机流控制伤害浮动与 AI 决策）。
func New(seed uint64) *Battle {
	return &Battle{
		Player: Fighter{Name: "霓虹刃 β", HP: 120, MaxHP: 120, ATK: 22, DEF: 10, SPD: 12},
		Enemy:  Fighter{Name: "暗影甲虫", HP: 115, MaxHP: 115, ATK: 20, DEF: 9, SPD: 10},
		Rng:    random.New(seed),
		Log:    []string{"对战开始！你派出「霓虹刃 β」，对手是「暗影甲虫」。"},
	}
}

func (b *Battle) log(format string, args ...any) {
	b.Log = append(b.Log, fmt.Sprintf(format, args...))
	if len(b.Log) > 40 {
		b.Log = b.Log[len(b.Log)-40:]
	}
}

func damage(atk, def int, roll float64) int {
	// roll ∈ [0,1)，浮动 ±15%
	d := float64(atk) - float64(def)*0.5
	d *= 0.85 + roll*0.3
	if d < 1 {
		d = 1
	}
	return int(d + 0.5)
}

func (b *Battle) dealDamage(attacker *Fighter, defender *Fighter, skill bool) int {
	atk := attacker.ATK
	if skill {
		atk *= 2
	}
	dmg := damage(atk, defender.DEF, b.Rng.Float64())
	defender.HP -= dmg
	if defender.HP < 0 {
		defender.HP = 0
	}
	return dmg
}

func (b *Battle) checkOver() bool {
	if b.Player.HP <= 0 {
		b.Over = true
		b.Winner = "enemy"
		b.log("「%s」倒下了……挑战失败。", b.Player.Name)
		return true
	}
	if b.Enemy.HP <= 0 {
		b.Over = true
		b.Winner = "player"
		b.log("「%s」被击倒，你赢了！", b.Enemy.Name)
		return true
	}
	return false
}

// Act 执行玩家行动；若对手未倒下，再由 AI 行动。返回本回合新增日志。
func (b *Battle) Act(action int) []string {
	if b.Over {
		return nil
	}
	start := len(b.Log)
	if b.HealCD > 0 {
		b.HealCD--
	}
	switch action {
	case ActionBite:
		dmg := b.dealDamage(&b.Player, &b.Enemy, false)
		b.Player.Energy += 25
		if b.Player.Energy > 100 {
			b.Player.Energy = 100
		}
		b.log("你使用「撕咬」，造成 %d 伤害（能量 +25）。", dmg)
	case ActionDash:
		if b.Player.Energy < 50 {
			b.log("能量不足（需要 50），本回合改为蓄力待机。")
		} else {
			b.Player.Energy -= 50
			dmg := b.dealDamage(&b.Player, &b.Enemy, true)
			b.log("你发动「超频冲撞」，造成 %d 伤害！", dmg)
		}
	case ActionCool:
		if b.HealCD > 0 {
			b.log("散热系统冷却中（还需 %d 回合），本回合无法回复。", b.HealCD+1)
		} else {
			heal := b.Player.MaxHP / 5
			b.Player.HP += heal
			if b.Player.HP > b.Player.MaxHP {
				b.Player.HP = b.Player.MaxHP
			}
			b.HealCD = 2
			b.log("你启动「散热回复」，恢复 %d 生命。", heal)
		}
	default:
		action = ActionBite
	}
	b.Turn++
	if b.checkOver() {
		return b.Log[start:]
	}

	// ── 对手 AI ──
	choice := ActionBite
	if b.Enemy.Energy >= 50 && b.Rng.Chance(0.65) {
		choice = ActionDash
	} else if b.Enemy.HP*100/b.Enemy.MaxHP < 30 && b.Rng.Chance(0.35) {
		choice = ActionCool
	}
	switch choice {
	case ActionDash:
		b.Enemy.Energy -= 50
		dmg := b.dealDamage(&b.Enemy, &b.Player, true)
		b.log("对手发动「超频冲撞」，造成 %d 伤害！", dmg)
	case ActionCool:
		heal := b.Enemy.MaxHP / 6
		b.Enemy.HP += heal
		if b.Enemy.HP > b.Enemy.MaxHP {
			b.Enemy.HP = b.Enemy.MaxHP
		}
		b.log("对手启动「散热回复」，恢复 %d 生命。", heal)
	default:
		dmg := b.dealDamage(&b.Enemy, &b.Player, false)
		b.Enemy.Energy += 25
		if b.Enemy.Energy > 100 {
			b.Enemy.Energy = 100
		}
		b.log("对手使用「撕咬」，造成 %d 伤害。", dmg)
	}
	b.checkOver()
	return b.Log[start:]
}
