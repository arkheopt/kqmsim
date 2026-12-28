package xiao

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1IcdKey  = "xiao-c1-icd"
	c2CdKey   = "xiao-c2-cd"
	c6BuffKey = "xiao-c6"
)

func (c *char) c1OnFeatherConsume() {
	if c.Base.Cons < 1 {
		return
	}
	if c.Enlightened.IsNone() {
		return
	}
	if c.StatusIsActive(c1IcdKey) {
		return
	}

	c.AddStatus(c1IcdKey, 15*60, true)
	c.AddEnergy("xiao-c1-enlightened", 30.0)
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ER] = 0.25
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("xiao-c2", -1),
		AffectedStat: attributes.ER,
		Amount: func() []float64 {
			if c.Core.Player.Active() != c.Index() {
				return m
			}
			return nil
		},
	})

	if c.Enlightened.IsNone() {
		return
	}

	mC2 := make([]float64, attributes.EndStatType)
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if di.Amount <= 0 {
			return
		}
		if di.ActorIndex != c.Index() {
			return
		}
		if c.Core.Player.Active() != c.Index() {
			return
		}

		if !c.StatusIsActive(c2CdKey) {
			c.c2Stacks = 0
		}
		c.c2Stacks = min(c.c2Stacks+1, 3)
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2CdKey, 15*60),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				mC2[attributes.CD] = float64(c.c2Stacks) * .4
				return mC2
			},
		})
	}, c2CdKey)
}

func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DEFP] = 1
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("xiao-c4", -1),
		AffectedStat: attributes.DEFP,
		Amount: func() []float64 {
			if c.CurrentHPRatio() <= 0.5 {
				return m
			}
			return nil
		},
	})

	if c.Enlightened.IsNone() {
		return
	}

	c.Core.Events.Subscribe(event.OnPlayerHit, func(args ...any) {
		charIndex := args[0].(int)
		if charIndex != c.Index() {
			return
		}

		atk := args[1].(*info.AttackEvent)

		if atk.Info.Mult <= 0 && atk.Info.FlatDmg <= 0 {
			return
		}

		if !c.StatusIsActive(burstBuffKey) {
			return
		}
		dr := 0.5
		if c.CurrentHPRatio() < 0.5 {
			dr = 0.7
		}

		atk.Info.Mult *= (1.0 - dr)
		atk.Info.FlatDmg *= (1.0 - dr)
		c.Core.Log.NewEvent("xiao damage reduction (c4)", glog.LogCharacterEvent, c.Index()).
			Write("damage reduction", dr)
	}, "xiao-c4-burst")
}

func (c *char) c6cb() info.AttackCBFunc {
	if c.Base.Cons < 6 {
		return nil
	}
	c.c6Count = 0
	done := false
	return func(a info.AttackCB) {
		if done {
			return
		}
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if !c.StatusIsActive(burstBuffKey) {
			return
		}
		c.c6Count++
		if c.c6Count == 2 {
			c.triggerC6()
			done = true
		}
	}
}

func (c *char) triggerC6() {
	if c.Base.Cons < 6 {
		return
	}
	if c.StatusIsActive(c6BuffKey) {
		return
	}
	c.ResetActionCooldown(action.ActionSkill)

	c.AddStatus(c6BuffKey, 72, true)
	c.Core.Log.NewEvent("Xiao C6 activated", glog.LogCharacterEvent, c.Index()).
		Write("new E charges", c.Tags["eCharge"]).
		Write("expiry", c.Core.F+72)

	c.c6Count = 0
}
