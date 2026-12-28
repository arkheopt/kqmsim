package zhongli

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	spearKey  = "zhongli-splendorous-heavens"
	spearName = "Splendorous Heavens"
	c4Key     = "zhongli-c4"
)

func (c *char) lithicCount() int {
	if !c.hasAccord {
		return 0
	}
	n := 0
	pos := c.Core.Combat.Player().Pos()
	for _, s := range c.steles {
		if s.pos.Sub(pos).MagnitudeSquared() <= c.lithicRadius*c.lithicRadius {
			n++
		}
	}
	return n
}

func (c *char) initAccord() {
	hp := make([]float64, attributes.EndStatType)
	hp[attributes.HPP] = .25
	for _, ch := range c.Core.Player.Chars() {
		if ch.Enlightened.IsNone() {
			continue
		}
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("zhongli-grand-accord", -1),
			AffectedStat: attributes.HPP,
			Amount: func() []float64 {
				if c.Core.Status.Duration(keys.GrandAccordKey) > 0 {
					return hp
				}
				return nil
			},
		})
	}
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = .5
	if c.Base.Cons >= 6 {
		m[attributes.CD] = .8
	}
	for _, ch := range c.Core.Player.Chars() {
		ch.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase("zhongli-lithic-unity", -1),
			Amount: func(a *info.AttackEvent, _ info.Target) []float64 {
				if (a.Info.ActorIndex == c.Index() || a.Info.ActorIndex == c.Core.Player.Active()) && c.lithicCount() > 0 {
					return m
				}
				return nil
			},
		})
	}
	if c.Base.Cons >= 6 {
		c.Core.Events.Subscribe(event.OnEnemyHit, c.onSpearHit, spearKey)
	}
}

func (c *char) onResonance() {
	n := c.lithicCount()
	if n == 0 {
		return
	}
	if c.Base.Cons >= 6 && c.Core.F >= c.nextSpear {
		c.Core.Player.ActiveChar().AddStatus(spearKey, -1, false)
		c.nextSpear = c.Core.F + 228
	}
	if c.Core.F < c.nextResonance {
		return
	}
	c.nextResonance = c.Core.F + 108
	hp := c.MaxHP()
	mult := .259
	if c.Base.Cons >= 1 && n >= 2 {
		mult *= 1.39
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(), Abil: "Empyrean Resonance",
		AttackTag: attacks.AttackTagElementalArt, ICDTag: attacks.ICDTagNone, ICDGroup: attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt, PoiseDMG: 30, Element: attributes.Geo, FlatDmg: mult * hp,
	}
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, c.resonanceRadius)
	c.Core.QueueAttack(ai, area, 0, 0, func(a info.AttackCB) {
		if e, ok := a.Target.(info.Enemy); ok {
			reduceRes(e, "zhongli-empyrean-", min(.175, hp*.005/1000), 360)
		}
	})
}

func (c *char) onSpearHit(args ...any) {
	a := args[1].(*info.AttackEvent)
	if a.Info.ActorIndex < 0 || a.Info.SourceIsSim || a.Info.AttackTag.IsReaction() || a.Info.Abil == spearName {
		return
	}
	owner := c.Core.Player.ByIndex(a.Info.ActorIndex)
	if !owner.StatusIsActive(spearKey) {
		return
	}
	owner.DeleteStatus(spearKey)
	ai := info.AttackInfo{
		ActorIndex: c.Index(), Abil: spearName,
		AttackTag: attacks.AttackTagNone, ICDTag: attacks.ICDTagNone, ICDGroup: attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault, PoiseDMG: 75, Element: attributes.Geo, FlatDmg: .59 * c.MaxHP(),
	}
	area := combat.NewCircleHitOnTarget(args[0].(info.Target).Pos(), nil, c.spearRadius)
	c.Core.QueueAttack(ai, area, 0, c.spearDelay)
}
