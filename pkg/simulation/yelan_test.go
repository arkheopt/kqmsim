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
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type yelanSim struct {
	*core.Core
	t    *testing.T
	y    *character.CharWrapper
	hits map[string][]info.AttackEvent
}

func newYelanSim(t *testing.T, cons, enabled, yang, ready, n int) *yelanSim {
	t.Helper()
	var targets strings.Builder
	for i := range n {
		fmt.Fprintf(&targets, "target lvl=100 resist=0.1 radius=0.9 pos=%d,2.4 hp=999999999;\n", i*2)
	}
	raw := fmt.Sprintf(`yelan char lvl=90/90 cons=%d talent=10,10,10 +params=[enlightened=%d,breakthrough=%d];
yelan add weapon="huntersbow" refine=1 lvl=1/20;
ganyu char lvl=90/90 cons=0 talent=10,10,10 +params=[enlightened=%d];
ganyu add weapon="huntersbow" refine=1 lvl=1/20;
shenhe char lvl=90/90 cons=6 talent=10,10,10;
shenhe add weapon="blacktassel" refine=1 lvl=1/20;
active yelan;
%s
yelan attack;`, cons, enabled, ready, yang, targets.String())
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
	s := &yelanSim{Core: c, t: t, y: c.Player.ByIndex(0), hits: map[string][]info.AttackEvent{}}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		if a.Info.ActorIndex == 0 {
			s.hits[a.Info.Abil] = append(s.hits[a.Info.Abil], *a)
		}
	}, "yelan-test")
	return s
}

func (s *yelanSim) wait(n int) { advance(s.t, s.Core, n) }
func (s *yelanSim) check(key string, want any) {
	s.t.Helper()
	got, err := s.y.Condition([]string{key})
	if err != nil || got != want {
		s.t.Fatalf("frame %d: %s got %v, want %v (%v)", s.F, key, got, want, err)
	}
}
func (s *yelanSim) near(got, want float64) {
	s.t.Helper()
	if math.Abs(got-want) > 1e-6 {
		s.t.Fatalf("frame %d: got %v, want %v", s.F, got, want)
	}
}
func (s *yelanSim) count(name string, n int) {
	s.t.Helper()
	if got := len(s.hits[name]); got != n {
		s.t.Fatalf("frame %d: %s got %d hits, want %d", s.F, name, got, n)
	}
}
func (s *yelanSim) burst() {
	if _, err := s.y.Burst(nil); err != nil {
		s.t.Fatal(err)
	}
	s.wait(90)
}
func (s *yelanSim) wave() { s.Events.Emit(event.OnStateChange, action.Idle, action.NormalAttackState) }
func (s *yelanSim) skill(n int) {
	if _, err := s.y.Skill(map[string]int{"marked": n}); err != nil {
		s.t.Fatal(err)
	}
	s.wait(40)
}

func TestYelanBreakthrough(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		s := newYelanSim(t, 0, enabled, 0, 0, 1)
		s.check("accord", false)
		s.wait(239)
		s.check("breakthrough", false)
		s.wait(1)
		s.check("breakthrough", enabled == 1)
		s = newYelanSim(t, 0, enabled, 1, 1, 1)
		if _, err := s.y.Aimed(nil); err != nil {
			t.Fatal(err)
		}
		s.check("breakthrough", false)
		s.wait(239)
		s.check("breakthrough", false)
		s.wait(1)
		s.check("breakthrough", enabled == 1)
		s.check("c2-stacks", 0)
	}
}

func TestYelanCoordinatedArrows(t *testing.T) {
	s := newYelanSim(t, 6, 1, 1, 1, 1)
	s.check("accord", true)
	s.burst()
	s.check("breakthrough", true)
	s.Status.Add(keys.GrandAccordKey, 600)
	s.wave()
	s.wait(40)
	s.check("breakthrough", false)
	s.count("Exquisite Throw", 3)
	s.check("c2-stacks", 2)
	cd := s.y.Stat(attributes.CD)
	for name, mult := range map[string]float64{"Exquisite Breakthrough Barb": .08, "Exquisite Breakthrough Barb (C2 Accord)": .14} {
		s.count(name, 1)
		a := s.hits[name][0]
		if a.Info.AttackTag != attacks.AttackTagElementalBurst || a.Info.Durability != 25 || a.Info.ICDTag != attacks.ICDTagNone {
			t.Fatal("wrong classification", name)
		}
		s.near(a.Info.FlatDmg, mult*s.y.MaxHP())
		s.near(a.Snapshot.Stats[attributes.CD], cd+1)
	}
	s.near(s.hits["Exquisite Breakthrough Barb (C2 Accord)"][0].Snapshot.Stats[attributes.DmgP], .61)
	s.near(s.hits["Exquisite Throw"][0].Snapshot.Stats[attributes.CD], cd)
	s.wait(22)
	s.wave()
	s.wait(48)
	s.count("Exquisite Throw", 6)
	s.count("Exquisite Breakthrough Barb (C2 Accord)", 1)
	s.wait(14)
	s.wave()
	s.wait(40)
	s.count("Exquisite Breakthrough Barb (C2 Accord)", 2)
	s.count("Exquisite Breakthrough Barb", 1)
}

func TestYelanSkill(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		s := newYelanSim(t, 4, enabled, 1, 1, 3)
		ally := s.Player.ByIndex(1)
		em, hp := ally.Stat(attributes.EM), ally.Stat(attributes.HPP)
		bonus := .1 + .05*float64(enabled)
		s.burst()
		s.skill(3)
		s.wait(38)
		s.count("Lingering Lifeline", 3)
		s.count("Exquisite Throw", 3)
		s.count("Exquisite Breakthrough Barb", 3*enabled)
		s.check("c2-stacks", 4*enabled)
		s.check("c4-stacks", 3)
		s.near(ally.Stat(attributes.EM)-em, 80*float64(enabled))
		s.near(ally.Stat(attributes.HPP)-hp, 3*bonus)
		s.skill(3)
		s.check("c4-stacks", 4)
		s.near(ally.Stat(attributes.HPP)-hp, 4*bonus)
		s.near(ally.Stat(attributes.EM)-em, 80*float64(enabled))
		s.wait(901)
		s.near(ally.Stat(attributes.EM), em)
		s.wait(600)
		s.check("c4-stacks", 0)
		s.near(ally.Stat(attributes.HPP), hp)
	}
}

func (s *yelanSim) probe() float64 {
	ai := info.AttackInfo{ActorIndex: 0, Abil: "probe", AttackTag: attacks.AttackTagNormal, Element: attributes.Physical, Mult: 1, ICDTag: attacks.ICDTagNone}
	s.QueueAttack(ai, combat.NewSingleTargetHit(s.Combat.PrimaryTarget().Key()), 0, 1)
	s.wait(2)
	hits := s.hits["probe"]
	return hits[len(hits)-1].Snapshot.Stats[attributes.DmgP]
}

func TestYelanA4(t *testing.T) {
	for _, yang := range []int{0, 1} {
		s := newYelanSim(t, 6, 1, yang, 1, 3)
		s.burst()
		s.near(s.probe(), .01)
		s.Player.SetActive(1)
		s.near(s.probe(), .006*float64(yang))
		s.Player.SetActive(0)
		for i := range 4 {
			if _, err := s.y.Attack(nil); err != nil {
				t.Fatal(err)
			}
			s.wait(50)
			s.check("c2-stacks", min(10, (i+1)*3)*yang)
		}
		s.check("breakthrough", true)
		s.wait(630)
		s.near(s.probe(), .50+.4*float64(yang))
		s.Player.SetActive(1)
		s.near(s.probe(), .54*float64(yang))
		s.wait(70)
		s.check("c2-stacks", 0)
		s.near(s.probe(), 0)
	}
}

func TestYelanC2Interval(t *testing.T) {
	for _, frames := range []int{107, 108} {
		s := newYelanSim(t, 2, 1, 1, 1, 1)
		s.burst()
		s.skill(1)
		s.wait(frames - 40)
		s.skill(1)
		s.wait(40)
		s.count("Exquisite Throw", 6)
		s.count("Exquisite Breakthrough Barb (C2 Accord)", 1+frames/108)
	}
}

func TestYelanC6Limit(t *testing.T) {
	s := newYelanSim(t, 6, 1, 1, 1, 1)
	s.burst()
	s.check("c6-remaining", 5)
	for _, index := range []int{0, 0, 1, 2, 3} {
		s.y.NormalCounter = index
		if _, err := s.y.Attack(nil); err != nil {
			t.Fatal(err)
		}
		s.wait(50)
	}
	s.count("Breakthrough Barb", 5)
	s.count("Normal 3", 1)
	s.check("c6-remaining", 0)
	s.check("breakthrough", true)
}

func TestYelanShenhe(t *testing.T) {
	s := newYelanSim(t, 6, 1, 1, 1, 1)
	sh := s.Player.ByIndex(2)
	if _, err := sh.Skill(nil); err != nil {
		t.Fatal(err)
	}
	s.wait(45)
	s.burst()
	before := s.y.Tags["shenhe-quill"]
	s.wave()
	s.wait(40)
	if s.y.Tags["shenhe-quill"] != before-5 {
		t.Fatal("expected five quills consumed")
	}
	cd := s.y.Stat(attributes.CD)
	s.near(s.hits["Exquisite Breakthrough Barb"][0].Snapshot.Stats[attributes.CD], cd+1.7)
	s.near(s.hits["Exquisite Throw"][0].Snapshot.Stats[attributes.CD], cd+.7)
	if _, err := s.y.Attack(nil); err != nil {
		t.Fatal(err)
	}
	s.wait(45)
	s.near(s.hits["Breakthrough Barb"][0].Snapshot.Stats[attributes.CD], cd+1.7)
	if s.y.Tags["shenhe-quill"] != before-5 {
		t.Fatal("charged attack spent a quill")
	}
}

func TestYelanRecoveryReset(t *testing.T) {
	s := newYelanSim(t, 1, 1, 1, 0, 8)
	s.wait(50)
	s.skill(8)
	s.check("breakthrough", true)
	if _, err := s.y.Aimed(nil); err != nil {
		t.Fatal(err)
	}
	s.wait(239)
	s.check("breakthrough", false)
	s.wait(1)
	s.check("breakthrough", true)
}

func TestYelanC4Expiry(t *testing.T) {
	s := newYelanSim(t, 4, 1, 0, 1, 1)
	s.skill(1)
	s.wait(1480)
	s.check("c4-stacks", 1)
	s.skill(1)
	s.check("c4-stacks", 1)
}

func TestYelanLegacyC2(t *testing.T) {
	s := newYelanSim(t, 6, 0, 1, 1, 1)
	s.burst()
	s.wave()
	s.wait(45)
	s.count("Exquisite Throw (C2)", 1)
	s.count("Exquisite Breakthrough Barb", 0)
	s.check("breakthrough", true)
	s.check("c2-stacks", 0)
	s.near(s.hits["Exquisite Throw (C2)"][0].Info.FlatDmg, .14*s.y.MaxHP())
	if _, err := s.y.Attack(nil); err != nil {
		t.Fatal(err)
	}
	s.wait(40)
	s.near(s.hits["Breakthrough Barb"][0].Snapshot.Stats[attributes.CD], s.y.Stat(attributes.CD))
}

func TestYelanManualBarb(t *testing.T) {
	s := newYelanSim(t, 6, 1, 1, 1, 1)
	fire := func() {
		if _, err := s.y.Aimed(nil); err != nil {
			t.Fatal(err)
		}
		s.wait(45)
	}
	fire()
	s.check("c2-stacks", 0)
	s.wait(200)
	s.burst()
	s.check("c2-stacks", 0)
	s.Status.Add(keys.GrandAccordKey, 600)
	fire()
	s.check("c2-stacks", 1)
	s.count("Breakthrough Barb", 2)
	a := s.hits["Breakthrough Barb"][1]
	s.near(a.Snapshot.Stats[attributes.CD], s.y.Stat(attributes.CD)+1)
	s.near(a.Snapshot.Stats[attributes.DmgP], .61)
	s.wait(960)
	s.burst()
	s.check("c2-stacks", 0)
}
