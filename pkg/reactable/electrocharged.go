package reactable

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	LunarChargeEnableKey = "lunarcharge-enabled"
	ecInitialDelay       = 10
	ecInterval           = 60
	ecMinInterval        = 30
)

func (r *Reactable) TryAddEC(a *info.AttackEvent) bool {
	if _, ok := r.core.Flags.Custom[LunarChargeEnableKey]; ok {
		return r.TryAddLC(a)
	}

	if a.Info.Durability < info.ZeroDur {
		return false
	}
	// if there's still frozen left don't try to ec
	// game actively rejects ec reaction if frozen is present
	if r.GetAuraDurability(info.ReactionModKeyFrozen) > info.ZeroDur {
		return false
	}

	// adding ec or hydro just adds to durability
	switch a.Info.Element {
	case attributes.Hydro:
		// if there's no existing hydro or electro then do nothing
		if r.GetAuraDurability(info.ReactionModKeyElectro) < info.ZeroDur {
			return false
		}
		// add to hydro durability (can't add if the atk already reacted)
		// TODO: this shouldn't happen here
		if !a.Reacted {
			r.attachOrRefillNormalEle(info.ReactionModKeyHydro, a.Info.Durability, a.Info.ActorIndex)
		}
	case attributes.Electro:
		// if there's no existing hydro or electro then do nothing
		if r.GetAuraDurability(info.ReactionModKeyHydro) < info.ZeroDur {
			return false
		}
		// add to electro durability (can't add if the atk already reacted)
		if !a.Reacted {
			r.attachOrRefillNormalEle(info.ReactionModKeyElectro, a.Info.Durability, a.Info.ActorIndex)
		}
	default:
		return false
	}

	a.Reacted = true
	r.core.Events.Emit(event.OnElectroCharged, r.self, a)

	// at this point ec is refereshed so we need to trigger a reaction
	// and change ownership
	atk := info.AttackInfo{
		ActorIndex:       a.Info.ActorIndex,
		DamageSrc:        r.self.Key(),
		Abil:             string(info.ReactionTypeElectroCharged),
		AttackTag:        attacks.AttackTagECDamage,
		ICDTag:           attacks.ICDTagECDamage,
		ICDGroup:         attacks.ICDGroupReactionB,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		IgnoreDefPercent: 1,
	}
	char := r.core.Player.ByIndex(a.Info.ActorIndex)
	em := char.Stat(attributes.EM)
	flatdmg, snap := combat.CalcReactionDmg(char.Base.Level, char, atk, em)
	atk.FlatDmg = 2.0 * flatdmg
	r.ecAtk = atk
	r.ecSnapshot = snap

	if r.ecNextTick == -1 {
		r.ecNextTick = r.core.F + ecInitialDelay + ecInterval
		r.core.QueueAttackWithSnap(
			r.ecAtk,
			r.ecSnapshot,
			combat.NewSingleTargetHit(r.self.Key()),
			ecInitialDelay,
		)

		evtRemovalTyp := event.OnEnemyDamage
		evtRemovalKey := fmt.Sprintf("ec-%v", r.self.Key())
		r.core.Tasks.Add(r.nextECTick(r.ecNextTick), ecInitialDelay+ecInterval)
		// subscribe to wane ticks
		r.core.Events.Subscribe(evtRemovalTyp, func(args ...any) {
			// target should be first, then snapshot
			n := args[0].(info.Target)
			a := args[1].(*info.AttackEvent)
			dmg := args[2].(float64)
			// TODO: there's no target index
			if n.Key() != r.self.Key() {
				return
			}
			if a.Info.AttackTag != attacks.AttackTagECDamage {
				return
			}
			// ignore if this dmg instance has been wiped out due to icd
			if dmg == 0 {
				return
			}
			// ignore if we no longer have both electro and hydro
			if r.GetAuraDurability(info.ReactionModKeyElectro) < info.ZeroDur ||
				r.GetAuraDurability(info.ReactionModKeyHydro) < info.ZeroDur {
				r.core.Events.Unsubscribe(evtRemovalTyp, evtRemovalKey)
				return
			}

			// wane in 0.1 seconds
			r.core.Tasks.Add(func() {
				r.waneEC()
			}, 6)
		}, evtRemovalKey)
	}

	return true
}

func (r *Reactable) waneEC() {
	r.reduceMod(info.ReactionModKeyElectro, 10)
	r.reduceMod(info.ReactionModKeyHydro, 10)
	r.core.Log.NewEvent("ec wane",
		glog.LogElementEvent,
		-1,
	).
		Write("aura", "ec").
		Write("target", r.self.Key()).
		Write("hydro", r.GetAuraDurability(info.ReactionModKeyHydro)).
		Write("electro", r.GetAuraDurability(info.ReactionModKeyElectro))

	// ec is gone
	r.checkEC()
}

func (r *Reactable) checkEC() {
	if r.GetAuraDurability(info.ReactionModKeyElectro) <= info.ZeroDur || r.GetAuraDurability(info.ReactionModKeyHydro) <= info.ZeroDur {
		r.ecNextTick = -1
		r.core.Events.Unsubscribe(event.OnEnemyDamage, fmt.Sprintf("ec-%v", r.self.Key()))
		r.core.Log.NewEvent("ec expired",
			glog.LogElementEvent,
			-1,
		).
			Write("aura", "ec").
			Write("target", r.self.Key()).
			Write("hydro", r.GetAuraDurability(info.ReactionModKeyHydro)).
			Write("electro", r.GetAuraDurability(info.ReactionModKeyElectro))
	}
}

func (r *Reactable) ecExpiring() bool {
	for _, mod := range [...]info.ReactionModKey{info.ReactionModKeyHydro, info.ReactionModKeyElectro} {
		rate := r.DecayRate[mod]
		if rate > 0 && r.GetAuraDurability(mod) <= rate+info.ZeroDur {
			return true
		}
	}
	return false
}

func (r *Reactable) nextECTick(due int) func() {
	return func() {
		if r.ecNextTick != due {
			return
		}
		if r.GetAuraDurability(info.ReactionModKeyElectro) <= info.ZeroDur || r.GetAuraDurability(info.ReactionModKeyHydro) <= info.ZeroDur {
			return
		}
		// A same-frame application can extend the aura before an early tick runs.
		if r.core.F < due && !r.ecExpiring() {
			return
		}
		r.ecNextTick = r.core.F + ecInterval
		r.core.Tasks.Add(r.nextECTick(r.ecNextTick), ecInterval)
		r.core.QueueAttackWithSnap(r.ecAtk, r.ecSnapshot, combat.NewSingleTargetHit(r.self.Key()), 0)
	}
}
