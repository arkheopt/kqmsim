package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const c1ICDKey = "danica-c1-icd"

func (c *char) c1OnSkillEntry() {
	if c.Base.Cons < 1 {
		return
	}

	if c.StatusIsActive(c1ICDKey) {
		return
	}

	c.AddStatus(c1ICDKey, 14*60, true)
	c.AddEnergy("danica-c1", 20)
}

func (c *char) c1BonusAtkBuff() float64 {
	if c.Base.Cons < 1 {
		return 0
	}

	return 1
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.c2EntryReady = true
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		if a.Info.SourceIsSim || a.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		i := a.Info.ActorIndex
		if c.chorus[i] == 0 {
			return
		}
		c.chorus[i]--
		a.Info.FlatDmg += 0.8 * c.TotalAtk()
	}, "danica-c2")
}

func (c *char) summonAnchor() {
	if !c.StatusIsActive(skillKey) {
		c.will = 0
	}
	c.skillSrc = c.Core.F
	c.AddStatus(skillKey, 25*60, true)
	c.a1OnSkill()
	if c.Base.Cons >= 2 {
		for i := range c.Core.Player.Chars() {
			c.chorus[i] = 10
		}
	}
}
