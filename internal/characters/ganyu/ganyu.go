package ganyu

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/hacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func init() {
	hacks.RegisterNOSpecialChar(keys.Ganyu)
}

type char struct {
	*tmpl.Character
	a1Expiry                int
	hasAccord, soloCryo     bool
	codexStacks, codexLimit int
	lotuses                 []*iceLotus
	field                   info.AttackPattern
	fieldEnd                int
	giantInterval           int
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	c.a1Expiry = -1
	c.fieldEnd = -1

	if enabled, ok := p.Params["enlightened"]; !ok || enabled != 0 {
		c.Enlightened = character.EnlightenedYang
	}
	c.giantInterval = p.Params["giant_interval"]
	if c.giantInterval <= 0 {
		c.giantInterval = 90
	}

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	cryo := 0
	for _, ch := range c.Core.Player.Chars() {
		if ch.Base.Element == attributes.Cryo {
			cryo++
		}
	}
	c.soloCryo = cryo == 1
	c.hasAccord = c.Enlightened.IsSome() && c.Core.Player.HasAccord()
	charges := 1
	c.codexLimit = 2
	if c.Base.Cons >= 2 {
		charges++
		c.codexLimit++
	}
	if c.hasAccord {
		charges++
		m := make([]float64, attributes.EndStatType)
		m[attributes.CD] = .4
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("ganyu-grand-accord", -1),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				if c.Core.Status.Duration(keys.GrandAccordKey) > 0 {
					return m
				}
				return nil
			},
		})
	}
	c.SetNumCharges(action.ActionSkill, charges)
	if c.Enlightened.IsSome() {
		if c.Base.Ascension >= 4 {
			c.a4()
		}
		if c.Base.Cons >= 1 {
			c.bloomBonus()
		}
	}
	if c.Base.Cons >= 4 {
		c.c4()
	}
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 10
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "lotus-count":
		return len(c.lotuses), nil
	case "codex-stacks":
		return c.codexStacks, nil
	case "c6-ready":
		return c.Core.Status.Duration(c6Key) > 0, nil
	case "solo-cryo":
		return c.soloCryo, nil
	case "accord":
		return c.hasAccord, nil
	default:
		return c.Character.Condition(fields)
	}
}
