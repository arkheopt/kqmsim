package starsealededict

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	compounding = "starsealed-edict-em"
	maxStacks   = 3
)

type Weapon struct{}

func (*Weapon) SetIndex(int) {}
func (*Weapon) Init() error  { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	if p.Refine < 0 || p.Refine > len(skillEM) {
		return nil, fmt.Errorf("invalid Starsealed Edict refinement: %d", p.Refine)
	}
	r := max(1, p.Refine) - 1
	key := "starsealed-edict-" + char.Base.Key.String()
	cd := make([]float64, attributes.EndStatType)
	cd[attributes.CD] = 0.24 + 0.06*float64(r)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("starsealed-edict-cd", -1),
		AffectedStat: attributes.CD,
		Amount:       func() []float64 { return cd },
	})

	stacks := 0
	em := make([]float64, attributes.EndStatType)
	stellar := make([]float64, attributes.EndStatType)
	c.Events.Subscribe(event.OnSkill, func(...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		stacks = 0
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(compounding, skillDuration*60),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				em[attributes.EM] = skillEM[r] + float64(stacks)*stackEM[r]
				return em
			},
		})
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag("starsealed-edict-ssc", skillDuration*60),
			Amount: func(a *info.AttackEvent, _ info.Target) []float64 {
				if stacks == 0 || a.Info.AttackTag != attacks.AttackTagDirectStellarConduct || !char.StatusIsActive(reactable.PolestarFieldKey) {
					return nil
				}
				stellar[attributes.CD] = float64(stacks) * stackCD[r]
				return stellar
			},
		})
	}, key)

	onReaction := func(args ...any) {
		if stacks == maxStacks || char.StatusDuration(compounding) == 0 {
			return
		}
		ai := args[1].(*info.AttackEvent).Info
		if !ai.SourceIsSim && ai.ActorIndex >= 0 && ai.ActorIndex < len(c.Player.Chars()) {
			stacks++
		}
	}
	for evt := event.ReactionEventStartDelim + 1; evt < event.OnShatter; evt++ {
		c.Events.Subscribe(evt, onReaction, key)
	}
	return &Weapon{}, nil
}
