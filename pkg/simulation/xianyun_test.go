package simulation_test

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

func xianyunWave(t *testing.T, c *core.Core) {
	t.Helper()
	xy := c.Player.ByIndex(0)
	if _, err := xy.Skill(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 36)
	if _, err := xy.HighPlungeAttack(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 85)
}

func xianyunBurst(t *testing.T, c *core.Core) {
	t.Helper()
	if _, err := c.Player.ByIndex(0).Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 75)
}

func xianyunShockwave(c *core.Core) {
	ai := info.AttackInfo{ActorIndex: c.Player.Active(), Abil: "High Plunge", AttackTag: attacks.AttackTagPlunge, Durability: 25, Element: attributes.Physical, Mult: 1}
	c.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Combat.Player(), nil, 5), 0, 0)
}

func checkAssistance(t *testing.T, c *core.Core, want int) {
	t.Helper()
	n, err := c.Player.ByIndex(0).Condition([]string{"adeptal-assistance"})
	if err != nil || n != want {
		t.Fatalf("frame %d: got %v stacks, want %d (%v)", c.F, n, want, err)
	}
}

func TestXianyunAccord(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		c, _ := liyueTeam(t, 6, enabled, "xianyun", "xiao", "diona")
		xy, x, d := c.Player.ByIndex(0), c.Player.ByIndex(1), c.Player.ByIndex(2)
		oldXY, oldX, oldD := xy.Stat(attributes.ATKP), x.Stat(attributes.ATKP), d.Stat(attributes.ATKP)
		xianyunWave(t, c)
		liyueNear(t, xy.Stat(attributes.ATKP), oldXY+.2)
		liyueNear(t, x.Stat(attributes.ATKP), oldX+.50*float64(enabled))
		liyueNear(t, d.Stat(attributes.ATKP), oldD)
		e := c.Combat.PrimaryTarget().(info.Enemy)
		if e.DefModIsActive("xianyun-c6-def-shred") != (enabled == 1) {
			t.Fatal("C6 shred")
		}
		ticks := 0
		c.Events.Subscribe(event.OnHeal, func(args ...any) {
			if args[1].(int) == 0 && args[0].(*info.HealInfo).Message == "Starwicker Heal" {
				ticks++
			}
		}, "count-heals")
		xianyunBurst(t, c)
		dur := 960 + 240*enabled
		if xy.StatusDuration("xianyun-burst") != dur || x.StatusDuration(player.XianyunAirborneBuff) != dur {
			t.Fatal("burst duration")
		}
		advance(t, c, dur+10)
		if ticks != 7+enabled {
			t.Fatalf("got %d heals", ticks)
		}
		checkAssistance(t, c, 0)
		liyueNear(t, x.Stat(attributes.ATKP), oldX)
		if e.DefModIsActive("xianyun-c6-def-shred") {
			t.Fatal("C6 did not expire")
		}
	}
	c, _ := liyueTeam(t, 6, 1, "xianyun", "diona")
	xianyunWave(t, c)
	xianyunBurst(t, c)
	if c.Player.ByIndex(0).StatusDuration("xianyun-burst") != 960 || c.Combat.PrimaryTarget().(info.Enemy).DefModIsActive("xianyun-c6-def-shred") {
		t.Fatal("unexpected Accord")
	}
}

func TestXianyunStormPinion(t *testing.T) {
	for _, tc := range []struct {
		cons, enabled, targets int
		cr, cd                 float64
	}{
		{0, 1, 1, .04, .28}, {1, 1, 1, .06, .32}, {1, 1, 2, .08, .36}, {1, 1, 4, .10, .40}, {1, 0, 1, .04, 0},
	} {
		c, h := liyueTeam(t, tc.cons, tc.enabled, "xianyun", "diona")
		for i := 1; i < tc.targets; i++ {
			c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{Level: 100, HP: 999999, Pos: info.Coord{R: 1, Y: 1}}))
		}
		xianyunWave(t, c)
		c.Player.SetActive(1)
		d := c.Player.ByIndex(1)
		xianyunShockwave(c)
		advance(t, c, 1)
		s := h["High Plunge"][0].Snapshot.Stats
		liyueNear(t, s[attributes.CR], d.Stat(attributes.CR)+tc.cr)
		liyueNear(t, s[attributes.CD], d.Stat(attributes.CD)+tc.cd)
		advance(t, c, 1200)
		if d.Tag("xianyun-a1") != 0 {
			t.Fatal("A1 did not expire")
		}
	}
}

func TestXianyunA4(t *testing.T) {
	for _, tc := range []struct {
		cons, enabled, procs int
		cap                  float64
	}{{0, 0, 1, 9000}, {0, 1, 2, 9000}, {2, 1, 2, 18000}} {
		c, h := liyueTeam(t, tc.cons, tc.enabled, "xianyun", "xiao")
		c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{Level: 100, HP: 9999999, Pos: info.Coord{Y: 2, R: 1}}))
		c.Player.ByIndex(0).BaseStats[attributes.ATK] += 7000
		xianyunBurst(t, c)
		c.Player.SetActive(1)
		for range 3 {
			xianyunShockwave(c)
		}
		advance(t, c, 6)
		if len(h["High Plunge"]) != 6 || len(h["Starwicker"]) != 2*tc.procs {
			t.Fatalf("unexpected hit counts %d/%d", len(h["High Plunge"]), len(h["Starwicker"]))
		}
		for i, a := range h["High Plunge"] {
			want := 0.0
			if i%2 == 0 && i < 2*tc.procs {
				want = tc.cap
			}
			liyueNear(t, a.Info.FlatDmg, want)
		}
		checkAssistance(t, c, 8-tc.procs)
		c.Player.SetActive(0)
		xianyunShockwave(c)
		advance(t, c, 1)
		liyueNear(t, h["High Plunge"][6].Info.FlatDmg, tc.cap)
		advance(t, c, 18)
		c.Player.SetActive(1)
		xianyunShockwave(c)
		advance(t, c, 1)
		liyueNear(t, h["High Plunge"][8].Info.FlatDmg, tc.cap)
	}
}

func TestXianyunXiaoFeatheredFight(t *testing.T) {
	c, h := liyueTeam(t, 2, 1, "xianyun", "xiao")
	xianyunBurst(t, c)
	c.Player.SetActive(1)
	x := c.Player.ByIndex(1)
	if _, err := x.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 85)
	jump, err := x.Jump(nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Player.SetActionUsed(1, action.ActionJump, &jump)
	if _, err = x.HighPlungeAttack(map[string]int{"collision": 1}); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 75)
	for _, name := range []string{"Plunge Collision", "High Plunge", "Feathered Fight"} {
		if len(h[name]) != 1 {
			t.Fatalf("%s hit count %d", name, len(h[name]))
		}
		want := 4 * c.Player.ByIndex(0).TotalAtk()
		if name == "Plunge Collision" {
			want = 0
		}
		liyueNear(t, h[name][0].Info.FlatDmg, want)
	}
	if len(h["Starwicker"]) != 2 {
		t.Fatal("missing second Starwicker attack")
	}
	checkAssistance(t, c, 6)
}

func TestXianyunC4(t *testing.T) {
	c, _ := liyueTeam(t, 4, 1, "xianyun", "xiao")
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{Level: 100, HP: 999999, Pos: info.Coord{Y: 2, R: 1}}))
	heal := 0.0
	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		hi := args[0].(*info.HealInfo)
		if hi.Message == "Mystery Millet Gourmet (C4)" && args[1].(int) == 0 {
			heal += hi.Src
		}
	}, "check-c4")
	xianyunBurst(t, c)
	for range 8 {
		xianyunShockwave(c)
		advance(t, c, 26)
	}
	checkAssistance(t, c, 0)
	xianyunWave(t, c)
	checkAssistance(t, c, 1)
	if !c.Player.ByIndex(1).StatusIsActive(player.XianyunAirborneBuff) {
		t.Fatal("missing jump after restoring last stack")
	}
	liyueNear(t, heal, .5*c.Player.ByIndex(0).TotalAtk())
	xianyunWave(t, c)
	checkAssistance(t, c, 1)
	advance(t, c, 500)
	xianyunWave(t, c)
	checkAssistance(t, c, 0)
}

func TestXianyunGrandAccord(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		c, _ := liyueTeam(t, 0, enabled, "xianyun", "xiao", "diona")
		xianyunBurst(t, c)
		e := c.Combat.PrimaryTarget().(info.Enemy)
		c.Player.SetActive(2)
		xianyunShockwave(c)
		advance(t, c, 26)
		key := "xianyun-grand-accord-shred-" + attributes.Cryo.String()
		if e.ResistModIsActive(key) {
			t.Fatal("shred before Grand Accord")
		}
		c.Status.Add(keys.GrandAccordKey, 60)
		xianyunShockwave(c)
		advance(t, c, 6)
		if e.ResistModIsActive(key) != (enabled == 1) || e.ResistModIsActive("xianyun-grand-accord-shred-"+attributes.Anemo.String()) {
			t.Fatal("wrong RES shred")
		}
		advance(t, c, 270)
		if e.ResistModIsActive(key) {
			t.Fatal("shred did not expire")
		}
	}
}
