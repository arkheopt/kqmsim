package xianyun

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1EnhanceA1ICDKey = "xianyun-c1-enhance-a1-icd"
	c2Key             = "xianyun-c2"
	c2PartyKey        = "xianyun-c2-enlightened"
	c4Icd             = "xianyun-c4-icd"
	c6Key             = "xianyun-c6"
)

const (
	c2Dur    = 15 * 60
	c4IcdDur = 5 * 60
	c6Dur    = 16 * 60
)

var (
	c4Ratio = []float64{0, 0.5, 0.8, 1.5}
	c6Buff  = []float64{0, 0.15, 0.35, 0.7}
)

func (c *char) c1() {
	if c.Base.Cons < 1 {
		return
	}
	c.SetNumCharges(action.ActionSkill, 2)
}

func (c *char) c2() {
	if c.Base.Cons < 2 {
		return
	}

	c.a4Max = 18000
	c.a4Ratio = 4
}

func (c *char) c2buff() {
	if c.Base.Cons < 2 {
		return
	}

	m := attributes.Stats{attributes.ATKP: .20}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c2Key, c2Dur),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return m[:]
		},
	})
}

func (c *char) c2PartyBuff() {
	if c.Base.Cons < 2 {
		return
	}

	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.50

	for _, char := range c.Core.Player.Chars() {
		if c.Index() == char.Index() {
			continue
		}
		if char.Enlightened.IsNone() {
			continue
		}
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2PartyKey, c2Dur),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}
}

func (c *char) c4cb() info.AttackCBFunc {
	if c.Base.Cons < 4 {
		return nil
	}
	ratio := c4Ratio[c.skillCounter]
	used := false
	return func(a info.AttackCB) {
		if used || a.Target.Type() != info.TargettableEnemy {
			return
		}
		used = true
		if c.Enlightened.IsSome() && c.c4AdeptalAssistStacks > 0 && c.StatusIsActive(burstKey) {
			c.c4AdeptalAssistStacks--
			c.adeptalAssistStacks++
			if c.adeptalAssistStacks == 1 {
				for _, ch := range c.Core.Player.Chars() {
					ch.AddStatus(player.XianyunAirborneBuff, c.StatusDuration(burstKey), false)
				}
			}
		}
		if c.StatusIsActive(c4Icd) {
			return
		}
		c.Core.Player.Heal(info.HealInfo{
			Caller: c.Index(), Target: -1, Message: "Mystery Millet Gourmet (C4)",
			Src: ratio * c.TotalAtk(), Bonus: c.Stat(attributes.Heal),
		})
		c.AddStatus(c4Icd, c4IcdDur, true)
	}
}

func (c *char) c6() {
	if c.Base.Cons < 6 {
		return
	}
	c.AddStatus(c6Key, c6Dur, true)
	c.SetTag(c6Key, 8)
}

func (c *char) c6mod(snap *info.Snapshot) {
	if c.Base.Cons < 6 {
		return
	}
	old := snap.Stats[attributes.CD]
	snap.Stats[attributes.CD] += c6Buff[c.skillCounter]
	c.Core.Log.NewEvent("c6 adding crit DMG", glog.LogCharacterEvent, c.Index()).
		Write("old", old).
		Write("new", snap.Stats[attributes.CD])
}

func (c *char) c6DefShredCB() info.AttackCBFunc {
	if c.Base.Cons < 6 {
		return nil
	}

	if !c.hasAccord {
		return nil
	}

	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}

		e.AddDefMod(info.DefMod{
			Base:  modifier.NewBaseWithHitlag("xianyun-c6-def-shred", 16*60),
			Value: -0.3,
		})
	}
}
