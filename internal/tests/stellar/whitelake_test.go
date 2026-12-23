package stellar_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

func whitelakeTeam(t *testing.T, refine int) *core.Core {
	t.Helper()
	return newTeam(t, fmt.Sprintf(`odette char lvl=90/90 cons=0 talent=10,10,10;
odette add weapon="whitelakefrostfeather" refine=%d lvl=90/90;
sucrose char lvl=90/90 cons=0 talent=10,10,10;
sucrose add weapon="apprenticesnotes" refine=1 lvl=1/20;
active sucrose;
options hitlag=false iteration=1;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
sucrose attack;`, refine))
}

func TestWhitelakeFrostfeather(t *testing.T) {
	for _, tc := range []struct {
		refine          int
		atk, cd, energy float64
	}{{1, 0.08, 0.5, 4}, {3, 0.12, 0.8, 5}, {5, 0.16, 1.1, 6}} {
		t.Run(fmt.Sprintf("R%d", tc.refine), func(t *testing.T) {
			c := whitelakeTeam(t, tc.refine)
			o := c.Player.ByIndex(0)
			target := c.Combat.PrimaryTarget()
			stats, err := character.WeaponBaseStat(o.Weapon, catalog.WeaponMap[o.Weapon.Key])
			if err != nil {
				t.Fatal(err)
			}
			near(t, math.Round(stats[attributes.BaseATK]), 674)
			near(t, math.Round(stats[attributes.CR]*1000), 221)
			base := o.Stat(attributes.ATKP)
			o.Energy = 0
			attack := func(actor int, tag attacks.AttackTag) *info.AttackEvent {
				return &info.AttackEvent{Info: info.AttackInfo{ActorIndex: actor, AttackTag: tag}}
			}
			hit := func(actor int, tag attacks.AttackTag) {
				c.Events.Emit(event.OnEnemyHit, target, attack(actor, tag))
			}
			bonus := func(actor int, tag attacks.AttackTag) float64 {
				a := attack(actor, tag)
				c.Player.ByIndex(actor).ApplyAttackMods(a, target)
				if tag.IsStellarReact() {
					c.Events.Emit(event.OnSpecialReactionAttack, target, a, 1)
				}
				near(t, a.Snapshot.Stats[attributes.CR], 0)
				return a.Snapshot.Stats[attributes.CD]
			}
			const skill = attacks.AttackTagElementalArt
			const ssc = attacks.AttackTagDirectStellarConduct
			const ssw = attacks.AttackTagReactionStellarSwirl
			hit(1, skill)
			hit(0, attacks.AttackTagElementalBurst)
			near(t, o.Stat(attributes.ATKP), base)
			hit(0, skill)
			hit(0, skill)
			tick(t, c, 5)
			hit(0, skill)
			near(t, o.Stat(attributes.ATKP), base+tc.atk)
			tick(t, c, 1)
			hit(0, attacks.AttackTagElementalArtHold)
			near(t, o.Stat(attributes.ATKP), base+2*tc.atk)
			near(t, bonus(0, ssc), 0)
			c.Events.Emit(event.OnStellarConduct, target, attack(0, skill))
			near(t, o.Energy, 0)

			tick(t, c, 6)
			hit(0, skill)
			near(t, o.Stat(attributes.ATKP), base+3*tc.atk)
			near(t, bonus(0, ssc), tc.cd)
			near(t, bonus(0, attacks.AttackTagDirectStellarSwirl), tc.cd)
			near(t, bonus(0, ssw), tc.cd)
			near(t, bonus(1, ssw), 0)
			near(t, bonus(0, skill), 0)
			near(t, bonus(0, attacks.AttackTagDirectLunarBloom), 0)
			c.Events.Emit(event.OnStellarSwirl, target, attack(1, skill))
			c.Events.Emit(event.OnEnemyDamage, target, attack(0, skill), 1.0, false)
			near(t, o.Energy, 0)
			c.Events.Emit(event.OnStellarConduct, target, attack(0, skill))
			near(t, o.Energy, tc.energy)
			tick(t, c, 209)
			c.Events.Emit(event.OnEnemyDamage, target, attack(0, ssc), 1.0, false)
			near(t, o.Energy, tc.energy)
			tick(t, c, 1)
			c.Events.Emit(event.OnEnemyDamage, target, attack(0, ssc), 1.0, false)
			near(t, o.Energy, 2*tc.energy)
			tick(t, c, 210)
			c.Events.Emit(event.OnStellarSwirl, target, attack(0, skill))
			near(t, o.Energy, 3*tc.energy)

			hit(0, skill)
			tick(t, c, 48)
			near(t, o.Stat(attributes.ATKP), base+3*tc.atk)
			tick(t, c, 6)
			near(t, o.Stat(attributes.ATKP), base+2*tc.atk)
			near(t, bonus(0, ssc), 0)
			near(t, bonus(0, ssw), 0)
			tick(t, c, 6)
			near(t, o.Stat(attributes.ATKP), base+tc.atk)
			tick(t, c, 420)
			near(t, o.Stat(attributes.ATKP), base)
		})
	}
}

func TestWhitelakeOdetteRecast(t *testing.T) {
	c := whitelakeTeam(t, 1)
	swap(c, 0)
	o := c.Player.ByIndex(0)
	o.Energy = 0
	var restored float64
	c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
		if args[0] == o && args[3] == "whitelake-frostfeather" {
			restored += args[2].(float64)
		}
	}, "whitelake-test")
	for _, delay := range []int{42, 70} {
		if _, err := o.Skill(nil); err != nil {
			t.Fatal(err)
		}
		tick(t, c, delay)
	}
	near(t, restored, 4)
}
