package pingmo

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	hasAccord                 bool
	reduction                 int
	enigmas                   int
	fieldUntil, epiphanyUntil int
	nextEnigma, nextZither    int
	ready                     [2]int
	sceneryUntil              [3]int
	c6Hits                    int
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := &char{Character: tmpl.NewWithWrapper(s, w)}
	c.EnergyMax = 55
	c.NormalHitNum = len(attack)
	c.SkillCon = 3
	c.BurstCon = 5
	if v, ok := p.Params["enlightened"]; !ok || v != 0 {
		c.Enlightened = character.EnlightenedBoth
	}
	w.Character = c
	return nil
}

func (c *char) Init() error {
	c.hasAccord = c.Enlightened.IsSome() && c.Core.Player.HasAccord()
	for _, ch := range c.Core.Player.Chars() {
		if c.Base.Ascension >= 1 && ch.Index() != c.Index() && ch.CharZone == info.ZoneLiyue {
			c.reduction = min(48, c.reduction+24)
		}
		if c.hasAccord && c.sharesWith(ch) {
			c.grandAccord(ch)
		}
	}
	c.Core.Events.Subscribe(event.OnAttack, func(...any) { c.trigger(lakeLotus) }, "pingmo-lotus")
	c.Core.Events.Subscribe(event.OnEnemyHit, c.onHit, "pingmo-cleansing")
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "accord":
		return c.hasAccord, nil
	case "epiphany":
		return c.epiphanyUntil > c.Core.F, nil
	case "panorama":
		return c.StatusIsActive(panoramaKey), nil
	case "cleansing":
		return stacks(c.Core.Player.ActiveChar()), nil
	case "enigmas":
		if c.Core.F >= c.fieldUntil {
			return 0, nil
		}
		return c.enigmas, nil
	default:
		return c.Character.Condition(fields)
	}
}
