package ganyu

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key = "ganyu-c1"
	c4Key = "ganyu-c4"
	c4Dur = 180
	c6Key = "ganyu-c6"
)

// Ganyu C1: Taking DMG from a Charge Level 2 Frostflake Arrow or Frostflake Arrow Bloom decreases opponents' Cryo RES by 15% for 6s.
// A hit regenerates 2 Energy for Ganyu. This effect can only occur once per Charge Level 2 Frostflake Arrow, regardless if Frostflake Arrow itself or its Bloom hit the target.
func (c *char) c1() info.AttackCBFunc {
	if c.Base.Cons < 1 {
		return nil
	}
	done := false

	return func(a info.AttackCB) {
		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag(c1Key, 360),
			Ele:   attributes.Cryo,
			Value: -0.15,
		})
		if done {
			return
		}
		done = true
		c.AddEnergy(c1Key, 2)
	}
}

func (c *char) c4() {
	m := make([]float64, attributes.EndStatType)
	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(c4Key, -1),
			Amount: func(_ *info.AttackEvent, t info.Target) []float64 {
				x, ok := t.(*enemy.Enemy)
				if !ok {
					return nil
				}
				// reset stacks on expiry
				if !x.StatusIsActive(c4Key) {
					x.RemoveTag(c4Key)
					return nil
				}
				stacks := x.GetTag(c4Key)
				m[attributes.DmgP] = float64(stacks) * 0.05
				if c.Enlightened.IsSome() {
					m[attributes.DmgP] = .05 + .15*float64(stacks-1)
				}
				return m
			},
		})
	}
}

func (c *char) bloomBonus() {
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = .6
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("ganyu-c1-bloom", -1),
		Amount: func(a *info.AttackEvent, t info.Target) []float64 {
			if (a.Info.Abil == bloomName || a.Info.Abil == codexName) && c.inField(t) {
				return m
			}
			return nil
		},
	})
}

func (c *char) discernment() {
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = .5
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("ganyu-discernment", 600),
		AffectedStat: attributes.ATKP,
		Amount:       func() []float64 { return m },
	})
}
