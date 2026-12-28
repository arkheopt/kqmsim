package xiao

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1Key              = "xiao-a1"
	a1HitIcdKey        = "xiao-a1-icd"
	featheredFightKey  = "xiao-feathered-fight"
	xiaoGrandAccordKey = "xiao-grand-accord"
)

func (c *char) a1() {
	if c.Base.Ascension < 1 {
		return
	}
	c.a1HitStacks = 0
	m := make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(a1Key, 900+burstStart),
		AffectedStat: attributes.DmgP,
		Amount: func() []float64 {
			stacks := min(1+(c.Core.F-c.qStarted)/180+c.a1HitStacks, 5)
			m[attributes.DmgP] = float64(stacks) * 0.05
			return m
		},
	})
}

func (c *char) makeA1Cb() func(atk info.AttackCB) {
	if c.Base.Ascension < 1 {
		return nil
	}
	if c.Enlightened.IsNone() {
		return nil
	}

	return func(atk info.AttackCB) {
		if c.StatusIsActive(a1HitIcdKey) {
			return
		}
		_, ok := atk.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		if !c.StatusIsActive(a1Key) {
			return
		}

		c.AddStatus(a1HitIcdKey, 0.1*60, true)
		c.a1HitStacks++
	}
}

// Using Lemniscatic Wind Cycling increases the DMG of subsequent uses of Lemniscatic Wind Cycling by 15%.
// This effect lasts for 7s, and has a maximum of 3 stacks. Gaining a new stack refreshes the effect's duration.
//
// - checks for ascension level in skill.go to avoid queuing this up only to fail the ascension level check
func (c *char) a4() {
	// reset stacks if buff expired
	if !c.StatModIsActive(a4BuffKey) {
		c.a4stacks = 0
	}
	// Text is not explicit, but assume that gaining a stack while at max still refreshes duration
	c.a4stacks++
	if c.a4stacks > 3 {
		c.a4stacks = 3
	}
	c.a4buff[attributes.DmgP] = float64(c.a4stacks) * 0.15
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag(a4BuffKey, 420),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.AttackTag == attacks.AttackTagElementalArt {
				return c.a4buff
			}
			return nil
		},
	})
}

func (c *char) enlightenedInit() {
	if c.Enlightened.IsNone() {
		return
	}
	if c.Base.Ascension >= 4 {
		c.a4SkillMult = .8
	}
	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}
	c.accordPlungeMult = .2
	inCombat := func() bool {
		for _, e := range c.Core.Combat.Enemies() {
			if e.IsAlive() {
				return true
			}
		}
		return false
	}
	c.Core.Events.Subscribe(event.OnGrandAccord, func(...any) {
		if !c.triggeredGrandAccord && inCombat() {
			c.triggeredGrandAccord = true
			c.AddEnergy(xiaoGrandAccordKey, 50)
		}
	}, xiaoGrandAccordKey)
	c.Core.Events.Subscribe(event.OnTargetDied, func(...any) {
		if c.triggeredGrandAccord && !inCombat() {
			c.Core.Tasks.Add(func() {
				if !inCombat() {
					c.triggeredGrandAccord = false
				}
			}, 5*60)
		}
	}, xiaoGrandAccordKey)
}

func (c *char) addFeatheredFightStack() {
	if !c.hasAccord {
		return
	}
	if !c.StatusIsActive(featheredFightKey) {
		c.featheredFightStacks = 0
	}
	c.AddStatus(featheredFightKey, 12*60, true)
	if c.featheredFightStacks >= 3 {
		return
	}
	c.featheredFightStacks++
	if c.Base.Cons >= 1 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = .5
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("xiao-c1-atk", 10*60),
			AffectedStat: attributes.ATKP,
			Amount:       func() []float64 { return m },
		})
	}
}

func (c *char) makeFeatheredFightCb() info.AttackCBFunc {
	if !c.hasAccord {
		return nil
	}
	used := false
	return func(atk info.AttackCB) {
		if used || atk.Target.Type() != info.TargettableEnemy || atk.AttackEvent.Info.Element != attributes.Anemo {
			return
		}
		if !c.StatusIsActive(featheredFightKey) || c.featheredFightStacks == 0 {
			return
		}
		used = true
		count := 1
		if c.Base.Cons >= 6 {
			count = c.featheredFightStacks
			if c.StatusIsActive(burstBuffKey) {
				c.triggerC6()
			}
		}
		c.featheredFightStacks -= count
		c.c1OnFeatherConsume()
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Feathered Fight",
			AttackTag:  attacks.AttackTagPlunge,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			PoiseDMG:   50,
			Mult:       4.5,
		}
		area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5)
		c.Core.QueueAttack(ai, area, 0, 0, c.makeA1Cb())
		if c.Base.Cons >= 6 {
			ai.Abil, ai.Mult, ai.PoiseDMG = "Feathered Fight (C6)", 2.5, 25
			for range count {
				c.Core.QueueAttack(ai, area, 0, 0, c.makeA1Cb())
			}
		}
	}
}
