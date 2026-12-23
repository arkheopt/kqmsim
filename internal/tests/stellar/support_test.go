package stellar_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

const (
	danica = iota
	mitya
	odette
	ana
)

func team(t *testing.T, cons, refine int) *core.Core {
	t.Helper()
	raw := fmt.Sprintf(`danica char lvl=90/90 cons=%d talent=10,10,10;
danica add weapon="torrentsofspring" refine=%d lvl=90/90;
mitya char lvl=90/90 cons=2 talent=10,10,10;
mitya add weapon="apprenticesnotes" refine=1 lvl=1/20;
odette char lvl=90/90 cons=2 talent=10,10,10;
odette add weapon="dullblade" refine=1 lvl=1/20;
anastasya char lvl=90/90 cons=6 talent=10,10,10;
anastasya add weapon="huntersbow" refine=1 lvl=1/20;
active anastasya;
options hitlag=false iteration=1;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
anastasya attack;`, cons, refine)
	return newTeam(t, raw)
}

func newTeam(t *testing.T, raw string) *core.Core {
	t.Helper()
	cfg, _, err := simulator.Parse(ast.NewFile(), raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Settings.CollectStats = []string{""}
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = simulation.New(cfg, nil, c); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 1)
	return c
}

func tick(t *testing.T, c *core.Core, n int) {
	t.Helper()
	for range n {
		c.F++
		if err := c.Tick(); err != nil {
			t.Fatal(err)
		}
	}
}

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > 1e-6 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func swap(c *core.Core, next int) {
	prev := c.Player.Active()
	c.Player.SetActive(next)
	c.Events.Emit(event.OnCharacterSwap, prev, next)
}

func apply(t *testing.T, c *core.Core, actor int, ele attributes.Element) {
	t.Helper()
	c.QueueAttack(info.AttackInfo{ActorIndex: actor, Element: ele, Durability: 25, AttackTag: attacks.AttackTagNormal, ICDTag: attacks.ICDTagNone, Mult: 1}, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
	tick(t, c, 1)
}

func TestDanicaSupport(t *testing.T) {
	for _, cons := range []int{1, 2} {
		c := team(t, cons, 1)
		d := c.Player.ByIndex(danica)
		swap(c, danica)
		if d.StatusIsActive("danica-maid-defend") != (cons == 2) {
			t.Fatalf("C%d entry", cons)
		}
		if cons == 1 {
			continue
		}
		tick(t, c, 61)
		if !c.Combat.PrimaryTarget().(info.Enemy).ResistModIsActive("danica-a1-electro") {
			t.Fatal("missing anchor")
		}
		hit := func(i int, tag attacks.AttackTag) float64 {
			a := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: i, AttackTag: tag}}
			c.Events.Emit(event.OnEnemyHit, c.Combat.PrimaryTarget(), a)
			return a.Info.FlatDmg
		}
		bonus := 0.8 * d.TotalAtk()
		near(t, hit(ana, attacks.AttackTagDirectStellarSwirl), 0)
		for range 10 {
			near(t, hit(ana, attacks.AttackTagDirectStellarConduct), bonus)
		}
		near(t, hit(ana, attacks.AttackTagDirectStellarConduct), 0)
		near(t, hit(mitya, attacks.AttackTagDirectStellarConduct), bonus)
		if _, err := d.Skill(nil); err != nil {
			t.Fatal(err)
		}
		tick(t, c, 45)
		near(t, hit(ana, attacks.AttackTagDirectStellarConduct), 0)
		for range 9 {
			near(t, hit(danica, attacks.AttackTagDirectStellarConduct), bonus)
		}
		near(t, hit(danica, attacks.AttackTagDirectStellarConduct), 0)
		swap(c, ana)
		tick(t, c, 16*60)
		apply(t, c, ana, attributes.Cryo)
		tick(t, c, 10)
		apply(t, c, ana, attributes.Cryo)
		swap(c, danica)
		near(t, hit(ana, attacks.AttackTagDirectStellarConduct), 0.8*d.TotalAtk())
	}
}

func TestDanicaBurst(t *testing.T) {
	c := team(t, 2, 1)
	d := c.Player.ByIndex(danica)
	d.AddStatus(reactable.PolestarFieldKey, 600, false)
	swap(c, danica)
	tick(t, c, 62)
	var hits []float64
	c.Events.Subscribe(event.OnEnemyHit, func(a ...any) {
		ai := a[1].(*info.AttackEvent).Info
		if ai.ActorIndex == danica && ai.AttackTag == attacks.AttackTagDirectStellarConduct {
			hits = append(hits, ai.Mult)
		}
	}, "test")
	if _, err := d.Burst(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 180)
	if len(hits) != 2 {
		t.Fatalf("burst hits %v", hits)
	}
	near(t, hits[0], 0.79589)
	near(t, hits[1], 1.19333)
	base := d.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK()
	near(t, c.Player.ByIndex(ana).Stat(attributes.ATK), 2*min(base*0.1, 400))
	d.DeleteStatus("danica-maid-defend")
	near(t, c.Player.ByIndex(ana).Stat(attributes.ATK), 0)
}

func TestTorrentsOfSpring(t *testing.T) {
	for _, r := range []int{1, 5} {
		c := team(t, 1, r)
		d := c.Player.ByIndex(danica)
		driver := c.Player.ByIndex(ana)
		stats, err := character.WeaponBaseStat(d.Weapon, catalog.WeaponMap[d.Weapon.Key])
		if err != nil {
			t.Fatal(err)
		}
		near(t, math.Round(stats[attributes.BaseATK]), 741)
		near(t, math.Round(stats[attributes.ATKP]*1000), 165)
		base := d.Stat(attributes.ATKP)
		atk := 0.12 + 0.04*float64(r)
		near(t, base-d.BaseStats[attributes.ATKP], atk)
		bonus := 0.15 + 0.05*float64(r)
		ssc := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}
		near(t, driver.ReactBonus(ssc), 0)
		apply(t, c, mitya, attributes.Electro)
		near(t, driver.ReactBonus(ssc), 0)
		apply(t, c, danica, attributes.Electro)
		near(t, driver.ReactBonus(ssc), bonus)
		near(t, d.ReactBonus(ssc), 0)
		near(t, driver.ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarSwirl}), 0)
		c.QueueAttack(info.AttackInfo{ActorIndex: danica, Element: attributes.Electro, AttackTag: ssc.AttackTag, Mult: 1}, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
		tick(t, c, 1)
		near(t, driver.ReactBonus(ssc), 2*bonus)
		near(t, d.Stat(attributes.ATKP), base+atk)
		swap(c, danica)
		near(t, d.ReactBonus(ssc), 2*bonus)
		near(t, driver.ReactBonus(ssc), 0)
		tick(t, c, 901)
		near(t, d.Stat(attributes.ATKP), base)
		near(t, d.ReactBonus(ssc), 0)
		apply(t, c, ana, attributes.Cryo)
		apply(t, c, danica, attributes.Electro)
		near(t, d.ReactBonus(ssc), 2*bonus)
	}
}

func TestMityaSupport(t *testing.T) {
	c := team(t, 1, 1)
	e := c.Combat.PrimaryTarget().(info.Enemy)
	check := func(want bool) {
		t.Helper()
		for _, key := range []string{"mitya-c2-cryo", "mitya-c2-electro"} {
			if e.ResistModIsActive(key) != want {
				t.Fatalf("%s at frame %d, want %t", key, c.F, want)
			}
		}
	}
	const firstBeaconEM = 30
	var em []float64
	for _, ch := range c.Player.Chars() {
		em = append(em, ch.Stat(attributes.EM))
	}
	if _, err := c.Player.ByIndex(mitya).Skill(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 24)
	for i, ch := range c.Player.Chars() {
		near(t, ch.Stat(attributes.EM), em[i]+123+firstBeaconEM)
	}
	check(false)
	apply(t, c, ana, attributes.Cryo)
	check(true)
	c.Combat.SetEnemyPos(0, info.Point{X: 20})
	check(false)
	c.Combat.SetEnemyPos(0, info.Point{Y: 2.4})
	check(true)
	tick(t, c, 361)
	check(false)
	tick(t, c, 1200)
	for i, ch := range c.Player.Chars() {
		near(t, ch.Stat(attributes.EM), em[i])
	}
}

func TestOdetteC2(t *testing.T) {
	c := team(t, 1, 1)
	o := c.Player.ByIndex(odette)
	driver := c.Player.ByIndex(ana)
	self, other := o.Stat(attributes.ATKP), driver.Stat(attributes.ATKP)
	e := c.Combat.PrimaryTarget().(info.Enemy)
	check := func(cryo, electro, anemo bool) {
		t.Helper()
		for k, want := range map[string]bool{"cryo": cryo, "electro": electro, "anemo": anemo} {
			if e.ResistModIsActive("odette-c2-"+k) != want {
				t.Fatalf("%s at %d, want %t", k, c.F, want)
			}
		}
	}
	swap(c, odette)
	if _, err := o.Skill(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 25)
	near(t, o.Stat(attributes.ATKP)-self, 0.42)
	near(t, driver.Stat(attributes.ATKP)-other, 0)
	check(false, false, false)
	o.AddStatus(reactable.SswKey, 480, false)
	check(true, false, true)
	o.AddStatus(reactable.PolestarFieldKey, 90, false)
	check(true, true, false)
	swap(c, ana)
	tick(t, c, 60)
	near(t, driver.Stat(attributes.ATKP)-other, 0.14)
	near(t, o.Stat(attributes.ATKP)-self, 0.28)
	tick(t, c, 120)
	check(true, false, true)
	near(t, driver.Stat(attributes.ATKP)-other, 0.42)
	near(t, o.Stat(attributes.ATKP)-self, 0)
	tick(t, c, 1100)
	check(false, false, false)
	near(t, driver.Stat(attributes.ATKP)-other, 0)
}

func elevation(c *core.Core, actor int, tag attacks.AttackTag) float64 {
	a := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag}}
	if tag.IsStellarReact() {
		c.Events.Emit(event.OnSpecialReactionAttack, c.Combat.PrimaryTarget(), a)
	} else {
		c.Events.Emit(event.OnApplyAttack, a)
	}
	return a.Info.Elevation
}

func TestAnastasyaLoveC6(t *testing.T) {
	c := team(t, 1, 1)
	a := c.Player.ByIndex(ana)
	var hits int
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if strings.HasPrefix(ai.Abil, "Triumph (C6)") {
			hits++
			near(t, ai.Mult, 4.73167*2)
		}
	}, "test")
	near(t, elevation(c, ana, attacks.AttackTagDirectStellarConduct), 0.05)
	if _, err := a.Skill(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 40)
	swap(c, odette)
	tick(t, c, 30)
	swap(c, mitya)
	tick(t, c, 30)
	swap(c, ana)
	tick(t, c, 30)
	if hits != 1 {
		t.Fatalf("Triumph count %d", hits)
	}
	near(t, elevation(c, ana, attacks.AttackTagDirectStellarConduct), 0.15)
	near(t, elevation(c, mitya, attacks.AttackTagReactionStellarSwirl), 0.15)
	near(t, elevation(c, mitya, attacks.AttackTagNormal), 0)
	tick(t, c, 30*60)
	near(t, elevation(c, ana, attacks.AttackTagDirectStellarConduct), 0.05)
}

func TestAnastasyaHonorC6(t *testing.T) {
	for _, swirl := range []bool{false, true} {
		c := team(t, 1, 1)
		a := c.Player.ByIndex(ana)
		if swirl {
			a.AddStatus(reactable.SswKey, 480, false)
		}
		cd := a.Stat(attributes.CD)
		var hits int
		c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
			hit := args[1].(*info.AttackEvent)
			if !strings.HasPrefix(hit.Info.Abil, "Doom 3 (C6)") {
				return
			}
			hits++
			mult := 3.31217
			if swirl {
				mult = 4.96825
			}
			near(t, hit.Info.Mult, 2.5*mult)
			near(t, hit.Info.Elevation, 0.25)
			near(t, hit.Snapshot.Stats[attributes.CD]-cd, 4*0.12*1.3)
			near(t, hit.Snapshot.Stats[attributes.EM], 2*60*1.3)
		}, "test")
		if _, err := a.Skill(map[string]int{"hold": 1}); err != nil {
			t.Fatal(err)
		}
		tick(t, c, 56)
		if ready, _ := a.ActionReady(action.ActionSkill, map[string]int{"hold": 1}); ready {
			t.Fatal("hold used C6")
		}
		if _, err := a.Skill(nil); err != nil {
			t.Fatal(err)
		}
		tick(t, c, 102)
		if hits != 1 {
			t.Fatalf("Doom count %d", hits)
		}
		if ready, _ := a.ActionReady(action.ActionSkill, nil); ready {
			t.Fatal("Doom repeated")
		}
		near(t, a.Stat(attributes.CD)-cd, 0.12*1.3)
		near(t, elevation(c, odette, attacks.AttackTagDirectStellarConduct), 0.05)
		tick(t, c, 900)
		near(t, elevation(c, ana, attacks.AttackTagReactionStellarSwirl), 0.25)
		near(t, elevation(c, mitya, attacks.AttackTagDirectStellarSwirl), 0.05)
		tick(t, c, 900)
		near(t, elevation(c, ana, attacks.AttackTagDirectStellarConduct), 0.05)
	}
}

func TestAnastasyaC6SealWindow(t *testing.T) {
	c := team(t, 1, 1)
	a := c.Player.ByIndex(ana)
	if _, err := a.Skill(map[string]int{"hold": 1}); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 56)
	if _, err := a.Burst(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 122)
	if ready, _ := a.ActionReady(action.ActionSkill, nil); !ready {
		t.Fatal("missing C6 during seal")
	}
	for _, frames := range []int{21, 33, 25, 44, 79, 21} {
		if _, err := a.Attack(nil); err != nil {
			t.Fatal(err)
		}
		tick(t, c, frames)
	}
	if ready, _ := a.ActionReady(action.ActionSkill, nil); ready {
		t.Fatal("C6 still available after seal broke")
	}
	if ready, _ := a.ActionReady(action.ActionSkill, map[string]int{"unseal": 1}); !ready {
		t.Fatal("normal unseal unavailable")
	}
}

func TestDanicaRoyalGuardNormals(t *testing.T) {
	c := team(t, 2, 1)
	c.Player.SetActive(danica)
	d := c.Player.ByIndex(danica)
	if _, err := d.Skill(nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 61)
	hits := 0
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if ai.ActorIndex == danica && ai.AttackTag == attacks.AttackTagNormal {
			if ai.Element != attributes.Electro || !ai.IgnoreInfusion {
				t.Fatal("expected non-overridable Electro")
			}
			hits++
		}
	}, "test")
	for _, frames := range []int{38, 46, 31, 106} {
		if _, err := d.Attack(nil); err != nil {
			t.Fatal(err)
		}
		tick(t, c, frames)
	}
	if hits != 5 {
		t.Fatalf("anchor hits %d, want 5", hits)
	}
}

func TestDanicaChorusDamage(t *testing.T) {
	c := team(t, 2, 1)
	swap(c, danica)
	tick(t, c, 65)
	swap(c, ana)
	d := c.Player.ByIndex(danica)
	driver := c.Player.ByIndex(ana)
	driver.BaseStats[attributes.CR] = -1
	driver.BaseStats[attributes.EM] = 500
	var damage []float64
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if args[1].(*info.AttackEvent).Info.Abil == "probe" {
			damage = append(damage, args[2].(float64))
		}
	}, "test")
	for range 11 {
		c.QueueAttack(info.AttackInfo{ActorIndex: ana, Abil: "probe", Element: attributes.Cryo, AttackTag: attacks.AttackTagDirectStellarConduct, IgnoreDefPercent: 1, Mult: 1}, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
		tick(t, c, 1)
	}
	if len(damage) != 11 {
		t.Fatalf("probe count %d", len(damage))
	}
	for _, hit := range damage[:10] {
		near(t, hit-damage[10], 0.8*d.TotalAtk()*0.9*1.05)
	}
}
