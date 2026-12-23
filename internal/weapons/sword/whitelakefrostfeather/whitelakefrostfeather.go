package whitelakefrostfeather

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	name      = "whitelake-frostfeather"
	maxStacks = 3
)

type Weapon struct{}

func (*Weapon) SetIndex(int) {}
func (*Weapon) Init() error  { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	key := name + "-" + char.Base.Key.String()
	r := float64(p.Refine - 1)
	atk, cd, energy := 0.08+0.02*r, 0.5+0.15*r, 4+0.5*r
	lament := stacks.NewMultipleRefreshNoRemove(maxStacks, char.QueueCharTask, &c.F)

	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if ai.SourceIsSim || ai.ActorIndex != char.Index() || (ai.AttackTag != attacks.AttackTagElementalArt && ai.AttackTag != attacks.AttackTagElementalArtHold) {
			return
		}
		if char.StatusDuration(name+"-stack-icd") > 0 {
			return
		}
		char.AddStatus(name+"-stack-icd", 6, false)
		lament.Add(8 * 60)
	}, key)

	atkBuff := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(name+"-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			n := lament.Count()
			if n == 0 {
				return nil
			}
			atkBuff[attributes.ATKP] = float64(n) * atk
			return atkBuff
		},
	})

	cdBuff := make([]float64, attributes.EndStatType)
	cdBuff[attributes.CD] = cd
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(name+"-cd", -1),
		Amount: func(a *info.AttackEvent, _ info.Target) []float64 {
			if !a.Info.AttackTag.IsStellarDirect() || lament.Count() < maxStacks {
				return nil
			}
			return cdBuff
		},
	})
	c.Events.Subscribe(event.OnSpecialReactionAttack, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		if a.Info.ActorIndex == char.Index() && a.Info.AttackTag.IsStellarReact() && lament.Count() == maxStacks {
			a.Snapshot.Stats[attributes.CD] += cd
		}
	}, key)

	restore := func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if ai.SourceIsSim || ai.ActorIndex != char.Index() || lament.Count() < maxStacks || char.StatusDuration(name+"-energy-icd") > 0 {
			return
		}
		char.AddStatus(name+"-energy-icd", 210, false)
		char.AddEnergy(name, energy)
	}
	c.Events.Subscribe(event.OnStellarConduct, restore, key)
	c.Events.Subscribe(event.OnStellarSwirl, restore, key)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if args[1].(*info.AttackEvent).Info.AttackTag.IsStellar() {
			restore(args...)
		}
	}, key)
	return &Weapon{}, nil
}
