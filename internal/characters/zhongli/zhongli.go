package zhongli

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	steles                                     []*stoneStele
	maxStele                                   int
	hasAccord                                  bool
	lithicRadius, resonanceRadius, spearRadius float64
	spearDelay, nextResonance, nextSpear       int
}

// TODO: need to clean up zhongli code still
func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 40
	c.BurstCon = 5
	c.SkillCon = 3
	c.NormalHitNum = normalHitNum

	if enabled, ok := p.Params["enlightened"]; !ok || enabled != 0 {
		c.Enlightened = character.EnlightenedBoth
	}
	param := func(key string, def int) int {
		if v, ok := p.Params[key]; ok && v >= 0 {
			return v
		}
		return def
	}
	c.lithicRadius = float64(param("lithic_radius", 8))
	c.resonanceRadius = float64(param("resonance_radius", 5))
	c.spearRadius = float64(param("spear_radius", 5))
	c.spearDelay = param("spear_delay", 30)
	c.maxStele = 1
	if c.Base.Cons >= 1 {
		c.maxStele = 2
		if c.Enlightened.IsSome() {
			c.SetNumCharges(action.ActionSkill, 2)
		}
	}

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.a1()
	c.hasAccord = c.Enlightened.IsSome() && c.Core.Player.HasAccord()
	if c.hasAccord {
		c.initAccord()
	}
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 9
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "accord":
		return c.hasAccord, nil
	case "stele-count", "outcrop-count":
		n := 0
		for _, s := range c.steles {
			if s.outcrop == (fields[0] == "outcrop-count") {
				n++
			}
		}
		return n, nil
	case "lithic-unity":
		return c.lithicCount() > 0, nil
	case "lithic-count":
		return c.lithicCount(), nil
	case "c4-active":
		return c.StatusIsActive(c4Key), nil
	case "c6-ready":
		return c.Core.Player.ActiveChar().StatusIsActive(spearKey), nil
	case "shielded":
		return c.Tags["shielded"], nil
	default:
		return c.Character.Condition(fields)
	}
}
