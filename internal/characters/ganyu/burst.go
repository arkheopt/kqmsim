package ganyu

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var burstFrames []int
var giantShower = [...]float64{4.216, 4.5322, 4.8484, 5.27, 5.5862, 5.9024, 6.324, 6.7456, 7.1672, 7.5888, 8.0104, 8.432, 8.959, 9.486, 10.013}

func (c *char) inField(t info.Target) bool {
	return c.fieldEnd > c.Core.F && t.IsWithinArea(c.field)
}

func (c *char) a4() {
	for _, ch := range c.Core.Player.Chars() {
		m := make([]float64, attributes.EndStatType)
		m[attributes.CryoP] = .2
		if ch.Enlightened.IsSome() {
			for _, stat := range []attributes.Stat{attributes.PyroP, attributes.HydroP, attributes.ElectroP, attributes.CryoP, attributes.AnemoP, attributes.GeoP, attributes.DendroP} {
				m[stat] += .2
			}
		}
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("ganyu-field", -1),
			AffectedStat: attributes.NoStat,
			Amount: func() []float64 {
				if c.inField(c.Core.Combat.Player()) {
					return m
				}
				return nil
			},
		})
	}
}

const (
	burstStart   = 122
	burstMarkKey = "ganyu-burst-mark"
)

func init() {
	burstFrames = frames.InitAbilSlice(125) // Q -> D/J
	burstFrames[action.ActionAttack] = 124  // Q -> N1
	burstFrames[action.ActionAim] = 124     // Q -> CA, assumed
	burstFrames[action.ActionSkill] = 124   // Q -> E
	burstFrames[action.ActionSwap] = 122    // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	opening := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Celestial Shower (0 dmg)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		Element:    attributes.Physical,
		PoiseDMG:   400,
	}
	c.Core.QueueAttack(opening, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3), 6, 6)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Celestial Shower",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       shower[c.TalentLvlBurst()],
	}
	const fallTime = 8
	first, interval := 0, 18
	if c.Enlightened.IsSome() && c.soloCryo {
		ai.Abil = "Celestial Shower (Giant Ice Shard)"
		ai.Mult = giantShower[c.TalentLvlBurst()]
		ai.PoiseDMG = 80
		first, interval = 3*60-fallTime, 270
		if c.giantInterval > 0 {
			first, interval = 0, min(c.giantInterval, 900)
		}
	}
	snap := c.Snapshot(&ai)

	c.Core.Status.Add("ganyuburst", 15*60+burstStart)

	burstArea := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10)
	c.Core.Tasks.Add(func() {
		c.field = burstArea
		c.fieldEnd = c.Core.F + 900
	}, burstStart)
	for i := first; i < 900; i += interval {
		shard := ai
		if c.Enlightened.IsSome() && !c.soloCryo {
			shard.Mult *= 1 + float64((i/180)*(c.TalentLvlBurst()+1))*.01
		}
		c.Core.Tasks.Add(func() {
			enemy := c.Core.Combat.RandomEnemyWithinArea(
				burstArea,
				func(e info.Enemy) bool {
					return !e.StatusIsActive(burstMarkKey)
				},
			)
			var pos info.Point
			if enemy != nil {
				pos = enemy.Pos()
				enemy.AddStatus(burstMarkKey, 1.45*60, true) // same enemy can't be targeted again for 1.45s
			} else {
				pos = info.CalcRandomPointFromCenter(burstArea.Shape.Pos(), 0.5, 9.5, c.Core.Rand)
			}
			c.Core.QueueAttackWithSnap(shard, snap, combat.NewCircleHitOnTarget(pos, nil, 2.5), fallTime)

		}, i+burstStart)
	}
	legacyA4 := !c.Enlightened.IsSome() && c.Base.Ascension >= 4
	m := make([]float64, attributes.EndStatType)
	m[attributes.CryoP] = .2
	limit := 5
	if c.Enlightened.IsSome() {
		limit = 4
	}
	for i := 0; i < 900 && (legacyA4 || c.Base.Cons >= 4); i += 18 {
		c.Core.Tasks.Add(func() {
			if legacyA4 && c.Core.Combat.Player().IsWithinArea(burstArea) {
				active := c.Core.Player.ActiveChar()
				active.AddStatMod(character.StatMod{
					Base:         modifier.NewBaseWithHitlag("ganyu-field", 60),
					AffectedStat: attributes.CryoP,
					Amount: func() []float64 {
						return m
					},
				})
			}
			// c4 debuff tick
			if c.Base.Cons >= 4 {
				enemies := c.Core.Combat.EnemiesWithinArea(burstArea, nil)
				// increase stacks every 3s but apply c4 status on every tick
				// c4 lingers for 3s
				increase := i%180 == 0
				for _, e := range enemies {
					fresh := !e.StatusIsActive(c4Key)
					if fresh {
						e.RemoveTag(c4Key)
					}
					e.AddStatus(c4Key, c4Dur, true)
					if fresh || increase {
						c4Stacks := min(e.GetTag(c4Key)+1, limit)
						e.SetTag(c4Key, c4Stacks)
						c.Core.Log.NewEvent(c4Key+" tick on enemy", glog.LogCharacterEvent, c.Index()).
							Write("stacks", c4Stacks).
							Write("enemy key", e.Key())
					}
				}
			}
		}, i+burstStart)
	}

	// add cooldown to sim
	c.SetCD(action.ActionBurst, 15*60)
	// use up energy
	c.ConsumeEnergy(3)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}
