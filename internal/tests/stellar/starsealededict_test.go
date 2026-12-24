package stellar_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

func edictTeam(t *testing.T, refine int) *core.Core {
	t.Helper()
	return newTeam(t, fmt.Sprintf(`mitya char lvl=90/90 cons=2 talent=10,10,10;
mitya add weapon="starsealededict" refine=%d lvl=90/90;
odette char lvl=90/90 cons=0 talent=10,10,10;
odette add weapon="dullblade" refine=1 lvl=1/20;
active mitya;
options hitlag=false iteration=1;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
mitya attack;`, refine))
}

func TestStarsealedEdict(t *testing.T) {
	for _, tc := range []struct {
		refine                   int
		cd, em, stackEM, stackCD float64
	}{
		{1, 0.24, 48, 24, 0.12},
		{2, 0.30, 60, 30, 0.15},
		{3, 0.36, 72, 36, 0.18},
		{4, 0.42, 84, 42, 0.21},
		{5, 0.48, 96, 48, 0.24},
	} {
		t.Run(fmt.Sprintf("R%d", tc.refine), func(t *testing.T) {
			c := edictTeam(t, tc.refine)
			m, other := c.Player.ByIndex(0), c.Player.ByIndex(1)
			stats, err := character.WeaponBaseStat(m.Weapon, catalog.WeaponMap[m.Weapon.Key])
			if err != nil {
				t.Fatal(err)
			}
			near(t, math.Round(stats[attributes.BaseATK]), 542)
			near(t, math.Round(stats[attributes.CD]*1000), 882)
			near(t, m.Stat(attributes.CD)-m.BaseStats[attributes.CD], tc.cd)
			base, otherBase := m.Stat(attributes.EM), other.Stat(attributes.EM)
			target := c.Combat.PrimaryTarget()
			react := func(actor int) {
				c.Events.Emit(event.OnMelt, target, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor}})
			}
			bonus := func(actor int, tag attacks.AttackTag) float64 {
				a := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag}}
				c.Player.ByIndex(actor).ApplyAttackMods(a, target)
				return a.Snapshot.Stats[attributes.CD]
			}
			const ssc = attacks.AttackTagDirectStellarConduct
			react(1)
			near(t, m.Stat(attributes.EM), base)
			c.Events.Emit(event.OnSkill)
			near(t, m.Stat(attributes.EM), base+tc.em)
			c.Events.Emit(event.OnMelt, target, &info.AttackEvent{Info: info.AttackInfo{SourceIsSim: true}})
			c.Events.Emit(event.OnShatter, target, &info.AttackEvent{})
			near(t, m.Stat(attributes.EM), base+tc.em)
			react(0)
			near(t, m.Stat(attributes.EM), base+tc.em+tc.stackEM)
			near(t, bonus(0, ssc), 0)
			swap(c, 1)
			c.Events.Emit(event.OnSkill)
			m.AddStatus(reactable.PolestarFieldKey, 1800, false)
			near(t, bonus(0, ssc), tc.stackCD)
			for range 3 {
				react(1)
			}
			near(t, m.Stat(attributes.EM), base+tc.em+3*tc.stackEM)
			near(t, other.Stat(attributes.EM), otherBase)
			near(t, bonus(0, ssc), 3*tc.stackCD)
			near(t, bonus(1, ssc), 0)
			near(t, bonus(0, attacks.AttackTagDirectStellarSwirl), 0)
			near(t, bonus(0, attacks.AttackTagElementalArt), 0)
			m.DeleteStatus(reactable.PolestarFieldKey)
			near(t, bonus(0, ssc), 0)
			near(t, m.Stat(attributes.EM), base+tc.em+3*tc.stackEM)

			tick(t, c, 120)
			swap(c, 0)
			c.Events.Emit(event.OnSkill)
			m.AddStatus(reactable.PolestarFieldKey, 1800, false)
			near(t, bonus(0, ssc), 0)
			near(t, m.Stat(attributes.EM), base+tc.em)
			tick(t, c, 1199)
			react(1)
			near(t, bonus(0, ssc), tc.stackCD)
			tick(t, c, 1)
			near(t, bonus(0, ssc), 0)
			near(t, m.Stat(attributes.EM), base)
			near(t, m.Stat(attributes.CD)-m.BaseStats[attributes.CD], tc.cd)
		})
	}
}

func TestStarsealedEdictMityaSupport(t *testing.T) {
	c := edictTeam(t, 1)
	m, other := c.Player.ByIndex(0), c.Player.ByIndex(1)
	base, otherBase := m.Stat(attributes.EM), other.Stat(attributes.EM)
	if err := c.Player.Exec(action.ActionSkill, keys.Mitya, nil); err != nil {
		t.Fatal(err)
	}
	tick(t, c, 25)
	swap(c, 1)
	apply(t, c, 1, attributes.Cryo)
	const shared = 123 + 2*30
	near(t, other.Stat(attributes.EM), otherBase+shared)
	near(t, m.Stat(attributes.EM), base+shared+48+24)
	a := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: 0, AttackTag: attacks.AttackTagDirectStellarConduct}}
	m.ApplyAttackMods(a, c.Combat.PrimaryTarget())
	near(t, a.Snapshot.Stats[attributes.CD], 0.12)
}
