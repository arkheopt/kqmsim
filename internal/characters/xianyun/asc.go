package xianyun

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a4ICDKey = "xianyun-a4-icd"
	a1Key    = "xianyun-a1"
	a1Dur    = 20 * 60
)

var a1Crit = []float64{0.0, 0.04, 0.06, 0.08, 0.10}

var a1CritDMG = []float64{0, .28, .32, .36, .40}

func (c *char) a1() {
	for i, char := range c.Core.Player.Chars() {
		buff := make([]float64, attributes.EndStatType)
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase("xianyun-a1-buff", -1),
			Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
				if atk.Info.AttackTag != attacks.AttackTagPlunge {
					return nil
				}
				stackCount := min(c.a1Buffer[i], 4)
				if stackCount == 0 {
					return nil
				}
				buff[attributes.CR] = a1Crit[stackCount]
				if c.Enlightened.IsSome() {
					buff[attributes.CD] = a1CritDMG[stackCount]
				}
				return buff
			},
		})
	}
}

func (c *char) a1cb() info.AttackCBFunc {
	if c.Base.Ascension < 1 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		stacks := 1
		if c.Base.Cons >= 1 && c.Enlightened.IsSome() && !c.StatusIsActive(c1EnhanceA1ICDKey) {
			c.AddStatus(c1EnhanceA1ICDKey, 30, true)
			stacks++
		}
		for idx, char := range c.Core.Player.Chars() {
			c.a1Buffer[idx] += stacks
			char.AddStatus(a1Key, a1Dur, true)
			char.SetTag(a1Key, min(c.a1Buffer[idx], 4))
			char.QueueCharTask(func() {
				c.a1Buffer[idx] -= stacks
				char.SetTag(a1Key, min(c.a1Buffer[idx], 4))
			}, a1Dur)
		}
	}
}

func (c *char) a4AtkUpdate(src int) func() {
	return func() {
		if c.burstSrc != src || !c.StatusIsActive(burstKey) {
			return
		}
		c.a4Atk = c.TotalAtk()
		c.Core.Tasks.Add(c.a4AtkUpdate(src), 0.5*60)
	}
}

func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4Max, c.a4Ratio = 9000, 2
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if !c.a4Pending || ae.Info.AttackTag != attacks.AttackTagPlunge || ae.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		// OnApplyAttack runs once per shockwave, OnEnemyHit once per target.
		c.a4Pending = false
		active := c.Core.Player.ActiveChar()
		if !active.StatusIsActive(a4ICDKey) {
			active.AddStatus(a4ICDKey, 24, true)
			active.SetTag(a4ICDKey, 0)
		}
		count := active.Tag(a4ICDKey)
		if count > 0 {
			if c.Enlightened.IsNone() || count >= 2 || c.adeptalAssistStacks == 0 {
				return
			}
			c.starwickerAttack()
		}
		active.SetTag(a4ICDKey, count+1)
		amt := min(c.a4Max, c.a4Ratio*c.a4Atk)
		c.Core.Log.NewEvent("Xianyun A4 proc dmg add", glog.LogPreDamageMod, ae.Info.ActorIndex).
			Write("atk", c.a4Atk).Write("ratio", c.a4Ratio).Write("addition", amt)
		ae.Info.FlatDmg += amt
	}, "xianyun-starwicker-hook")
}

func (c *char) enlightenedInit() {
	if c.Enlightened.IsNone() {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
}

func (c *char) grandAccordShredCB() info.AttackCBFunc {
	if !c.hasAccord {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		if c.Core.Status.Duration(keys.GrandAccordKey) == 0 {
			return
		}

		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}

		ele := c.Core.Player.ActiveChar().Base.Element

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("xianyun-grand-accord-shred-"+ele.String(), 4.5*60),
			Ele:   ele,
			Value: -0.4,
		})
	}
}
