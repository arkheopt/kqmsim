package pingmo

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	cleansingKey = "pingmo-cleansing"
	panoramaKey  = "pingmo-panorama"
	infusionKey  = "pingmo-c6-infusion"
)

func (c *char) sharesWith(ch *character.CharWrapper) bool {
	return ch.Index() == c.Index() || c.hasAccord && (ch.Enlightened.IsSome() || c.Base.Cons >= 2)
}

func (c *char) grandAccord(ch *character.CharWrapper) {
	m := attributes.Stats{attributes.ATKP: .30}
	ch.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("pingmo-grand-accord", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.Core.Status.Duration(keys.GrandAccordKey) > 0 {
				return m[:]
			}
			return nil
		},
	})
}

func stacks(ch *character.CharWrapper) int {
	if !ch.StatusIsActive(cleansingKey) {
		return 0
	}
	return ch.Tags[cleansingKey]
}

func (c *char) grantCleansing(n int) {
	for _, ch := range c.Core.Player.Chars() {
		if !c.sharesWith(ch) {
			continue
		}
		ch.Tags[cleansingKey] = min(5, stacks(ch)+n)
		ch.AddStatus(cleansingKey, 20*60, false)
		if c.Base.Cons >= 6 {
			m := attributes.Stats{attributes.CD: 1}
			ch.AddStatMod(character.StatMod{
				Base:         modifier.NewBase("pingmo-c6-cd", 3*60),
				AffectedStat: attributes.CD,
				Amount:       func() []float64 { return m[:] },
			})
		}
	}
}

func (c *char) onHit(args ...any) {
	a := args[1].(*info.AttackEvent)
	ai := &a.Info
	if ai.SourceIsSim || ai.ActorIndex < 0 {
		return
	}
	active := ai.ActorIndex == c.Core.Player.Active()
	var mult float64
	switch ai.AttackTag {
	case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
		if !active {
			return
		}
		mult = cleansingActive[c.TalentLvlSkill()]
		if ai.AttackTag == attacks.AttackTagNormal {
			if ai.ActorIndex == c.Index() && c.infused() {
				ai.FlatDmg += 5 * c.TotalAtk()
				c.c6Hits--
			}
		} else if c.Core.F < c.fieldUntil {
			a.Callbacks = append(a.Callbacks, func(info.AttackCB) { c.trigger(lakeLotus) })
		}
	case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
		if c.Core.F < c.fieldUntil && ai.ICDTag != attacks.ICDTagPingmoGadget {
			a.Callbacks = append(a.Callbacks, func(info.AttackCB) { c.trigger(mountainPavilion) })
		}
		if active {
			return
		}
		mult = cleansingOffField[c.TalentLvlSkill()]
	default:
		return
	}
	ch := c.Core.Player.ByIndex(ai.ActorIndex)
	if stacks(ch) == 0 {
		return
	}
	ch.Tags[cleansingKey]--
	capAtk := 2500.0
	if c.Base.Cons >= 1 {
		capAtk = 3000
	}
	if c.Base.Cons >= 2 {
		mult *= 1.6
	}
	ai.FlatDmg += mult * min(capAtk, c.TotalAtk())
}

func (c *char) atkBuff(key string, bonus float64, duration int) {
	m := attributes.Stats{attributes.ATKP: bonus}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(key, duration),
		AffectedStat: attributes.ATKP,
		Amount:       func() []float64 { return m[:] },
	})
}

func (c *char) panorama() {
	if c.Base.Ascension < 4 {
		return
	}
	c.AddStatus(panoramaKey, 600, false)
	if c.Base.Cons >= 1 {
		c.atkBuff("pingmo-c1-panorama", .20, 600)
	}
	for _, ch := range c.Core.Player.Chars() {
		var m attributes.Stats
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("pingmo-a4", 600),
			AffectedStat: attributes.NoStat,
			Extra:        true,
			Amount: func() []float64 {
				atk := c.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK()
				bonus := min(.4, atk*.016/100)
				for i := attributes.PyroP; i <= attributes.DendroP; i++ {
					m[i] = bonus
				}
				return m[:]
			},
		})
	}
}
