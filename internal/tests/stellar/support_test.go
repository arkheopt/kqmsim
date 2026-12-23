package stellar_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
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
