package simulation_test

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

func TestPingmoEQ(t *testing.T) {
	for i, interval := range []int{204, 180, 156, 156} {
		c, h := liyueTeam(t, 0, 1, []string{"pingmo", "xiao", "ganyu", "chongyun"}[:i+1]...)
		p := c.Player.ByIndex(0)
		var particles float64
		c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
			v := args[0].(character.Particle)
			if v.Ele == attributes.Hydro {
				particles += v.Num
			}
		}, "pingmo-test")
		e, err := p.Skill(nil)
		if err != nil || e.Frames(action.ActionBurst) != 42 {
			t.Fatalf("E to Q: %v", err)
		}
		advance(t, c, 30)
		if len(h["Sanctifying Strains"]) != 0 {
			t.Fatal("early skill")
		}
		advance(t, c, 1)
		liyueNear(t, h["Sanctifying Strains"][0].Info.Mult, 1.7712)
		advance(t, c, 11)
		q, err := p.Burst(nil)
		if err != nil || q.Frames(action.ActionSwap) != 114 {
			t.Fatalf("Q to swap: %v", err)
		}
		advance(t, c, 101)
		if len(h["Threefold Heart-Strings"]) != 0 {
			t.Fatal("early burst")
		}
		advance(t, c, 1)
		liyueNear(t, h["Threefold Heart-Strings"][0].Info.Mult, 3.816)
		liyueNear(t, h["Mountain Pavilion"][0].Info.Mult, 2.268)
		liyueNear(t, particles, 5)
		if p.Tags["pingmo-cleansing"] != 4 {
			t.Fatalf("EQ stacks: %v", p.Tags)
		}
		advance(t, c, interval-1)
		if len(h["Arbored Zithersong"]) != 0 {
			t.Fatal("early Zithersong")
		}
		advance(t, c, 1)
		liyueNear(t, h["Arbored Zithersong"][0].Info.Mult, 2.772)
		advance(t, c, 1200)
		if len(h["Arbored Zithersong"]) != 1199/interval || p.Tags["pingmo-cleansing"] != 5 {
			t.Fatal("field duration or stack cap")
		}
		advance(t, c, 1200)
		if n, _ := p.Condition([]string{"cleansing"}); n != 0 {
			t.Fatal("stacks did not expire")
		}
	}
}

func TestPingmoCleansing(t *testing.T) {
	for _, tc := range []struct {
		cons, enabled int
		cap, scale    float64
	}{{0, 1, 2500, 1}, {1, 1, 3000, 1}, {2, 1, 3000, 1.6}, {2, 0, 3000, 1.6}} {
		c, h := liyueTeam(t, tc.cons, tc.enabled, "pingmo", "xiao", "diona")
		p, x, d := c.Player.ByIndex(0), c.Player.ByIndex(1), c.Player.ByIndex(2)
		p.BaseStats[attributes.ATK] += 4000
		baseX, baseD := x.Stat(attributes.ATKP), d.Stat(attributes.ATKP)
		c.Status.Add(keys.GrandAccordKey, 600)
		share := tc.enabled == 1
		all := share && tc.cons >= 2
		if (x.Stat(attributes.ATKP) > baseX) != share || (d.Stat(attributes.ATKP) > baseD) != all {
			t.Fatal("incorrect Grand Accord recipients")
		}
		if all {
			liyueNear(t, d.Stat(attributes.ATKP), baseD+.30)
		}
		if _, err := p.Burst(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 103)
		if p.Tags["pingmo-cleansing"] != 3 || (x.Tags["pingmo-cleansing"] == 3) != share || (d.Tags["pingmo-cleansing"] == 3) != all {
			t.Fatalf("sharing at C%d enabled=%d", tc.cons, tc.enabled)
		}
		liyueNear(t, d.Stat(attributes.DendroP), .4)
		liyueNear(t, d.Stat(attributes.PhyP), 0)
		hit := func(i int, tag attacks.AttackTag) float64 {
			ai := info.AttackInfo{ActorIndex: i, AttackTag: tag, Abil: "probe", Mult: 1, Element: attributes.Physical}
			c.QueueAttack(ai, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
			advance(t, c, 1)
			a := h["probe"]
			return a[len(a)-1].Info.FlatDmg
		}
		liyueNear(t, hit(1, attacks.AttackTagNormal), 0)
		for _, tag := range []attacks.AttackTag{attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge} {
			liyueNear(t, hit(0, tag), tc.cap*1.31328*tc.scale)
		}
		want := 0.0
		if share {
			want = tc.cap * .87552 * tc.scale
		}
		liyueNear(t, hit(1, attacks.AttackTagElementalBurst), want)
		liyueNear(t, hit(0, attacks.AttackTagElementalArt), 0)
	}
}

func TestPingmoManifestation(t *testing.T) {
	c, h := liyueTeam(t, 4, 1, "pingmo", "xiao", "ganyu")
	p := c.Player.ByIndex(0)
	atk := p.Stat(attributes.ATKP)
	if _, err := p.Skill(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 32)
	c.Events.Emit(event.OnAttack)
	advance(t, c, 1)
	a := h["Lake Lotus"][0].Info
	if a.Mult != 0 || a.Element != attributes.Hydro || a.Durability != 25 || a.ICDGroup != attacks.ICDGroupPingmoGadget {
		t.Fatal("E-only Lotus must apply Hydro")
	}
	if !c.Combat.PrimaryTarget().(info.Enemy).DefModIsActive("pingmo-c4") {
		t.Fatal("missing C4")
	}
	liyueNear(t, p.Stat(attributes.ATKP), atk+.1)
	advance(t, c, 141)
	c.Events.Emit(event.OnAttack)
	advance(t, c, 1)
	if len(h["Lake Lotus"]) != 1 {
		t.Fatal("early creation")
	}
	c.Events.Emit(event.OnAttack)
	advance(t, c, 1)
	if len(h["Lake Lotus"]) != 2 {
		t.Fatal("missing second Lotus")
	}
	liyueNear(t, p.Stat(attributes.ATKP), atk+.1)
	advance(t, c, 361)
	liyueNear(t, p.Stat(attributes.ATKP), atk)
	if c.Combat.PrimaryTarget().(info.Enemy).DefModIsActive("pingmo-c4") {
		t.Fatal("C4 did not expire")
	}
}

func TestPingmoC6(t *testing.T) {
	c, h := liyueTeam(t, 6, 1, "pingmo", "xiao", "diona")
	p, d := c.Player.ByIndex(0), c.Player.ByIndex(2)
	cd, atk := d.Stat(attributes.CD), p.Stat(attributes.ATKP)
	if _, err := p.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 103)
	liyueNear(t, d.Stat(attributes.CD), cd+1)
	liyueNear(t, p.Stat(attributes.ATKP), atk+.2)
	liyueNear(t, h["Threefold Heart-Strings"][0].Info.Mult, 4.505)
	for i, n := range []int{1, 1, 3, 1, 1, 1} {
		if _, err := p.Attack(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 32)
		name := []string{"Normal 0", "Normal 1", "Normal 2", "Normal 3", "Normal 4", "Normal 0"}[i]
		hits := h[name]
		if i == 5 {
			if len(hits) != 2 || hits[1].Info.Element != attributes.Physical {
				t.Fatal("C6 infusion lasted over seven hits")
			}
			break
		}
		if len(hits) != n {
			t.Fatalf("%s: got %d hits", name, len(hits))
		}
		for j, a := range hits {
			if a.Info.Element != attributes.Hydro {
				t.Fatal("missing infusion")
			}
			expected := 5.0
			if i < 2 || i == 2 && j == 0 {
				expected += 1.5504 * 1.6
			}
			liyueNear(t, a.Info.FlatDmg, expected*a.Snapshot.Stats.TotalATK())
		}
	}
	advance(t, c, 1500)
	liyueNear(t, d.Stat(attributes.CD), cd)
}

func TestPingmoMultipleTargets(t *testing.T) {
	c, h := liyueTeam(t, 0, 1, "pingmo", "xiao")
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{Level: 100, HP: 999999, Pos: info.Coord{Y: 2, R: 1}}))
	p := c.Player.ByIndex(0)
	if _, err := p.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 103)
	for range 2 {
		if _, err := p.Attack(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 30)
	}
	hits := append(h["Normal 0"], h["Normal 1"]...)
	if len(hits) != 4 {
		t.Fatalf("got %d normal hits", len(hits))
	}
	for i, a := range hits {
		want := 0.0
		if i < 3 {
			want = 1.31328 * p.TotalAtk()
		}
		liyueNear(t, a.Info.FlatDmg, want)
	}
	if c.Player.ByIndex(1).Tags["pingmo-cleansing"] != 3 {
		t.Fatal("used ally stacks")
	}
}

func TestPingmoGadgetICD(t *testing.T) {
	c, _ := liyueTeam(t, 0, 1, "pingmo")
	e := c.Combat.PrimaryTarget().(*enemy.Enemy)
	apply := func() float64 { return e.WillApplyEle(attacks.ICDTagPingmoGadget, attacks.ICDGroupPingmoGadget, 0) }
	for _, want := range []float64{1, 0, 1, 0} {
		liyueNear(t, apply(), want)
	}
	advance(t, c, 90)
	liyueNear(t, apply(), 1)
}

func TestPingmoRefresh(t *testing.T) {
	c, h := liyueTeam(t, 0, 1, "pingmo")
	p := c.Player.ByIndex(0)
	if _, err := p.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 1080)
	if _, err := p.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 1200+102)
	if len(h["Arbored Zithersong"]) != 10 {
		t.Fatalf("expected one timer after refresh, got %d hits", len(h["Arbored Zithersong"]))
	}
	if b, _ := p.Condition([]string{"epiphany"}); b != false {
		t.Fatal("epiphany still active")
	}
}
