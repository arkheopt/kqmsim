package reactable

import (
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func TestEC(t *testing.T) {
	c, _ := testCoreWithTrgs(1)
	err := c.Init()
	if err != nil {
		t.Errorf("error initializing core: %v", err)
		t.FailNow()
	}

	count := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if ae, ok := args[1].(*info.AttackEvent); ok {
			if ae.Info.Abil == "electrocharged" {
				count++
			}
		}
	}, "ec-dmg")

	c.QueueAttackEvent(makeAOEAttack(attributes.Hydro, 25), 0)
	c.Tick()
	c.QueueAttackEvent(makeAOEAttack(attributes.Electro, 25), 0)
	// tick once every 60 frames. we should get 2 ticks total
	for range 121 {
		advanceCoreFrame(c)
	}
	if count != 2 {
		t.Errorf("expecting 2 ticks, got %v", count)
	}
}

func TestECEarlyTick(t *testing.T) {
	for _, tc := range []struct {
		name     string
		aura     info.ReactionModKey
		lifetime info.Durability
		atFrame  int
		change   string
		want     []int
	}{
		{"too short", info.ReactionModKeyHydro, 29, 0, "", []int{10}},
		{"exactly half a second", info.ReactionModKeyElectro, 30, 0, "", []int{10}},
		{"fractional expiry", info.ReactionModKeyElectro, 30.5, 0, "", []int{10, 40}},
		{"hydro expires", info.ReactionModKeyHydro, 45, 0, "", []int{10, 54}},
		{"electro expires", info.ReactionModKeyElectro, 45.5, 0, "", []int{10, 55}},
		{"exactly one second", info.ReactionModKeyHydro, 60, 0, "", []int{10, 69}},
		{"regular", info.ReactionModKeyHydro, 61, 0, "", []int{10, 70}},
		{"last frame refresh", info.ReactionModKeyHydro, 45, 54, "refresh", []int{10, 70}},
		{"other reaction", info.ReactionModKeyElectro, 90, 50, "reduce", []int{10, 50}},
		{"refresh before expiry", info.ReactionModKeyHydro, 45, 51, "refresh", []int{10, 70}},
		{"refresh after early tick", info.ReactionModKeyHydro, 45, 54, "after tick", []int{10, 54, 114}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, targets := testCoreWithTrgs(1)
			if err := c.Init(); err != nil {
				t.Fatal(err)
			}
			r := targets[0]
			var ticks []int
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				if args[1].(*info.AttackEvent).Info.Abil == "electrocharged" {
					ticks = append(ticks, c.F)
				}
			}, "ec-timing")
			c.QueueAttackEvent(makeAOEAttack(attributes.Hydro, 50), 0)
			c.Tick()
			c.QueueAttackEvent(makeAOEAttack(attributes.Electro, 50), 0)
			advanceCoreFrameMultiple(c, 16)
			// The first wane has resolved six frames after the initial hit.
			r.SetAuraDecayRate(tc.aura, 0.125)
			r.SetAuraDurability(tc.aura, (tc.lifetime-6)*0.125, 0)
			refresh := func() { c.QueueAttackEvent(makeAOEAttack(tc.aura.Element(), 50), 0) }
			switch tc.change {
			case "reduce":
				c.Tasks.Add(func() { r.reduceMod(tc.aura, r.GetAuraDurability(tc.aura)-0.0625) }, tc.atFrame-c.F)
			case "refresh":
				c.Tasks.Add(refresh, tc.atFrame-c.F)
			case "after tick":
				advanceCoreFrameMultiple(c, tc.atFrame-c.F)
				refresh()
			}
			advanceCoreFrameMultiple(c, 120-c.F)
			if !slices.Equal(ticks, tc.want) {
				t.Fatalf("ticks %v, want %v", ticks, tc.want)
			}
		})
	}
}
