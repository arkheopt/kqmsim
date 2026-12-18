package yelan

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var skillFrames []int

const (
	skillHitmark        = 35
	particleICDKey      = "yelan-particle-icd"
	skillTargetCountTag = "marked"
	skillHoldDuration   = "hold_length" // not yet implemented
)

func init() {
	skillFrames = frames.InitAbilSlice(42)
	skillFrames[action.ActionBurst] = 41
	skillFrames[action.ActionDash] = 41
	skillFrames[action.ActionJump] = 41
	skillFrames[action.ActionSwap] = 40
}

/*
*
Fires off a Lifeline that tractors her in rapidly, entangling and marking opponents along its path.
When her rapid movement ends, the Lifeline will explode, dealing Hydro DMG to the marked opponents based on Yelan's Max HP.
*
*/
func (c *char) Skill(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Lingering Lifeline",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       0,
		FlatDmg:    skill[c.TalentLvlSkill()] * c.MaxHP(),
	}

	marked, ok := p[skillTargetCountTag]
	if !ok {
		marked = 1
	}
	c.Core.Tasks.Add(func() {
		targets := c.Core.Combat.Enemies()
		n := min(marked, len(targets))
		if n <= 0 {
			return
		}
		c.applyC4(n)
		triggered := false
		cb := func(a info.AttackCB) {
			if triggered || a.Target.Type() != info.TargettableEnemy {
				return
			}
			triggered = true
			for range n {
				if c.Core.Rand.Float64() < .34 {
					c.addBreakthrough()
				}
			}
			if c.StatusIsActive(burstKey) {
				c.summonExquisiteThrow()
				c.Core.Log.NewEvent("yelan burst on skill", glog.LogCharacterEvent, c.Index())
			}
		}
		for _, e := range targets[:n] {
			c.Core.QueueAttack(ai, combat.NewSingleTargetHit(e.Key()), 1, 1, c.particleCB, cb, c.c1OnSkillHitCb)
		}
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, 600, skillHitmark-2)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 0.3*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 4, attributes.Hydro, c.ParticleDelay) // TODO: this used to be 82?
}

func (c *char) applyC4(n int) {
	if c.Base.Cons < 4 {
		return
	}
	if !c.StatusIsActive(c4Key) {
		c.c4count = 0
	}
	c.c4count = min(c.c4count+n, 4)
	bonus := .10
	if c.Enlightened.IsSome() {
		bonus = .15
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.HPP] = float64(c.c4count) * bonus
	for _, ch := range c.Core.Player.Chars() {
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c4Key, 25*60),
			AffectedStat: attributes.HPP,
			Amount:       func() []float64 { return m },
		})
	}
}
