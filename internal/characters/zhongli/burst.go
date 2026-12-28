package zhongli

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var burstFrames []int

const burstHitmark = 101

func init() {
	burstFrames = frames.InitAbilSlice(139) // Q -> N1/E
	burstFrames[action.ActionDash] = 123    // Q -> D
	burstFrames[action.ActionJump] = 123    // Q -> J
	burstFrames[action.ActionSwap] = 138    // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	enhanced := c.Enlightened.IsSome() && c.Base.Cons >= 4
	if enhanced {
		m := make([]float64, attributes.EndStatType)
		m[attributes.HPP] = .5
		c.AddStatMod(character.StatMod{Base: modifier.NewBase(c4Key, 900), AffectedStat: attributes.HPP, Amount: func() []float64 { return m }})
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Planet Befall",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   500,
		Element:    attributes.Geo,
		Durability: 100,
		Mult:       burst[c.TalentLvlBurst()],
	}
	r := 7.5
	if c.Base.Cons >= 4 {
		r = 9
	}
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 5}, r)
	c.Core.Tasks.Add(func() {
		ai.FlatDmg = c.a4Burst()
		if c.hasAccord {
			allies := 0
			for _, ch := range c.Core.Player.Chars() {
				if ch.Index() != c.Index() && ch.CharZone == info.ZoneLiyue {
					allies++
				}
			}
			ai.FlatDmg += [...]float64{0, .49, .59, .69}[allies] * c.MaxHP()
		}
		snap := c.Snapshot(&ai)
		if enhanced {
			snap.Stats[attributes.DmgP] += 2
		}
		c.Core.QueueAttackWithSnap(ai, snap, area, 0)
		if c.hasAccord {
			c.newSteleAt(area.Shape.Pos(), 1860, 0)
			if c.Base.Cons >= 2 {
				c.newSteleAt(area.Shape.Pos(), 1860, 0)
			}
		}
		if c.Base.Cons >= 2 {
			c.addJadeShield()
		}
	}, burstHitmark)

	c.SetCD(action.ActionBurst, 720)
	c.ConsumeEnergy(7)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionDash], // earliest cancel
		State:           action.BurstState,
	}, nil
}
