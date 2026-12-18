package ganyu

import (
	"slices"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(28)
	skillFrames[action.ActionSwap] = 27
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.hasAccord {
		if !c.soloCryo {
			c.codexStacks = min(c.codexStacks+1, c.codexLimit)
		}
		if c.Base.Cons >= 2 {
			c.discernment()
		}
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Ice Lotus",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       lotus[c.TalentLvlSkill()],
	}

	snap := c.Snapshot(&ai)
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4)
	flower := &iceLotus{}
	c.Core.Tasks.Add(func() {
		c.lotuses = append(c.lotuses, flower)
		c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.makeParticleCB())
	}, 13)
	c.Core.Tasks.Add(func() {
		if flower.consumed {
			return
		}
		c.lotuses = slices.DeleteFunc(c.lotuses, func(l *iceLotus) bool { return l == flower })
		c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.makeParticleCB())
	}, 373)

	if c.Base.Cons == 6 {
		c.Core.Status.Add(c6Key, 1800)
	}

	c.SetCDWithDelay(action.ActionSkill, 600, 10)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) makeParticleCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if done {
			return
		}
		done = true
		c.Core.QueueParticle(c.Base.Key.String(), 2, attributes.Cryo, c.ParticleDelay)
	}
}

type iceLotus struct{ consumed bool }

func (c *char) consumeLotus() bool {
	if len(c.lotuses) == 0 {
		return false
	}
	c.lotuses[0].consumed = true
	c.lotuses = c.lotuses[1:]
	c.Core.QueueParticle(c.Base.Key.String(), 2, attributes.Cryo, c.ParticleDelay)
	return true
}
