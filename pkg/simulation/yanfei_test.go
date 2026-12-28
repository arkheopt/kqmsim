package simulation_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func yanfeiTeam(t *testing.T, cons, enlightened int, yin bool) *core.Core {
	t.Helper()
	raw := fmt.Sprintf(`yanfei char lvl=90/90 cons=%d talent=10,10,10;
yanfei add weapon="apprenticesnotes" refine=1 lvl=1/20;
yanfei add stats cr=0.75;
`, cons)
	if yin {
		raw += `yelan char lvl=90/90 cons=0 talent=10,10,10;
yelan add weapon="huntersbow" refine=1 lvl=1/20;
`
	}
	raw += `active yanfei;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
yanfei attack;
`
	cfg, _, err := simulator.Parse(ast.NewFile(), raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Characters[0].Params = map[string]int{"enlightened": enlightened}
	cfg.Settings.CollectStats = []string{""}
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = simulation.New(cfg, nil, c); err != nil {
		t.Fatal(err)
	}
	return c
}

func advance(t *testing.T, c *core.Core, frames int) {
	t.Helper()
	for range frames {
		c.F++
		if err := c.Tick(); err != nil {
			t.Fatal(err)
		}
	}
}

func checkSeals(t *testing.T, c *core.Core, want int) {
	t.Helper()
	got, err := c.Player.ByIndex(0).Condition([]string{"seal-count"})
	if err != nil || got != want {
		t.Fatalf("frame %d: seals %v, want %d (%v)", c.F, got, want, err)
	}
}

func TestYanfeiSealGeneration(t *testing.T) {
	for _, tc := range []struct {
		cons, enlightened int
		yin               bool
		want              int
	}{
		{0, 1, true, 1}, {6, 0, true, 1}, {6, 1, false, 2}, {6, 1, true, 2},
	} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			c := yanfeiTeam(t, tc.cons, tc.enlightened, tc.yin)
			y := c.Player.ByIndex(0)
			for _, n := range []int{tc.want, tc.want + 1} {
				if _, err := y.Attack(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 32)
				checkSeals(t, c, n)
			}
			advance(t, c, 601)
			checkSeals(t, c, 0)
			if _, err := y.Attack(nil); err != nil {
				t.Fatal(err)
			}
			advance(t, c, 52)
			checkSeals(t, c, tc.want)
		})
	}
}

func TestYanfeiChargeBonuses(t *testing.T) {
	for _, tc := range []struct {
		cons, enlightened int
		yin               bool
		seals             int
		pyro, crit, scale float64
	}{
		{0, 1, true, 3, .15, .8, 2.4},
		{6, 0, true, 4, .2, .8, 1},
		{6, 1, false, 4, .2, 1, 1},
		{6, 1, true, 4, .2, 1, 2.4},
	} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			c := yanfeiTeam(t, tc.cons, tc.enlightened, tc.yin)
			y := c.Player.ByIndex(0)
			base := y.Stat(attributes.PyroP)
			var hits []info.AttackEvent
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				a := args[1].(*info.AttackEvent)
				if a.Info.Abil == "Charge Attack" || a.Info.Abil == "Blazing Eye (A4)" {
					hits = append(hits, *a)
				}
			}, "test-charges")
			if _, err := y.Burst(nil); err != nil {
				t.Fatal(err)
			}
			advance(t, c, 55)
			checkSeals(t, c, tc.seals)
			if _, err := y.ChargeAttack(nil); err != nil {
				t.Fatal(err)
			}
			checkSeals(t, c, 0)
			advance(t, c, 78)
			if len(hits) == 0 || (tc.crit == 1 && len(hits) != 2) {
				t.Fatalf("expected charge and A4 on guaranteed crit, got %d", len(hits))
			}
			for i, h := range hits {
				mult := .8
				if i == 0 {
					mult = map[int]float64{3: 2.446912, 4: 2.729248}[tc.seals]
				}
				checkBonus(t, h, base+tc.pyro, tc.crit, mult*tc.scale)
			}
			if tc.cons == 6 && tc.enlightened == 1 {
				checkSeals(t, c, 3)
				hits = nil
				if _, err := y.ChargeAttack(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 78)
				if len(hits) == 0 {
					t.Fatal("missing second charge")
				}
				checkBonus(t, hits[0], base+.15, .95, 2.446912*tc.scale)
			}
		})
	}
}

func checkBonus(t *testing.T, h info.AttackEvent, pyro, crit, mult float64) {
	t.Helper()
	s := h.Snapshot.Stats
	if math.Abs(s[attributes.PyroP]-pyro) > 1e-6 || math.Abs(s[attributes.CR]-crit) > 1e-6 || math.Abs(h.Info.Mult-mult) > 1e-5 {
		t.Errorf("%s: pyro/cr/mult = %g/%g/%g, want %g/%g/%g", h.Info.Abil, s[attributes.PyroP], s[attributes.CR], h.Info.Mult, pyro, crit, mult)
	}
}

func TestGrandAccord(t *testing.T) {
	c := yanfeiTeam(t, 6, 1, true)
	y := c.Player.ByIndex(0)
	base := y.Stat(attributes.PyroP)
	check := func(want int) {
		t.Helper()
		pyro := base
		if want > 0 {
			pyro += .3
		}
		if got := c.Status.Duration(keys.GrandAccordKey); got != want || math.Abs(y.Stat(attributes.PyroP)-pyro) > 1e-6 {
			t.Fatalf("frame %d: duration %d, Pyro %g, want %d, %g", c.F, got, y.Stat(attributes.PyroP), want, pyro)
		}
	}
	c.Events.Emit(event.OnSkill)
	check(0)
	advance(t, c, 481)
	c.Player.SetActive(1)
	c.Events.Emit(event.OnBurst)
	check(0)
	advance(t, c, 479)
	c.Player.SetActive(0)
	c.Events.Emit(event.OnSkill)
	check(1800)
	advance(t, c, 1079)
	c.Player.SetActive(1)
	c.Events.Emit(event.OnSkill)
	check(721)
	advance(t, c, 1)
	c.Player.SetActive(0)
	c.Events.Emit(event.OnBurst)
	check(1800)
	advance(t, c, 1800)
	check(0)
}

func TestYanfeiSealedVerdict(t *testing.T) {
	for _, scenario := range []string{"expiry", "swap"} {
		t.Run(scenario, func(t *testing.T) {
			c := yanfeiTeam(t, 6, 1, true)
			y := c.Player.ByIndex(0)
			base := y.Stat(attributes.PyroP)
			if scenario == "expiry" {
				if _, err := y.Skill(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 40)
				checkSeals(t, c, 4)
				advance(t, c, 601)
			} else {
				if _, err := y.Burst(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 40)
				checkSeals(t, c, 4)
				c.Player.SetActive(1)
				c.Events.Emit(event.OnCharacterSwap, 0, 1)
				advance(t, c, 90)
				c.Player.SetActive(0)
				c.Events.Emit(event.OnCharacterSwap, 1, 0)
				advance(t, c, 70)
			}
			checkSeals(t, c, 0)
			var charges []info.AttackEvent
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				a := args[1].(*info.AttackEvent)
				if a.Info.Abil == "Charge Attack" {
					charges = append(charges, *a)
				}
			}, "test-verdict")
			for i, bonus := range []float64{.2, 0} {
				if _, err := y.ChargeAttack(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 85)
				if len(charges) != i+1 {
					t.Fatal("missing charge")
				}
				checkBonus(t, charges[i], base, .8, 1.5999*2.4)
				if got := charges[i].Snapshot.Stats[attributes.DmgP]; math.Abs(got-bonus) > 1e-6 {
					t.Fatalf("Sealed Verdict bonus: got %v, want %v", got, bonus)
				}
			}
		})
	}
}
