package hutao

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const burstHitmark = 66

func init() {
	burstFrames = frames.InitAbilSlice(98) // Q -> D/J
	burstFrames[action.ActionAttack] = 97  // Q -> N1
	burstFrames[action.ActionSkill] = 97   // Q -> E
	burstFrames[action.ActionSwap] = 95    // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	low := c.CurrentHPRatio() <= 0.5
	mult := burst[c.TalentLvlBurst()]
	regen := regen[c.TalentLvlBurst()]
	burstAbilName := "Spirit Soother"
	if low {
		burstAbilName = "Spirit Soother (Low HP)"
		mult = burstLow[c.TalentLvlBurst()]
		regen = regenLow[c.TalentLvlBurst()]
	}
	if c.Base.Cons >= 4 && c.Enlightened.IsSome() {
		mult += 4.5
	}
	heal := info.HealInfo{
		Caller:  c.Index(),
		Target:  c.Index(),
		Message: burstAbilName,
		Src:     c.MaxHP() * regen,
		Bonus:   c.Stat(attributes.Heal),
	}
	hits := 0
	healCB := func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		hits++
		if hits != 1 {
			return
		}
		c.Core.Tasks.Add(func() {
			if c.hasAccord && hits == 1 {
				heal.Src *= 2
			}
			for range min(hits, 5) {
				c.Core.Player.Heal(heal)
			}
		}, 0)
	}

	var bbcb info.AttackCBFunc

	if c.Base.Cons >= 2 {
		bbcb = c.applyBB
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       burstAbilName,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       mult,
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6),
		0,
		burstHitmark,
		bbcb,
		healCB,
	)

	c.ConsumeEnergy(68)
	c.SetCDWithDelay(action.ActionBurst, 900, 62)

	return c.withWalk(action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, "walk_q"), nil
}
