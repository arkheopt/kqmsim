package zhongli

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func (c *char) addJadeShield() {
	base := shieldBase[c.TalentLvlSkill()] + shieldPer[c.TalentLvlSkill()]*c.MaxHP()

	jade := c.newShield(base, 1200)
	c.Core.Player.Shields.Add(jade)
	c.Tags["shielded"] = 1
	c.Tags["a1"] = 0

	for i := 0; i <= 1200; i += 18 {
		c.Core.Tasks.Add(func() {
			// stop applying if not shielded
			if c.Core.Player.Shields.Get(shield.ZhongliJadeShield) != jade {
				return
			}
			enemies := c.Core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7.5), nil)
			for _, e := range enemies {
				reduceRes(e, "zhongli-", .2, 60)
			}
		}, i)
	}
}

func (c *char) removeJadeShield() {
	c.Tags["shielded"] = 0
	c.Tags["a1"] = 0
}

func (c *char) newShield(base float64, dur int) *shd {
	n := &shd{}
	n.Tmpl = &shield.Tmpl{}
	n.ActorIndex = c.Index()
	n.Target = -1
	n.Src = c.Core.F
	n.ShieldType = shield.ZhongliJadeShield
	n.Ele = attributes.Geo
	n.HP = base
	n.Name = "Zhongli Skill"
	n.Expires = c.Core.F + dur
	n.c = c
	return n
}

type shd struct {
	*shield.Tmpl
	c *char
}

func (s *shd) OnExpire() {
	s.c.removeJadeShield()
}

func (s *shd) OnDamage(dmg float64, ele attributes.Element, bonus float64) (float64, bool) {
	taken, ok := s.Tmpl.OnDamage(dmg, ele, bonus)
	// try healing first
	if s.c.Base.Cons >= 6 {
		// 40% of dmg is converted into healing, but cannot exceed 8% of each char max hp
		// so we have to go through each char one at a time....

		active := s.c.Core.Player.ActiveChar()
		heal := 0.4 * dmg
		maxhp := active.MaxHP()
		if heal > 0.08*maxhp {
			heal = 0.08 * maxhp
		}
		s.c.Core.Player.Heal(info.HealInfo{
			Caller:  s.c.Index(),
			Target:  active.Index(),
			Message: "Chrysos, Bounty of Dominator",
			Src:     heal,
			Bonus:   s.c.Stat(attributes.Heal),
		})
	}
	if !ok {
		s.c.removeJadeShield()
	}
	if ok && s.c.Tags["a1"] < 5 {
		s.c.Tags["a1"]++
	}
	return taken, ok
}

func reduceRes(e info.Enemy, prefix string, value float64, duration int) {
	for _, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro, attributes.Geo, attributes.Anemo, attributes.Physical, attributes.Dendro} {
		e.AddResistMod(info.ResistMod{Base: modifier.NewBaseWithHitlag(prefix+ele.String(), duration), Ele: ele, Value: -value})
	}
}
