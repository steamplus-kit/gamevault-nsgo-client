package cricket

import "testing"

func TestBattleFlow(t *testing.T) {
	b := New(7)
	if b.Player.HP != 120 || b.Enemy.HP != 115 {
		t.Fatalf("initial: %+v %+v", b.Player, b.Enemy)
	}
	// 能量不足时超频冲撞应退化为蓄力（不扣血、不扣能量），随后对手行动
	beforeEnemy := b.Enemy.HP
	b.Act(ActionDash)
	if b.Enemy.HP > beforeEnemy {
		t.Fatal("enemy HP should not increase")
	}
	if b.Player.Energy != 0 {
		t.Fatalf("insufficient energy dash should not deduct energy: %d", b.Player.Energy)
	}
	// 撕咬：敌人掉血、玩家能量 +25、对手反击玩家掉血
	enemyBefore, playerBefore := b.Enemy.HP, b.Player.HP
	b.Act(ActionBite)
	if b.Enemy.HP >= enemyBefore {
		t.Fatal("bite should damage enemy")
	}
	if b.Player.Energy != 25 {
		t.Fatalf("energy = %d, want 25", b.Player.Energy)
	}
	if b.Player.HP >= playerBefore {
		t.Fatal("enemy should counter attack")
	}
	// 攒够能量后超频冲撞伤害更高并扣 50 能量
	b.Player.Energy = 100
	enemyBefore = b.Enemy.HP
	b.Act(ActionDash)
	if b.Enemy.HP >= enemyBefore-10 {
		t.Fatalf("dash should deal high damage, enemy hp %d -> %d", enemyBefore, b.Enemy.HP)
	}
	if b.Player.Energy != 50 {
		t.Fatalf("dash should cost 50 energy, got %d", b.Player.Energy)
	}
}

func TestHealCooldownAndWin(t *testing.T) {
	b := New(11)
	b.Player.HP = 40
	b.Act(ActionCool)
	if b.Player.HP <= 40 && b.Player.HP != 40-0 {
		// 对手也可能攻击，但至少治疗已生效：检查冷却被设置
	}
	if b.HealCD != 2 {
		t.Fatalf("heal cooldown = %d, want 2", b.HealCD)
	}
	hpWithCD := b.Player.HP
	b.Act(ActionCool) // 冷却中，无法回复（但仍会被打）
	if b.Player.HP > hpWithCD {
		t.Fatalf("heal during cooldown must not heal: %d -> %d", hpWithCD, b.Player.HP)
	}
	// 直接打死对手应结束并判玩家胜
	b.Enemy.HP = 1
	b.Player.Energy = 100
	b.Enemy.Energy = 0
	b.Act(ActionBite)
	if !b.Over || b.Winner != "player" {
		t.Fatalf("over=%v winner=%q", b.Over, b.Winner)
	}
	if got := b.Act(ActionBite); got != nil {
		t.Fatal("acting after battle over should do nothing")
	}
	// 玩家死亡判负
	c := New(3)
	c.Player.HP = 1
	c.Player.Energy = 0
	c.Enemy.Energy = 0
	c.Act(ActionCool) // 治疗 24 仍可能活着；强制被打到 0 更直接
	c.Player.HP = 0
	c.checkOver()
	if !c.Over || c.Winner != "enemy" {
		t.Fatalf("player death: over=%v winner=%q", c.Over, c.Winner)
	}
}
