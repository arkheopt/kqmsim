package hutao

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c6ICDKey     = "hutao-c6-icd"
	c6HealIcdKey = "hutao-c6-heal-icd"
)

func (c *char) c1AccordInit() {
	if c.Base.Cons < 1 {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.20
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag("hutao-c1-accord", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if !c.StatModIsActive(paramitaBuff) {
				return nil
			}
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				return m
			default:
				return nil
			}
		},
	})
}

func (c *char) c1OnSkill() {
	if c.Base.Cons < 1 {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	c.c1Stacks = 0
	c.c1CaCount = 0
}

func (c *char) c1AccordOnNa() {
	if c.Base.Cons < 1 {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if !c.hasAccord {
		return
	}

	if c.c1CaCount >= 3 || !c.StatModIsActive(paramitaBuff) {
		return
	}

	c.c1Stacks = min(c.c1Stacks+1, 3)
}

func (c *char) c1AccordCaFlatDmg() float64 {
	if c.Base.Cons < 1 {
		return 0
	}

	if c.Enlightened.IsNone() {
		return 0
	}

	if !c.hasAccord {
		return 0
	}

	scaling := 0.30 * float64(c.c1Stacks)

	if c.c1Stacks >= 3 {
		scaling += 3.1
	}
	c.c1Stacks = 0
	c.c1CaCount++
	return scaling * c.TotalAtk()
}

func (c *char) c2AccordInit() {
	if c.Base.Cons < 2 {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if !c.hasAccord {
		return
	}

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != c.Index() {
			return
		}

		if !e.StatusIsActive(bbDebuff) {
			return
		}

		var amt float64
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal:
			amt = c.MaxHP() * 0.03
		case attacks.AttackTagExtra:
			amt = c.MaxHP() * 0.0333
		default:
			return
		}

		c.Core.Log.NewEvent("adding c2 flat dmg", glog.LogCharacterEvent, c.Index()).Write("amt", amt)
		atk.Info.FlatDmg += amt
	}, "hutao-c2-accord")
}

func (c *char) c2AccordNaCB(a info.AttackCB) {
	if c.Base.Cons < 2 {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if !c.hasAccord {
		return
	}

	c.applyBB(a)
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.c6buff = make([]float64, attributes.EndStatType)
	c.c6buff[attributes.CR] = 1

	c.c6CDbuff = make([]float64, attributes.EndStatType)
	// check for C6 proc on hurt
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if di.ActorIndex != c.Index() || di.Amount <= 0 {
			return
		}
		c.checkc6()
	}, "hutao-c6")
	c.Core.Tasks.Add(c.checkOneHP, 1)
}

func (c *char) checkOneHP() {
	if c.CurrentHP() > 0 && c.CurrentHP() < 2 {
		c.checkc6()
	}
	c.QueueCharTask(c.checkOneHP, 120)
}

func (c *char) checkc6() {
	limit := .25
	if c.hasAccord {
		limit = .5
	}
	if c.CurrentHPRatio() > limit {
		return
	}
	lethal := c.CurrentHP() <= 0
	if lethal && c.StatusIsActive(c6HealIcdKey) {
		return
	}
	if lethal || (c.hasAccord && c.CurrentHP() <= 1+1e-9 && !c.StatusIsActive(c6HealIcdKey)) {
		c.AddStatus(c6HealIcdKey, 3600, false)
		if c.hasAccord {
			c.Core.Player.Heal(info.HealInfo{
				Caller: c.Index(), Target: c.Index(), Message: "Butterfly's Embrace",
				Type: info.HealTypePercent, Src: .4, Bonus: c.Stat(attributes.Heal),
			})
		} else {
			c.SetHPByAmount(1)
		}
	}

	// check if c6 is on icd
	if c.StatusIsActive(c6ICDKey) {
		return
	}

	// increase crit rate to 100%
	c.AddStatMod(character.StatMod{
		Base: modifier.NewBaseWithHitlag("hutao-c6", 600),
		Amount: func() []float64 {
			return c.c6buff
		},
	})

	icd := 60 * 60
	if c.Enlightened.IsSome() && c.hasAccord {
		// increase cd based on excess cr
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("hutao-c6-cd", 600),
			AffectedStat: attributes.CD,
			Extra:        true,
			Amount: func() []float64 {
				// calculate excess crit rate
				excessCR := c.NonExtraStat(attributes.CR) - 1
				excessCR = max(min(excessCR, 1), 0)
				c.c6CDbuff[attributes.CD] = excessCR * 1.5
				return c.c6CDbuff
			},
		})
		icd = 30 * 60
	}

	c.AddStatus(c6ICDKey, icd, false)
	if !c.hasAccord {
		c.AddStatus(c6HealIcdKey, icd, false)
	}
}

// Upon defeating an enemy affected by a Blood Blossom that Hu Tao applied
// herself, all nearby allies in the party (excluding Hu Tao herself) will have
// their CRIT Rate increased by 12% for 15s.
func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}

	c.c4buff = make([]float64, attributes.EndStatType)
	c.c4buff[attributes.CR] = 0.12
	c.Core.Events.Subscribe(event.OnTargetDied, func(args ...any) {
		t, ok := args[0].(*enemy.Enemy)
		// do nothing if not an enemy
		if !ok {
			return
		}
		if !t.StatusIsActive(bbDebuff) {
			return
		}
		for i, char := range c.Core.Player.Chars() {
			// does not affect hutao
			if c.Index() == i {
				continue
			}
			char.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag("hutao-c4", 900),
				AffectedStat: attributes.CR,
				Amount: func() []float64 {
					return c.c4buff
				},
			})
		}
	}, "hutao-c4")
}
