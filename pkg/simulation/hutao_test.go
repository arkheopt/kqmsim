package simulation_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type taoSim struct {
	*core.Core
	sim   *simulation.Simulation
	t     *testing.T
	h     *character.CharWrapper
	hits  map[string][]info.AttackEvent
	heals []float64
}

func newTao(t *testing.T, cons, enabled, yin, targets int, rotation string) *taoSim {
	t.Helper()
	if rotation == "" {
		rotation = "hutao attack;"
	}
	raw := fmt.Sprintf(`hutao char lvl=90/90 cons=%d talent=10,10,10 +params=[enlightened=%d,walk_n1=18];
hutao add weapon="blacktassel" refine=1 lvl=1/20;
yelan char lvl=90/90 cons=0 talent=10,10,10 +params=[enlightened=%d];
yelan add weapon="huntersbow" refine=1 lvl=1/20;
diona char lvl=90/90 cons=0 talent=10,10,10;
diona add weapon="huntersbow" refine=1 lvl=1/20;
active hutao;
%s
%s`, cons, enabled, yin, strings.Repeat("target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;\n", targets), rotation)
	file := ast.NewFile()
	cfg, node, err := simulator.Parse(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Settings.CollectStats = []string{""}
	cfg.Settings.Duration = 10
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := eval.NewEvaluator(file, node, c)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := simulation.New(cfg, ev, c)
	if err != nil {
		t.Fatal(err)
	}
	s := &taoSim{Core: c, sim: sim, t: t, h: c.Player.ByIndex(0), hits: map[string][]info.AttackEvent{}}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		s.hits[a.Info.Abil] = append(s.hits[a.Info.Abil], *a)
	}, "tao-test")
	c.Events.Subscribe(event.OnHeal, func(args ...any) { s.heals = append(s.heals, args[2].(float64)) }, "tao-test")
	return s
}
func (s *taoSim) wait(n int) { advance(s.t, s.Core, n) }
func (s *taoSim) check(key string, want any) {
	s.t.Helper()
	got, err := s.h.Condition([]string{key})
	if err != nil || got != want {
		s.t.Fatalf("frame %d: %s got %v, want %v (%v)", s.F, key, got, want, err)
	}
}
func (s *taoSim) near(got, want float64) {
	s.t.Helper()
	if math.Abs(got-want) > 1e-6 {
		s.t.Fatalf("frame %d: got %v, want %v", s.F, got, want)
	}
}
func (s *taoSim) skill() {
	if _, err := s.h.Skill(nil); err != nil {
		s.t.Fatal(err)
	}
	s.wait(32)
}
func (s *taoSim) normal(index int) action.Info {
	s.h.NormalCounter = index
	a, err := s.h.Attack(nil)
	if err != nil {
		s.t.Fatal(err)
	}
	s.wait(36)
	return a
}
func (s *taoSim) charge() info.AttackEvent {
	if _, err := s.h.ChargeAttack(nil); err != nil {
		s.t.Fatal(err)
	}
	s.wait(45)
	hits := s.hits["Charge Attack"]
	if len(hits) == 0 {
		s.t.Fatal("missing CA")
	}
	return hits[len(hits)-1]
}

func TestHuTaoC1(t *testing.T) {
	for n := 0; n <= 4; n++ {
		s := newTao(t, 1, 1, 1, 1, "")
		s.skill()
		for i := range n {
			s.normal(i)
		}
		s.check("c1-stacks", min(n, 3))
		atk := s.h.TotalAtk()
		a := s.charge()
		s.near(a.Info.Mult, 2.42565*1.05)
		scaling := [...]float64{0, .3, .6, 4, 4}[n]
		s.near(a.Info.FlatDmg, scaling*atk)
		s.near(a.Snapshot.Stats[attributes.DmgP], .20)
		s.check("c1-stacks", 0)
	}
}

func TestHuTaoC1Limit(t *testing.T) {
	s := newTao(t, 1, 1, 1, 2, "")
	s.normal(0)
	s.near(s.hits["Normal 0"][0].Snapshot.Stats[attributes.DmgP], 0)
	s.skill()
	for i := range 4 {
		s.normal(4)
		want := 1
		if i == 3 {
			want = 0
		}
		s.check("c1-stacks", want)
		s.charge()
		s.check("c1-ca-count", i+1)
	}
}

func TestHuTaoC2(t *testing.T) {
	s := newTao(t, 2, 1, 1, 1, "")
	s.normal(0)
	base := s.hits["Normal 0"][0].Info.Mult
	s.skill()
	hp := s.h.MaxHP()
	s.normal(0)
	first := s.hits["Normal 0"][1]
	s.near(first.Info.FlatDmg, 0)
	s.near(first.Info.Mult, base*1.5)
	s.normal(1)
	s.near(s.hits["Normal 1"][0].Info.FlatDmg, .03*hp)
	atk := s.h.TotalAtk()
	s.near(s.charge().Info.FlatDmg, .6*atk+.0333*hp)
	s.wait(150)
	if len(s.hits["Blood Blossom"]) != 1 {
		t.Fatal("refresh reset the tick timer")
	}
	s.near(s.hits["Blood Blossom"][0].Info.FlatDmg, .1*hp)
}

func TestHuTaoA1(t *testing.T) {
	s := newTao(t, 0, 1, 1, 1, "")
	h, y, d := s.h, s.Player.ByIndex(1), s.Player.ByIndex(2)
	cr, ycr, dcr := h.Stat(attributes.CR), y.Stat(attributes.CR), d.Stat(attributes.CR)
	s.skill()
	s.near(h.Stat(attributes.CR)-cr, .12)
	s.near(y.Stat(attributes.CR)-ycr, .12)
	s.near(d.Stat(attributes.CR)-dcr, 0)
	h.ExtendStatus("paramita", 60)
	s.wait(540)
	s.near(y.Stat(attributes.CR)-ycr, .12)
	s.near(d.Stat(attributes.CR)-dcr, 0)
	s.wait(50)
	s.near(h.Stat(attributes.CR), cr)
	s.near(y.Stat(attributes.CR)-ycr, .12)
	s.near(d.Stat(attributes.CR)-dcr, .12)
	s.wait(480)
	s.near(y.Stat(attributes.CR), ycr)
}

func TestHuTaoA4(t *testing.T) {
	s := newTao(t, 0, 1, 0, 1, "")
	s.check("accord", false)
	for _, tc := range []struct{ hp, bonus float64 }{{.8, 0}, {.75, .33}, {.51, .33}, {.5, .44}} {
		s.h.SetHPByRatio(tc.hp)
		s.near(s.h.Stat(attributes.PyroP), tc.bonus)
	}
	s.Player.Heal(info.HealInfo{Target: 0, Src: .15 * s.h.MaxHP()})
	s.check("a4-linger", true)
	s.wait(200)
	s.Player.Heal(info.HealInfo{Target: 0, Src: s.h.MaxHP()})
	s.near(s.h.Stat(attributes.PyroP), .44)
	s.wait(281)
	s.near(s.h.Stat(attributes.PyroP), 0)
}

func TestHuTaoC6(t *testing.T) {
	s := newTao(t, 6, 1, 1, 1, "")
	s.h.SetHPByRatio(.4)
	s.Player.Drain(info.DrainInfo{ActorIndex: 1, Amount: 100})
	s.check("c6-active", false)
	s.h.SetHPByRatio(.7)
	cd := s.h.Stat(attributes.CD)
	s.Status.Add(keys.GrandAccordKey, 600)
	s.skill()
	s.check("c6-active", true)
	s.check("c6-ready", false)
	s.near(s.h.Stat(attributes.CD), cd+.4+.17*1.5)
	s.Player.Drain(info.DrainInfo{ActorIndex: 0, Amount: s.h.MaxHP()})
	s.near(s.h.CurrentHPRatio(), .4)
	s.check("c6-revive-ready", false)
	s.wait(1801)
	s.check("c6-ready", true)
	s.check("c6-revive-ready", false)
	s.wait(1800)
	s.check("c6-revive-ready", true)
}

func TestHuTaoC6OneHP(t *testing.T) {
	s := newTao(t, 6, 1, 1, 1, "")
	s.h.SetHPByAmount(1)
	s.wait(2)
	s.near(s.h.CurrentHP(), 1+.4*s.h.MaxHP())
	s.check("c6-active", true)
	s.check("c6-revive-ready", false)
	s.h.SetHPByAmount(1)
	s.wait(125)
	s.near(s.h.CurrentHP(), 1)
}

func TestHuTaoWalk(t *testing.T) {
	s := newTao(t, 1, 1, 1, 1, "hutao skill, attack, walk, attack, charge, walk, attack, burst, walk;")
	if _, err := s.sim.Run(); err != nil {
		t.Fatal(err)
	}
	if len(s.hits["Normal 0"]) != 3 || len(s.hits["Charge Attack"]) != 1 {
		t.Fatalf("unexpected N1 or CA count %d/%d", len(s.hits["Normal 0"]), len(s.hits["Charge Attack"]))
	}
}

func TestHuTaoSpiritSoother(t *testing.T) {
	for _, tc := range []struct {
		n, enabled, yin int
		hp, mult, heal  float64
	}{
		{1, 1, 1, .5, 10.6744, .272}, {1, 1, 1, .6, 9.43952, .204}, {1, 1, 0, .4, 10.6744, .136}, {1, 0, 1, .6, 4.93952, .102}, {2, 1, 1, .3, 10.6744, .136}, {6, 1, 1, .2, 10.6744, .136},
	} {
		s := newTao(t, 4, tc.enabled, tc.yin, tc.n, "")
		s.h.SetHPByRatio(tc.hp)
		if _, err := s.h.Burst(nil); err != nil {
			t.Fatal(err)
		}
		s.wait(80)
		hits := append(s.hits["Spirit Soother"], s.hits["Spirit Soother (Low HP)"]...)
		if len(hits) != tc.n || len(s.heals) != min(tc.n, 5) {
			t.Fatalf("targets %d: got %d hits and %d heals", tc.n, len(hits), len(s.heals))
		}
		for _, a := range hits {
			s.near(a.Info.Mult, tc.mult)
		}
		for _, amount := range s.heals {
			s.near(amount, tc.heal*s.h.MaxHP())
		}
	}
}

func TestHuTaoFrames(t *testing.T) {
	s := newTao(t, 0, 1, 1, 1, "")
	for _, pp := range []bool{false, true} {
		if pp {
			s.skill()
		}
		for i, want := range []int{18, 12, 26, 29, 37, 72} {
			if pp && i == 4 {
				want = 36
			}
			a := s.normal(i)
			if got := a.Frames(action.ActionWalk); got != want {
				t.Fatalf("N%d walk %d, want %d", i+1, got, want)
			}
		}
	}
}

func TestHuTaoLegacy(t *testing.T) {
	s := newTao(t, 6, 0, 1, 1, "")
	s.h.SetHPByRatio(.6)
	s.skill()
	s.check("accord", false)
	s.check("c6-active", false)
	s.near(s.h.Stat(attributes.PyroP), .33)
	s.normal(0)
	s.check("c1-stacks", 0)
	a := s.charge()
	s.near(a.Info.Mult, 2.42565)
	s.near(a.Info.FlatDmg, 0)
	s.near(a.Snapshot.Stats[attributes.DmgP], 0)
}

func TestHuTaoA1Refresh(t *testing.T) {
	s := newTao(t, 0, 1, 1, 1, "")
	y := s.Player.ByIndex(1)
	cr := y.Stat(attributes.CR)
	s.skill()
	s.wait(950)
	s.near(y.Stat(attributes.CR)-cr, .12)
	s.skill()
	s.near(y.Stat(attributes.CR)-cr, .12)
	s.Events.Emit(event.OnCharacterSwap, 0, 1)
	s.check("paramita", false)
	s.near(y.Stat(attributes.CR)-cr, .12)
}

func TestHuTaoC6Cap(t *testing.T) {
	s := newTao(t, 6, 1, 1, 1, "")
	base := s.h.Stat(attributes.CD)
	s.h.SetHPByRatio(.7)
	s.skill()
	m := make([]float64, attributes.EndStatType)
	m[attributes.CR] = 1
	s.h.AddStatMod(character.StatMod{Base: modifier.NewBase("test-cr", 60), AffectedStat: attributes.CR, Amount: func() []float64 { return m }})
	s.near(s.h.Stat(attributes.CD)-base, 1.5)
	s.wait(65)
	s.near(s.h.Stat(attributes.CD)-base, .17*1.5)
}

func TestHuTaoMiss(t *testing.T) {
	s := newTao(t, 1, 1, 1, 1, "")
	s.Combat.Player().SetPos(info.Point{X: 40})
	s.skill()
	s.normal(0)
	s.check("c1-stacks", 1)
	if _, err := s.h.Burst(nil); err != nil {
		t.Fatal(err)
	}
	s.wait(80)
	if len(s.heals) != 0 {
		t.Fatal("missed burst triggered healing")
	}
}

func TestHuTaoN4CWalk(t *testing.T) {
	s := newTao(t, 1, 1, 1, 1, "hutao skill, walk, attack:4, charge, walk, attack;")
	if _, err := s.sim.Run(); err != nil {
		t.Fatal(err)
	}
	if len(s.hits["Normal 0"]) != 2 || len(s.hits["Charge Attack"]) != 1 {
		t.Fatal("N4C walk did not reset normals")
	}
	ca := s.hits["Charge Attack"][0]
	s.near(ca.Info.FlatDmg, 4*ca.Snapshot.Stats.TotalATK())
}

func TestHuTaoWalkCancel(t *testing.T) {
	for _, tc := range []struct {
		combo, walk string
		delay       int
	}{
		{"attack:2", "walk", 0},
		{"attack:2", "walk[f=5]", 5},
		{"attack:2, charge", "walk", 0},
		{"attack:2, charge", "walk[f=3]", 3},
		{"skill", "walk", 1},
	} {
		t.Run(tc.combo+"-"+tc.walk, func(t *testing.T) {
			prefix := "hutao skill, "
			if tc.combo == "skill" {
				prefix = "hutao "
			}
			s := newTao(t, 1, 1, 1, 1, prefix+tc.combo+", "+tc.walk+", attack:2, charge, dash; wait(60);")
			walk, next := -1, -1
			s.Events.Subscribe(event.OnActionExec, func(args ...any) {
				switch args[1].(action.Action) {
				case action.ActionWalk:
					walk = s.F
				case action.ActionAttack:
					if walk >= 0 && next < 0 {
						next = s.F
					}
				}
			}, "hutao-walk-test")
			if _, err := s.sim.Run(); err != nil {
				t.Fatal(err)
			}
			if walk < 0 || next-walk != tc.delay {
				t.Fatalf("walk at %d, next attack at %d, want delay %d", walk, next, tc.delay)
			}
			if tc.combo == "skill" {
				return
			}
			wantCA := 1
			if tc.combo == "attack:2, charge" {
				wantCA = 2
			}
			if len(s.hits["Normal 0"]) != 2 || len(s.hits["Normal 1"]) != 2 || len(s.hits["Charge Attack"]) != wantCA {
				t.Fatal("walk cancel did not preserve hits and reset the chain")
			}
			if tc.combo == "attack:2" {
				ca := s.hits["Charge Attack"][0]
				s.near(ca.Info.FlatDmg, 4*ca.Snapshot.Stats.TotalATK())
			}
		})
	}
}
