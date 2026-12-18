package simulation_test

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func TestStellarSwirlCryoFrozen(t *testing.T) {
	for _, tc := range []struct {
		name, weapon    string
		level           int
		double, reverse bool
	}{
		{"sucrose", "apprenticesnotes", 90, false, false},
		{"sucrose", "apprenticesnotes", 90, false, true},
		{"jean", "sacrificialsword", 80, true, false},
	} {
		name := tc.name
		if tc.reverse {
			name += "/cryo-triggered-freeze"
		}
		t.Run(name, func(t *testing.T) {
			raw := fmt.Sprintf(`%[1]s char lvl=%[2]d/90 cons=0 talent=9,9,9;
%[1]s add weapon="%[3]s" refine=1 lvl=90/90;
%[1]s add stats cr=1;
citlali char lvl=90/90 cons=0 talent=9,9,9;
citlali add weapon="apprenticesnotes" refine=1 lvl=1/20;
citlali add stats cr=1;
mona char lvl=90/90 cons=0 talent=9,9,9;
mona add weapon="apprenticesnotes" refine=1 lvl=1/20;
mona add stats cr=1;
odette char lvl=90/90 cons=0 talent=9,9,9;
odette add weapon="dullblade" refine=1 lvl=1/20;
active %[1]s;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
%[1]s attack;
`, tc.name, tc.level, tc.weapon)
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
			target := c.Combat.PrimaryTarget()
			aura := target.(info.Reactable)
			driver := c.Player.ByIndex(0)
			for i, em := range []float64{0, 482, 503, 0} {
				c.Player.ByIndex(i).BaseStats[attributes.EM] = em
			}
			var contributors [][]int

			var hits []float64
			c.Events.Subscribe(event.OnSpecialReactionAttack, func(args ...any) {
				a := args[1].(*info.AttackEvent)
				if a.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
					return
				}
				if a.Info.ActorIndex == 0 {
					contributors = append(contributors, nil)
				}
				if len(contributors) == 0 {
					t.Fatal("missing Anemo contributor")
				}
				i := len(contributors) - 1
				contributors[i] = append(contributors[i], a.Info.ActorIndex)
			}, "ssw-sources")
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				a := args[1].(*info.AttackEvent)
				if a.Info.AttackTag == attacks.AttackTagReactionStellarSwirl {
					hits = append(hits, args[2].(float64))
				}
			}, "ssw-hits")
			apply := func(index int, ele attributes.Element) {
				c.QueueAttack(info.AttackInfo{ActorIndex: index, Element: ele, Durability: 25, ICDTag: attacks.ICDTagNone, AttackTag: attacks.AttackTagNormal}, combat.NewSingleTargetHit(target.Key()), 0, 0)
				advance(t, c, 1)
			}
			trigger := func() {
				if tc.double {
					_, err = driver.Skill(nil)
				} else {
					driver.ResetNormalCounter()
					_, err = driver.Attack(nil)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			apply(1, attributes.Cryo)
			trigger()
			advance(t, c, 160)
			if tc.reverse {
				aura.SetAuraDurability(info.ReactionModKeyCryo, 0, 1)
				apply(2, attributes.Hydro)
				apply(1, attributes.Cryo)
			} else {
				apply(1, attributes.Cryo)
				apply(2, attributes.Hydro)
			}
			advance(t, c, 45)
			if aura.GetAuraDurability(info.ReactionModKeyCryo) <= 12.5 || aura.GetAuraDurability(info.ReactionModKeyFrozen) <= 0 {
				t.Fatalf("missing coexisting auras: %v", aura.GetDurability())
			}
			if len(hits) != 2 {
				t.Fatalf("initial SSW: %v", hits)
			}
			mixed := hits[0]
			contributors = nil
			hits = nil
			var frozen, remaining info.Durability
			c.Events.Subscribe(event.OnStellarSwirl, func(args ...any) {
				frozen = aura.GetAuraDurability(info.ReactionModKeyFrozen)
				remaining = args[1].(*info.AttackEvent).Info.Durability
			}, "ssw-gauge")
			trigger()
			hitFrame := 17
			if tc.double {
				hitFrame = 21
			}
			advance(t, c, hitFrame)
			expected := frozen
			if tc.double {
				expected = max(0, frozen-remaining*.5)
			}
			if got := aura.GetAuraDurability(info.ReactionModKeyFrozen); frozen <= 0 || math.Abs(float64(got-expected)) > 1e-6 {
				t.Errorf("Frozen after SSW %g, want %g (before %g)", got, expected, frozen)
			}
			if got := aura.GetAuraDurability(info.ReactionModKeyCryo); (got > 0) == tc.double {
				t.Errorf("unexpected remaining Cryo %g", got)
			}
			advance(t, c, 190)
			want := [][]int{{0}, {0}}
			if tc.double {
				want = [][]int{{0}, {0, 1}, {0, 1}}
			}
			if !reflect.DeepEqual(contributors, want) {
				t.Errorf("contributors %v, want %v", contributors, want)
			}
			if len(hits) != len(want) {
				t.Fatalf("damage instances %v", hits)
			}
			if hits[0] <= 0 || hits[0] >= mixed {
				t.Errorf("solo damage %v, mixed %v", hits[0], mixed)
			}
			if tc.double && math.Abs(hits[1]-mixed) > 1e-5 {
				t.Errorf("Frozen hit %v, want %v", hits[1], mixed)
			}
			if math.Abs(hits[len(hits)-1]-hits[len(hits)-2]*2/.75) > 1e-5 {
				t.Errorf("unexpected vortex damage: %v", hits)
			}
		})
	}
}
