package torrentsofspring

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const measure = "torrents-of-spring-measure"

type Weapon struct {
	core     *core.Core
	holder   *character.CharWrapper
	bonus    float64
	enhanced bool
}

func (w *Weapon) SetIndex(int) {}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{core: c, holder: char, bonus: 0.15 + 0.05*float64(p.Refine)}
	atk := 0.12 + 0.04*float64(p.Refine)
	m := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("torrents-of-spring-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			m[attributes.ATKP] = atk
			if w.enhanced && char.StatusIsActive(measure) {
				m[attributes.ATKP] += atk
			}
			return m
		},
	})
	return w, nil
}

func (w *Weapon) Init() error {
	c, char := w.core, w.holder
	key := "torrents-of-spring-" + char.Base.Key.String()
	for _, member := range c.Player.Chars() {
		member.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(key, -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct || c.Player.Active() != member.Index() || !char.StatusIsActive(measure) {
					return 0
				}
				if w.enhanced {
					return w.bonus * 2
				}
				return w.bonus
			},
		})
	}
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		if a.Info.ActorIndex != char.Index() || a.Info.SourceIsSim {
			return
		}
		a.Callbacks = append(a.Callbacks, func(info.AttackCB) {
			if char.StatusIsActive(measure) {
				w.enhanced = true
			}
		})
	}, key)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent).Info
		if a.ActorIndex != char.Index() || a.SourceIsSim {
			return
		}
		if a.Element == attributes.Electro {
			if !char.StatusIsActive(measure) {
				w.enhanced = false
			}
			char.AddStatus(measure, 15*60, true)
		}
		if a.AttackTag == attacks.AttackTagDirectStellarConduct && char.StatusIsActive(measure) {
			w.enhanced = true
		}
	}, key)
	return nil
}
