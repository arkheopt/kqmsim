package simulation_test

import (
	"fmt"
	"math"
	"strings"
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

type shenheSim struct {
	*core.Core
	t    *testing.T
	hits []info.AttackEvent
}

func newShenheSim(t *testing.T, cons, enabled, yang, targets int) *shenheSim {
	t.Helper()
	raw := fmt.Sprintf(`shenhe char lvl=90/90 cons=%d talent=10,10,10;
shenhe add weapon="blacktassel" refine=1 lvl=1/20;
ganyu char lvl=90/90 cons=0 talent=10,10,10;
ganyu add weapon="huntersbow" refine=1 lvl=1/20;
yelan char lvl=90/90 cons=0 talent=10,10,10;
yelan add weapon="huntersbow" refine=1 lvl=1/20;
mona char lvl=90/90 cons=0 talent=10,10,10;
mona add weapon="apprenticesnotes" refine=1 lvl=1/20;
active shenhe;
%s
shenhe attack;`, cons, strings.Repeat("target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;\n", targets))
	cfg, _, err := simulator.Parse(ast.NewFile(), raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Characters[0].Params = map[string]int{"enlightened": enabled}
	cfg.Characters[1].Params = map[string]int{"enlightened": yang}
	cfg.Settings.CollectStats = []string{""}
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = simulation.New(cfg, nil, c); err != nil {
		t.Fatal(err)
	}
	s := &shenheSim{Core: c, t: t}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		s.hits = append(s.hits, *args[1].(*info.AttackEvent))
	}, "shenhe-test")
	return s
}

func (s *shenheSim) near(got, want float64) {
	s.t.Helper()
	if math.Abs(got-want) > 1e-6 {
		s.t.Fatalf("frame %d: got %v, want %v", s.F, got, want)
	}
}

func (s *shenheSim) skill(hold int) info.AttackEvent {
	s.t.Helper()
	s.hits = nil
	if _, err := s.Player.ByIndex(0).Skill(map[string]int{"hold": hold}); err != nil {
		s.t.Fatal(err)
	}
	advance(s.t, s.Core, 40)
	if len(s.hits) == 0 {
		s.t.Fatal("missing skill hit")
	}
	return s.hits[0]
}

func (s *shenheSim) hit(actor int, tag attacks.AttackTag, ele attributes.Element) info.AttackEvent {
	s.t.Helper()
	s.hits = nil
	ai := info.AttackInfo{ActorIndex: actor, Abil: "test", AttackTag: tag, Element: ele, Mult: 1, ICDTag: attacks.ICDTagNone, ICDGroup: attacks.ICDGroupDefault}
	s.QueueAttack(ai, combat.NewCircleHitOnTarget(s.Combat.Player(), nil, 10), 0, 1)
	advance(s.t, s.Core, 2)
	if len(s.hits) == 0 {
		s.t.Fatal("missing test hit")
	}
	return s.hits[0]
}

func TestShenheA4AndQuota(t *testing.T) {
	for _, tc := range []struct {
		name                string
		cons, enabled, yang int
		bonus               float64
	}{
		{"legacy", 2, 0, 1, .15}, {"C0", 0, 1, 1, .15}, {"C1", 1, 1, 0, .15}, {"C2 without Accord", 2, 1, 0, .15}, {"C2 Accord", 2, 1, 1, .6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newShenheSim(t, tc.cons, tc.enabled, tc.yang, 1)
			if s.Player.ByIndex(0).Charges(action.ActionSkill) != 1+min(tc.cons, 1) {
				t.Fatal("wrong charges")
			}
			for _, hold := range []int{1, 0} {
				if tc.cons == 0 {
					s = newShenheSim(t, tc.cons, tc.enabled, tc.yang, 1)
				}
				s.skill(hold)
				quota := 5 + 2*hold
				if tc.cons > 0 && tc.enabled == 1 {
					quota += 2 + hold
				}
				for i, ch := range s.Player.Chars() {
					want := quota
					if i == 0 {
						want--
					}
					if ch.Tags["shenhe-quill"] != want {
						t.Fatalf("actor %d: expected %d quills, got %d", i, want, ch.Tags["shenhe-quill"])
					}
				}
				for i, tag := range []attacks.AttackTag{attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt, attacks.AttackTagElementalBurst} {
					want := tc.bonus
					if tc.enabled == 0 && hold == 1 && i >= 3 {
						want = 0
					}
					s.near(s.hit(3, tag, attributes.Pyro).Snapshot.Stats[attributes.DmgP], want)
				}
			}
			advance(t, s.Core, 560)
			want := 0.
			if tc.enabled == 0 {
				want = .15
			}
			s.near(s.hit(3, attacks.AttackTagNormal, attributes.Pyro).Snapshot.Stats[attributes.DmgP], want)
		})
	}
}

func TestShenheHydroAndGrandAccord(t *testing.T) {
	s := newShenheSim(t, 0, 1, 1, 1)
	s.skill(0)
	sh := s.Player.ByIndex(0)
	atk := sh.TotalAtk()
	s.near(s.hit(3, attacks.AttackTagElementalBurst, attributes.Hydro).Info.FlatDmg, 0)
	s.near(s.hit(3, attacks.AttackTagNormal, attributes.Cryo).Info.FlatDmg, .82181*atk)
	s.near(s.hit(2, attacks.AttackTagPlunge, attributes.Hydro).Info.FlatDmg, .82181*atk)
	s.Status.Add(keys.GrandAccordKey, 10)
	s.near(sh.TotalAtk(), atk+.3*sh.Stat(attributes.BaseATK))
	s.near(s.hit(2, attacks.AttackTagElementalBurst, attributes.Hydro).Info.FlatDmg, .82181*sh.TotalAtk())
	advance(t, s.Core, 12)
	s.near(s.hit(2, attacks.AttackTagElementalArt, attributes.Hydro).Info.FlatDmg, .82181*atk)
	if s.Player.ByIndex(2).Tags["shenhe-quill"] != 2 {
		t.Fatal("wrong Hydro quota")
	}
}

func TestShenheC6(t *testing.T) {
	for _, tc := range []struct {
		name          string
		enabled, yang int
	}{
		{"legacy", 0, 1}, {"without Accord", 1, 0}, {"Accord", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newShenheSim(t, 6, tc.enabled, tc.yang, 1)
			s.skill(0)
			for _, actor := range []int{1, 2} {
				ch := s.Player.ByIndex(actor)
				ele := ch.Base.Element
				cd := ch.Stat(attributes.CD)
				quill := .97019 * s.Player.ByIndex(0).TotalAtk()
				extra := .7 * float64(tc.enabled*tc.yang)
				if actor == 2 && extra == 0 {
					s.near(s.hit(actor, attacks.AttackTagNormal, ele).Info.FlatDmg, 0)
					continue
				}
				quota := ch.Tags["shenhe-quill"]
				s.near(s.hit(actor, attacks.AttackTagNormal, ele).Info.FlatDmg, quill)
				if ch.Tags["shenhe-quill"] != quota {
					t.Fatal("normal consumed quota")
				}
				for range quota {
					a := s.hit(actor, attacks.AttackTagElementalBurst, ele)
					s.near(a.Info.FlatDmg, quill)
					s.near(a.Snapshot.Stats[attributes.CD], cd+extra)
				}
				for i, tag := range []attacks.AttackTag{attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt, attacks.AttackTagElementalBurst} {
					a := s.hit(actor, tag, ele)
					if i < 2 && tc.enabled == 1 {
						s.near(a.Info.FlatDmg, quill)
						s.near(a.Snapshot.Stats[attributes.CD], cd+extra)
					} else {
						s.near(a.Info.FlatDmg, 0)
						s.near(a.Snapshot.Stats[attributes.CD], cd)
					}
				}
			}
			advance(t, s.Core, 600)
			s.near(s.hit(1, attacks.AttackTagExtra, attributes.Cryo).Info.FlatDmg, 0)
		})
	}
}

func TestShenheC4(t *testing.T) {
	for _, hold := range []int{0, 1} {
		for _, n := range []int{9, 10, 11, 50, 51, -1} {
			t.Run(fmt.Sprintf("hold=%d/stacks=%d", hold, n), func(t *testing.T) {
				s := newShenheSim(t, 6, 1, 1, 1)
				s.skill(0)
				for range 7 {
					s.hit(1, attacks.AttackTagElementalBurst, attributes.Cryo)
				}
				count := n
				if n < 0 {
					count = 11
				}
				for i := 8; i < count; i++ {
					s.hit(1, attacks.AttackTagExtra, attributes.Cryo)
				}
				if n < 0 {
					advance(t, s.Core, 3601)
					count = 0
				}
				var rawCR float64
				s.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
					rawCR = args[1].(*info.AttackEvent).Snapshot.Stats[attributes.CR]
				}, "shenhe-pre-resonance")
				second := s.skill(hold)
				s.near(second.Snapshot.Stats[attributes.DmgP], .6+.05*float64(min(count, 50)))
				bonus := 0.
				if count >= 10 {
					bonus = 1
				}
				s.near(rawCR-s.Player.ByIndex(0).Stat(attributes.CR), bonus)
			})
		}
	}
}

func TestShenheC6Targets(t *testing.T) {
	s := newShenheSim(t, 6, 1, 1, 2)
	s.skill(0)
	for range 4 {
		s.hit(2, attacks.AttackTagElementalBurst, attributes.Hydro)
	}
	if len(s.hits) != 2 {
		t.Fatal("expected two hits")
	}
	cd := s.Player.ByIndex(2).Stat(attributes.CD)
	s.near(s.hits[0].Info.FlatDmg, .97019*s.Player.ByIndex(0).TotalAtk())
	s.near(s.hits[0].Snapshot.Stats[attributes.CD], cd+.7)
	s.near(s.hits[1].Info.FlatDmg, 0)
	s.near(s.hits[1].Snapshot.Stats[attributes.CD], cd)
}

func TestShenheGanyu(t *testing.T) {
	for _, cons := range []int{0, 6} {
		s := newShenheSim(t, cons, 1, 1, 1)
		s.skill(1)
		g := s.Player.ByIndex(1)
		if _, err := g.Skill(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, s.Core, 30)
		quota := g.Tags["shenhe-quill"]
		s.hits = nil
		if _, err := g.Aimed(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, s.Core, 140)
		if len(s.hits) != 3 {
			t.Fatalf("expected three hits, got %d", len(s.hits))
		}
		mult, extra := .82181, 0.
		if cons == 6 {
			mult, extra = .97019, .7
		} else {
			quota -= 3
		}
		for i, name := range []string{"Frostflake Arrow", "Frostflake Arrow Bloom", "Frostflake Arrow Bloom (Sagefrost Codex)"} {
			a := s.hits[i]
			if a.Info.Abil != name {
				t.Fatalf("expected %s, got %s", name, a.Info.Abil)
			}
			s.near(a.Info.FlatDmg, mult*s.Player.ByIndex(0).TotalAtk())
			s.near(a.Snapshot.Stats[attributes.CD], g.Stat(attributes.CD)+extra)
		}
		if g.Tags["shenhe-quill"] != quota {
			t.Fatal("wrong quota after Ganyu charged attack")
		}
	}
}
