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
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type zhongliSim struct {
	*core.Core
	t    *testing.T
	z    *character.CharWrapper
	hits map[string][]info.AttackEvent
}

func newZhongliSim(t *testing.T, cons, enabled int, ally string) *zhongliSim {
	t.Helper()
	raw := fmt.Sprintf(`zhongli char lvl=90/90 cons=%d talent=10,10,10 +params=[enlightened=%d];
zhongli add weapon="blacktassel" refine=1 lvl=1/20;
`, cons, enabled)
	if ally != "" {
		weapon := "huntersbow"
		if ally == "shenhe" {
			weapon = "blacktassel"
		}
		raw += fmt.Sprintf(`%s char lvl=90/90 cons=0 talent=10,10,10;
%s add weapon="%s" refine=1 lvl=1/20;
`, ally, ally, weapon)
	}
	raw += `active zhongli;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
zhongli skill[destroy_after=180];
`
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
	s := &zhongliSim{Core: c, t: t, z: c.Player.ByIndex(0), hits: map[string][]info.AttackEvent{}}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		s.hits[a.Info.Abil] = append(s.hits[a.Info.Abil], *a)
	}, "zhongli-test")
	return s
}
func (s *zhongliSim) wait(n int) { advance(s.t, s.Core, n) }
func (s *zhongliSim) check(key string, want any) {
	s.t.Helper()
	got, err := s.z.Condition([]string{key})
	if err != nil || got != want {
		s.t.Fatalf("frame %d: %s got %v, want %v (%v)", s.F, key, got, want, err)
	}
}
func (s *zhongliSim) near(got, want float64) {
	s.t.Helper()
	if math.Abs(got-want) > 1e-6 {
		s.t.Fatalf("frame %d: got %v, want %v", s.F, got, want)
	}
}
func (s *zhongliSim) count(name string, n int) {
	s.t.Helper()
	if got := len(s.hits[name]); got != n {
		s.t.Fatalf("frame %d: %s got %d hits, want %d", s.F, name, got, n)
	}
}
func (s *zhongliSim) skill(hold, destroy int) {
	if _, err := s.z.Skill(map[string]int{"hold": hold, "destroy_after": destroy}); err != nil {
		s.t.Fatal(err)
	}
}
func (s *zhongliSim) burst() {
	if _, err := s.z.Burst(nil); err != nil {
		s.t.Fatal(err)
	}
}
func (s *zhongliSim) hit(actor int) {
	ai := info.AttackInfo{ActorIndex: actor, Abil: "probe", AttackTag: attacks.AttackTagNormal, Element: attributes.Physical, Mult: 1, ICDTag: attacks.ICDTagNone}
	s.QueueAttack(ai, combat.NewSingleTargetHit(s.Combat.PrimaryTarget().Key()), 0, 1)
	s.wait(2)
}

func TestZhongliAccord(t *testing.T) {
	for _, ally := range []string{"", "yelan", "ganyu", "shenhe"} {
		s := newZhongliSim(t, 1, 1, ally)
		s.check("accord", ally != "")
		if s.z.Charges(action.ActionSkill) != 1 {
			t.Fatal("unexpected second charge")
		}
		s.skill(0, 0)
		s.wait(25)
		s.Events.Emit(event.OnSkill, 0)
		s.Events.Emit(event.OnBurst, 0)
		if s.Status.Duration(keys.GrandAccordKey) > 0 {
			t.Fatal("self-triggered Grand Accord")
		}
		if ally == "" {
			continue
		}
		hp := s.z.Stat(attributes.HPP)
		other := s.Player.ByIndex(1)
		otherHP := other.Stat(attributes.HPP)
		s.Player.SetActive(1)
		s.Events.Emit(event.OnSkill, 1)
		if s.Status.Duration(keys.GrandAccordKey) <= 0 {
			t.Fatal("missing Grand Accord", ally)
		}
		s.near(s.z.Stat(attributes.HPP), hp+.25)
		s.near(other.Stat(attributes.HPP), otherHP+.25)
		s.Combat.Player().SetPos(info.Point{X: 20})
		s.check("lithic-unity", false)
		s.near(other.Stat(attributes.HPP), otherHP+.25)
		s.near(s.Player.Shields.ShieldBonus(), 0)
	}
}

func TestZhongliOutcrop(t *testing.T) {
	s := newZhongliSim(t, 0, 1, "yelan")
	s.skill(0, 180)
	s.wait(145)
	s.count("Empyrean Resonance", 1)
	a := s.hits["Empyrean Resonance"][0]
	s.near(a.Info.FlatDmg, s.z.MaxHP()*.259)
	if a.Info.Durability != 0 || a.Info.AttackTag != attacks.AttackTagElementalArt {
		t.Fatal("unexpected resonance type")
	}
	s.wait(60)
	s.check("stele-count", 0)
	s.check("outcrop-count", 1)
	s.check("lithic-count", 1)
	if s.Constructs.Count() != 0 {
		t.Fatal("outcrop is a construct")
	}
	s.wait(60)
	s.count("Stone Stele (Initial)", 1)
	s.count("Stone Stele (Tick)", 2)
	s.count("Empyrean Resonance", 2)
	s.wait(1620)
	s.check("outcrop-count", 0)
	s.check("lithic-count", 0)
	s.count("Stone Stele (Tick)", 15)
}

func TestZhongliReplacement(t *testing.T) {
	s := newZhongliSim(t, 0, 1, "ganyu")
	s.skill(0, 400)
	s.wait(300)
	s.skill(0, 0)
	s.wait(150)
	s.check("stele-count", 1)
	s.check("outcrop-count", 0)
	s.wait(1800)
	s.check("stele-count", 0)
	s.check("outcrop-count", 0)
}

func TestZhongliPillarSnapshots(t *testing.T) {
	s := newZhongliSim(t, 4, 1, "yelan")
	base := s.z.MaxHP()
	s.skill(0, 0)
	s.wait(45)
	s.burst()
	buffed := s.z.MaxHP()
	if buffed <= base {
		t.Fatal("missing C4")
	}
	s.wait(290)
	s.check("lithic-count", 2)
	s.count("Stone Stele (Tick)", 3)
	s.count("Empyrean Resonance", 2)
	for i, hp := range []float64{base, buffed, buffed} {
		s.near(s.hits["Stone Stele (Tick)"][i].Info.FlatDmg, .019*hp)
	}
	s.near(s.hits["Empyrean Resonance"][0].Info.FlatDmg, .259*buffed)
	s.near(s.hits["Empyrean Resonance"][1].Info.FlatDmg, .259*1.39*buffed)
}

func TestZhongliShieldAndBurst(t *testing.T) {
	for _, enabled := range []int{0, 1} {
		s := newZhongliSim(t, 4, enabled, "yelan")
		s.check("accord", enabled == 1)
		if s.z.Charges(action.ActionSkill) != 1 {
			t.Fatal("wrong charges")
		}
		hp := s.z.Stat(attributes.HPP)
		s.burst()
		s.near(s.z.Stat(attributes.HPP), hp+.5*float64(enabled))
		s.wait(100)
		s.check("shielded", 0)
		s.wait(2)
		s.check("shielded", 1)
		s.count("Planet Befall", 1)
		q := s.hits["Planet Befall"][0]
		s.near(q.Info.FlatDmg, (.33+.49*float64(enabled))*s.z.MaxHP())
		s.check("stele-count", 2*enabled)
		s.near(q.Snapshot.Stats[attributes.DmgP], 2*float64(enabled))
		if q.Info.ICDTag != attacks.ICDTagElementalArt || q.Info.Durability != 100 {
			t.Fatal("wrong burst ICD or gauge")
		}
		s.hit(1)
		s.Player.SetActive(1)
		s.hit(1)
		s.near(s.hits["probe"][0].Snapshot.Stats[attributes.DmgP], 0)
		s.near(s.hits["probe"][1].Snapshot.Stats[attributes.DmgP], .5*float64(enabled))
		s.wait(800)
		s.check("c4-active", false)
		s.near(s.z.Stat(attributes.HPP), hp)
		s.wait(400)
		s.check("shielded", 0)
		s.Player.Shields.Add(&shield.Tmpl{Target: -1, ShieldType: shield.DionaSkill, HP: 500, Expires: s.F + 100})
		s.hit(1)
		s.near(s.hits["probe"][2].Snapshot.Stats[attributes.DmgP], .5*float64(enabled))
	}
}

func TestZhongliSpear(t *testing.T) {
	s := newZhongliSim(t, 6, 1, "ganyu")
	s.skill(0, 75)
	s.wait(45)
	s.Player.SetActive(1)
	s.wait(100)
	s.check("c6-ready", true)
	s.Player.SetActive(0)
	s.check("c6-ready", false)
	s.Player.SetActive(1)
	s.wait(155)
	s.hit(1)
	s.check("c6-ready", false)
	s.hit(1)
	s.wait(26)
	s.count("Splendorous Heavens", 0)
	s.wait(2)
	s.count("Splendorous Heavens", 1)
	a := s.hits["Splendorous Heavens"][0]
	if a.Info.Durability != 0 || a.Info.ActorIndex != 0 || a.Info.AttackTag != attacks.AttackTagNone {
		t.Fatal("spear type or owner")
	}
	s.near(a.Info.FlatDmg, .59*s.z.MaxHP())
	s.wait(53)
	s.check("c6-ready", true)
	s.hit(1)
	s.wait(31)
	s.count("Splendorous Heavens", 2)
}

func TestZhongliLithicUnity(t *testing.T) {
	s := newZhongliSim(t, 6, 1, "ganyu")
	s.skill(0, 0)
	s.wait(30)
	s.check("shielded", 0)
	s.Player.SetActive(1)
	for _, i := range []int{0, 1} {
		s.hit(i)
		snap := s.hits["probe"][i].Snapshot
		s.near(snap.Stats[attributes.DmgP], .5)
		s.near(snap.Stats[attributes.CD], s.Player.ByIndex(i).Stat(attributes.CD)+.8)
	}
	s.Combat.Player().SetPos(info.Point{X: 20})
	s.hit(1)
	s.near(s.hits["probe"][2].Snapshot.Stats[attributes.DmgP], 0)
	s.near(s.hits["probe"][2].Snapshot.Stats[attributes.CD], s.Player.ByIndex(1).Stat(attributes.CD))
}

func TestZhongliHealing(t *testing.T) {
	s := newZhongliSim(t, 6, 1, "ganyu")
	s.skill(1, 0)
	s.wait(60)
	s.Player.SetActive(1)
	ch := s.Player.ByIndex(1)
	ch.SetHPByRatio(.5)
	before := ch.CurrentHP()
	s.Player.Shields.OnDamage(1, 1, 5000, attributes.Physical)
	s.near(ch.CurrentHP()-before, .08*ch.MaxHP())
	s.near(s.Player.Shields.ShieldBonus(), .05)
	s.near(s.Player.Shields.ShieldBonus(), .05)
}

func TestZhongliResistance(t *testing.T) {
	for _, extra := range []float64{0, 40000} {
		s := newZhongliSim(t, 0, 1, "ganyu")
		m := make([]float64, attributes.EndStatType)
		m[attributes.HP] = extra
		s.z.AddStatMod(character.StatMod{Base: modifier.NewBase("hp", -1), AffectedStat: attributes.HP, Amount: func() []float64 { return m }})
		var dmg float64
		s.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			a := args[1].(*info.AttackEvent)
			if a.Info.Abil == "probe" {
				dmg = args[2].(float64)
				if args[3].(bool) {
					dmg /= 1 + a.Snapshot.Stats[attributes.CD]
				}
			}
		}, "resist-test")
		s.hit(1)
		base := dmg
		s.skill(1, 0)
		s.wait(70)
		s.hit(1)
		s.near(dmg/base, 1.05/.9)
		s.wait(100)
		s.hit(1)
		shred := min(.175, s.z.MaxHP()*.005/1000)
		s.near(dmg/base, (1.05+shred/2)/.9)
		s.Combat.Player().SetPos(info.Point{X: 20})
		s.wait(365)
		s.hit(1)
		s.near(dmg/base, 1)
	}
}

func TestZhongliDoubleStele(t *testing.T) {
	for _, delay := range []int{107, 108} {
		s := newZhongliSim(t, 1, 1, "shenhe")
		s.skill(0, 0)
		s.wait(delay)
		s.z.ResetActionCooldown(action.ActionSkill)
		s.skill(0, 0)
		s.wait(145)
		s.count("Stone Stele (Tick)", 2)
		s.count("Empyrean Resonance", 1+delay/108)
		s.wait(300)
		if s.z.Charges(action.ActionSkill) != 1 {
			t.Fatal("charges not restored")
		}
	}
}

func TestZhongliDestructionWithoutAccord(t *testing.T) {
	s := newZhongliSim(t, 1, 1, "")
	s.skill(0, 30)
	s.wait(150)
	s.check("stele-count", 0)
	s.check("outcrop-count", 0)
	s.count("Stone Stele (Tick)", 0)
	s.count("Empyrean Resonance", 0)
}

func TestZhongliSpearInterval(t *testing.T) {
	for _, delay := range []int{107, 108} {
		s := newZhongliSim(t, 6, 1, "yelan")
		s.skill(0, 0)
		s.wait(delay)
		s.z.ResetActionCooldown(action.ActionSkill)
		s.skill(0, 0)
		s.wait(135 - delay)
		s.Player.SetActive(1)
		s.wait(15)
		s.check("c6-ready", true)
		s.hit(1)
		s.wait(220)
		s.check("c6-ready", delay == 108)
	}
}

func TestZhongliParticleCooldown(t *testing.T) {
	s := newZhongliSim(t, 1, 1, "ganyu")
	s.skill(0, 60)
	s.wait(45)
	s.z.ResetActionCooldown(action.ActionSkill)
	s.skill(0, 0)
	s.wait(102)
	first := s.z.StatusExpiry("zhongli-particle-icd")
	if first <= s.F {
		t.Fatal("outcrop missed particle roll")
	}
	s.wait(45)
	if s.z.StatusExpiry("zhongli-particle-icd") != first {
		t.Fatal("second pillar bypassed particle cooldown")
	}
	s.wait(75)
	if s.z.StatusExpiry("zhongli-particle-icd") <= first {
		t.Fatal("particle roll did not recover")
	}
}

func TestZhongliOutcropLimit(t *testing.T) {
	s := newZhongliSim(t, 0, 1, "ganyu")
	s.skill(0, 30)
	s.wait(300)
	s.skill(1, 0)
	s.wait(60)
	s.check("outcrop-count", 1)
	s.check("stele-count", 0)
	s.wait(750)
	s.skill(0, 0)
	s.wait(30)
	s.check("stele-count", 1)
	s.check("outcrop-count", 0)
}
