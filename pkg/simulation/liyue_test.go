package simulation_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func liyueTeam(t *testing.T, cons, enabled int, names ...string) (*core.Core, map[string][]info.AttackEvent) {
	t.Helper()
	weapons := map[string]string{"xianyun": "apprenticesnotes", "pingmo": "blacktassel", "xiao": "blacktassel", "keqing": "dullblade", "chongyun": "wastergreatsword", "zhongli": "blacktassel", "yelan": "huntersbow", "ganyu": "huntersbow", "diona": "huntersbow"}
	var raw string
	for _, name := range names {
		raw += fmt.Sprintf("%s char lvl=90/90 cons=%d talent=10,10,10;\n%s add weapon=%q refine=1 lvl=1/20;\n", name, cons, name, weapons[name])
		cons = 0
	}
	raw += fmt.Sprintf("active %s;\ntarget lvl=100 resist=0.1 radius=3 pos=0,2.4 hp=999999999;\n%s attack;\n", names[0], names[0])
	cfg, _, err := simulator.Parse(ast.NewFile(), raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Characters[0].Params = map[string]int{"enlightened": enabled}
	cfg.Settings.CollectStats = []string{""}
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = simulation.New(cfg, nil, c); err != nil {
		t.Fatal(err)
	}
	return c, liyueHits(c)
}

func liyueHits(c *core.Core) map[string][]info.AttackEvent {
	hits := map[string][]info.AttackEvent{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		hits[a.Info.Abil] = append(hits[a.Info.Abil], *a)
	}, "liyue-hits")
	return hits
}

func liyueNear(t *testing.T, x, want float64) {
	t.Helper()
	if math.Abs(x-want) > 1e-6 {
		t.Fatalf("got %v want %v", x, want)
	}
}

func TestZhongliMeteor(t *testing.T) {
	for i, bonus := range []float64{0, .49, .59, .69} {
		c, h := liyueTeam(t, 0, 1, []string{"zhongli", "yelan", "ganyu", "chongyun"}[:i+1]...)
		z := c.Player.ByIndex(0)
		if _, err := z.Burst(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 105)
		liyueNear(t, h["Planet Befall"][0].Info.FlatDmg, (.33+bonus)*z.MaxHP())
		if c.Constructs.Count() != min(1, i) {
			t.Fatalf("with %d allies, got %d steles", i, c.Constructs.Count())
		}
	}
	c, _ := liyueTeam(t, 0, 1, "zhongli", "yelan", "diona")
	d := c.Player.ByIndex(2)
	base := d.Stat(attributes.HPP)
	c.Status.Add(keys.GrandAccordKey, 600)
	liyueNear(t, d.Stat(attributes.HPP), base)
}

func TestKeqingThunderbrand(t *testing.T) {
	c, h := liyueTeam(t, 6, 1, "keqing", "yelan")
	k := c.Player.ByIndex(0)
	cd, ele := k.Stat(attributes.CD), k.Stat(attributes.ElectroP)
	c.Status.Add(keys.GrandAccordKey, 900)
	if _, err := k.Skill(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 31)
	liyueNear(t, k.Stat(attributes.CD), cd+.12)
	liyueNear(t, k.Stat(attributes.ElectroP), ele+.36)
	probe := info.AttackInfo{ActorIndex: 1, Abil: "off-field", AttackTag: attacks.AttackTagElementalArt, Element: attributes.Hydro, Mult: 1}
	c.QueueAttack(probe, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
	if _, err := k.Attack(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 45)
	a := h["Normal 0"][0]
	liyueNear(t, a.Info.Mult, .8109*1.5)
	liyueNear(t, a.Snapshot.Stats[attributes.DmgP], .2)
	liyueNear(t, k.Stat(attributes.CD), cd+.24)
	advance(t, c, 601)
	if k.StatusIsActive("keqing-c4-englightened-self") {
		t.Fatal("C4 did not expire")
	}
}

func TestChongyunField(t *testing.T) {
	c, h := liyueTeam(t, 0, 1, "chongyun", "yelan")
	ch := c.Player.ByIndex(0)
	c.Status.Add(keys.GrandAccordKey, 900)
	if _, err := ch.Skill(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 50)
	const name = "Spirit Blade: Chonghua's Layered Frost"
	liyueNear(t, h[name][0].Snapshot.Stats[attributes.DmgP], 1)
	for i, x := range []float64{20, 0} {
		c.Combat.Player().SetPos(info.Point{X: x})
		a := info.AttackInfo{ActorIndex: 0, Abil: "test", AttackTag: attacks.AttackTagNormal, Element: attributes.Physical, Mult: 1}
		c.QueueAttack(a, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
		advance(t, c, 3)
		if got := len(h[name+" (A4)"]); got != i {
			t.Fatalf("at x=%v got %d coordinated hits", x, got)
		}
	}
}

func TestXiaoEnlightenment(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		c, h := liyueTeam(t, 2, enabled, "xiao", "yelan")
		x := c.Player.ByIndex(0)
		cd, atk := x.Stat(attributes.CD), x.Stat(attributes.ATKP)
		x.Energy = 0
		c.Events.Emit(event.OnGrandAccord)
		c.Events.Emit(event.OnGrandAccord)
		liyueNear(t, x.Energy, 50*float64(enabled))
		if _, err := x.Skill(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 10)
		liyueNear(t, h["Lemniscatic Wind Cycling"][0].Info.Mult, 4.5504*(1+.8*float64(enabled)))
		liyueNear(t, x.Stat(attributes.ATKP), atk+.5*float64(enabled))
		for i := 1; i <= 4; i++ {
			c.Player.Drain(info.DrainInfo{ActorIndex: 0, Amount: 100})
			liyueNear(t, x.Stat(attributes.CD), cd+.4*float64(enabled*min(3, i)))
		}
		advance(t, c, 905)
		liyueNear(t, x.Stat(attributes.CD), cd)
		liyueNear(t, x.Stat(attributes.ATKP), atk)
	}
}

func TestXiaoFeatheredFight(t *testing.T) {
	for _, cons := range []int{1, 6} {
		c, h := liyueTeam(t, cons, 1, "xiao", "yelan")
		x := c.Player.ByIndex(0)
		for range 2 {
			if _, err := x.Skill(nil); err != nil {
				t.Fatal(err)
			}
			advance(t, c, 35)
		}
		if _, err := x.Burst(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 85)
		for range 2 {
			jump, err := x.Jump(nil)
			if err != nil {
				t.Fatal(err)
			}
			c.Player.SetActionUsed(0, action.ActionJump, &jump)
			if _, err = x.HighPlungeAttack(nil); err != nil {
				t.Fatal(err)
			}
			advance(t, c, 70)
		}
		want, extra := 2, 0
		if cons == 6 {
			want, extra = 1, 3
		}
		if len(h["Feathered Fight"]) != want || len(h["Feathered Fight (C6)"]) != extra {
			t.Fatalf("C%d got %d base and %d extra hits", cons, len(h["Feathered Fight"]), len(h["Feathered Fight (C6)"]))
		}
		liyueNear(t, h["Feathered Fight"][0].Info.Mult, 4.5)
		for _, a := range h["Feathered Fight (C6)"] {
			liyueNear(t, a.Info.Mult, 2.5)
		}
	}
}
