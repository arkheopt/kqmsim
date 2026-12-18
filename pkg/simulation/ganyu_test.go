package simulation_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func ganyuTeam(t *testing.T, cons, enlightened int, multi bool) *core.Core {
	t.Helper()
	raw := fmt.Sprintf(`ganyu char lvl=90/90 cons=%d talent=10,10,10;
ganyu add weapon="huntersbow" refine=1 lvl=1/20;

`, cons)

	raw += `yelan char lvl=90/90 cons=0 talent=10,10,10;
yelan add weapon="huntersbow" refine=1 lvl=1/20;
`
	if multi {
		raw += `diona char lvl=90/90 cons=0 talent=10,10,10;
diona add weapon="huntersbow" refine=1 lvl=1/20;
`
	}
	raw += `active ganyu;
target lvl=100 resist=0.1 radius=15 pos=0,2.4 hp=999999999;
ganyu attack;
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

func ganyuHits(c *core.Core) map[string][]info.AttackEvent {
	hits := map[string][]info.AttackEvent{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		hits[a.Info.Abil] = append(hits[a.Info.Abil], *a)
	}, "ganyu-hits")
	return hits
}

func ganyuNear(t *testing.T, x, want float64) {
	t.Helper()
	if math.Abs(x-want) > 1e-6 {
		t.Fatalf("got %v want %v", x, want)
	}
}

func TestGanyuLotus(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		enabled               int
		multi                 bool
		charges, lotus, codex int
		scale, cd             float64
	}{
		{"solo", 1, false, 3, 0, 0, 3, .6}, {"multi", 1, true, 3, 3, 2, 1, .6}, {"legacy", 0, false, 2, 1, 0, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ganyuTeam(t, 6, tc.enabled, tc.multi)
			g := c.Player.ByIndex(0)
			hits := ganyuHits(c)
			particles := 0.
			c.Events.Subscribe(event.OnParticleReceived, func(args ...any) { particles += args[0].(character.Particle).Num }, "lotus")
			if g.Charges(action.ActionSkill) != tc.charges {
				t.Fatal("charges", g.Charges(action.ActionSkill))
			}
			cd, atk := g.Stat(attributes.CD), g.Stat(attributes.ATKP)
			uses := 1
			if tc.multi {
				uses = 3
			}
			for range uses {
				if _, err := g.Skill(nil); err != nil {
					t.Fatal(err)
				}
				advance(t, c, 30)
			}
			ganyuNear(t, g.Stat(attributes.ATKP)-atk, .5*float64(tc.enabled))
			if _, err := g.Aimed(nil); err != nil {
				t.Fatal(err)
			}
			advance(t, c, 140)
			for key, want := range map[string]int{"lotus-count": tc.lotus, "codex-stacks": tc.codex} {
				if got, err := g.Condition([]string{key}); err != nil || got != want {
					t.Fatalf("%s got %v want %v", key, got, want)
				}
			}
			blooms := hits["Frostflake Arrow Bloom"]
			if len(blooms) != 1 {
				t.Fatal("blooms", len(blooms))
			}
			ganyuNear(t, blooms[0].Info.Mult, 3.9168*tc.scale)
			ganyuNear(t, blooms[0].Snapshot.Stats[attributes.CD]-cd, tc.cd)
			extra := hits["Frostflake Arrow Bloom (Sagefrost Codex)"]
			if tc.multi {
				if len(extra) != 1 {
					t.Fatal("extra", len(extra))
				}
				ganyuNear(t, extra[0].Info.Mult, 2*3.9168)
				ganyuNear(t, extra[0].Snapshot.Stats[attributes.CD]-cd, .6)
			} else if len(extra) > 0 {
				t.Fatal("unexpected Codex")
			}
			ganyuNear(t, particles, float64(4*uses-2*tc.lotus))
			advance(t, c, 600)
			if len(hits["Ice Lotus"]) != uses+tc.lotus {
				t.Fatal("lotus hits", len(hits["Ice Lotus"]))
			}
			ganyuNear(t, particles, float64(4*uses))
			ganyuNear(t, g.Stat(attributes.ATKP), atk)
		})
	}
}

func TestGanyuShower(t *testing.T) {
	for _, multi := range []bool{false, true} {
		c := ganyuTeam(t, 0, 1, multi)
		hits := ganyuHits(c)
		g, y := c.Player.ByIndex(0), c.Player.ByIndex(1)
		if g.Charges(action.ActionSkill) != 2 {
			t.Fatal("missing Accord charge")
		}
		cd := g.Stat(attributes.CD)
		c.Status.Add(keys.GrandAccordKey, 60)
		ganyuNear(t, g.Stat(attributes.CD)-cd, .4)
		cryo, hydro := g.Stat(attributes.CryoP), y.Stat(attributes.HydroP)
		var base float64
		if multi {
			base = c.Player.ByIndex(2).Stat(attributes.CryoP)
		}
		if _, err := g.Burst(nil); err != nil {
			t.Fatal(err)
		}
		advance(t, c, 120)
		ganyuNear(t, g.Stat(attributes.CryoP), cryo)
		advance(t, c, 15)
		ganyuNear(t, g.Stat(attributes.CryoP)-cryo, .4)
		ganyuNear(t, y.Stat(attributes.HydroP)-hydro, .2)
		if multi {
			d := c.Player.ByIndex(2)
			ganyuNear(t, d.Stat(attributes.CryoP)-base, .2)
			ganyuNear(t, d.Stat(attributes.HydroP), 0)
		}
		advance(t, c, 900)
		ganyuNear(t, g.Stat(attributes.CryoP), cryo)
		ganyuNear(t, y.Stat(attributes.HydroP), hydro)
		if multi {
			h := hits["Celestial Shower"]
			if len(h) != 50 {
				t.Fatal("shards", len(h))
			}
			for i, a := range h {
				ganyuNear(t, a.Info.Mult, 1.2649*(1+float64(i/10)*.1))
			}
		} else {
			h := hits["Celestial Shower (Giant Ice Shard)"]
			if len(h) != 10 {
				t.Fatal("giants", len(h))
			}
			ganyuNear(t, h[0].Info.Mult, 7.5888)
		}
	}
}

func TestGanyuFieldBonuses(t *testing.T) {
	c := ganyuTeam(t, 6, 1, true)
	g := c.Player.ByIndex(0)
	hits := ganyuHits(c)
	if _, err := g.Burst(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 130)
	if _, err := g.Skill(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 30)
	if _, err := g.Aimed(nil); err != nil {
		t.Fatal(err)
	}
	advance(t, c, 530)
	for _, name := range []string{"Frostflake Arrow", "Frostflake Arrow Bloom", "Frostflake Arrow Bloom (Sagefrost Codex)"} {
		if len(hits[name]) != 1 {
			t.Fatal(name, len(hits[name]))
		}
		want := .65
		if name == "Frostflake Arrow" {
			want = .05
		}
		ganyuNear(t, hits[name][0].Snapshot.Stats[attributes.DmgP], want)
	}
	h := hits["Celestial Shower"]
	for i, want := range []float64{.05, .2, .35, .5} {
		ganyuNear(t, h[i*10].Snapshot.Stats[attributes.DmgP], want)
	}
}
