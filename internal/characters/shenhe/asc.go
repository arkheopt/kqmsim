package shenhe

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func (c *char) a4(hold bool) {
	if c.Base.Ascension < 4 {
		return
	}
	dur := 10 * 60
	if hold {
		dur = 15 * 60
	}
	enhanced := c.Enlightened.IsSome()
	key := "shenhe-a4"
	if !enhanced {
		if hold {
			key += "-hold"
		} else {
			key += "-press"
		}
	}
	for _, other := range c.Core.Player.Chars() {
		other.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(key, dur),
			Amount: func(a *info.AttackEvent, _ info.Target) []float64 {
				switch a.Info.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
					if enhanced || hold {
						return c.skillBuff
					}
				case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
					if enhanced || !hold {
						return c.skillBuff
					}
				}
				return nil
			},
		})
	}
}

func (c *char) enlightenedInit() {
	if !c.Enlightened.IsSome() {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.3
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("shenhe-grand-accord", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.Core.Status.Duration(keys.GrandAccordKey) == 0 {
				return nil
			}
			return m
		},
	})
}
