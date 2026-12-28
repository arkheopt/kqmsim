package zhongli

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const particleICDKey = "zhongli-particle-icd"

func (c *char) newStele(dur, destroyAfter int) {
	player := c.Core.Combat.Player()
	c.newSteleAt(info.CalcOffsetPoint(player.Pos(), info.Point{Y: 3}, player.Direction()), dur, destroyAfter)
}

func (c *char) newSteleAt(stelePos info.Point, dur, destroyAfter int) {
	flat := c.a4Skill()
	// deal damage when created
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Stone Stele (Initial)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   200,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       skill[c.TalentLvlSkill()],
		FlatDmg:    flat,
	}
	steleDir := c.Core.Combat.Player().Direction()
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(stelePos, nil, 2), 0, 0, c.particleCB())

	// Two steles can spawn on the same frame.
	c.steleID--
	con := &stoneStele{
		src:    c.steleID,
		expiry: c.Core.F + dur,
		c:      c,
		dir:    steleDir,
		pos:    stelePos,
	}

	if len(c.steles) >= c.maxStele {
		oldest := c.steles[0]
		if oldest.outcrop {
			oldest.OnDestruct()
		} else {
			c.Core.Constructs.Destroy(oldest.src)
		}
	}
	c.steles = append(c.steles, con)
	c.Core.Constructs.New(con, false)
	if destroyAfter > 0 && destroyAfter < dur {
		c.Core.Tasks.Add(func() {
			if !con.removed && !con.outcrop {
				c.Core.Constructs.DestroyByEnemy(con.src)
			}
		}, destroyAfter)
	}
	// Snapshot buffs for resonance ticks
	aiSnap := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Stone Stele (Tick)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   0,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       skillTick[c.TalentLvlSkill()],
		FlatDmg:    flat,
	}
	snap := c.Snapshot(&aiSnap)
	con.snapshot = info.AttackEvent{
		Info:        aiSnap,
		Snapshot:    snap,
		SourceFrame: c.Core.F,
	}

	c.Core.Tasks.Add(con.resonate, 120)
}

func (s *stoneStele) resonate() {
	c := s.c
	if s.removed || c.Core.F >= s.expiry {
		return
	}
	c.onResonance()
	_, others := c.Core.Constructs.ConstructsByType(construct.GeoConstructZhongliSkill)
	cb := c.particleCB()
	pulse := func(con construct.Construct) {
		pos := info.CalcOffsetPoint(con.Pos(), info.Point{Y: -4}, con.Direction())
		c.Core.QueueAttackWithSnap(s.snapshot.Info, s.snapshot.Snapshot, combat.NewBoxHitOnTarget(pos, nil, 8, 8), 0, cb)
	}
	pulse(s)
	for _, other := range others {
		if other.Pos().Sub(s.pos).MagnitudeSquared() <= 64 {
			pulse(other)
		}
	}
	c.Core.Tasks.Add(s.resonate, 120)
}

func (c *char) particleCB() info.AttackCBFunc {
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if c.StatusIsActive(particleICDKey) {
			return
		}
		c.AddStatus(particleICDKey, 1.5*60, true)
		if c.Core.Rand.Float64() < 0.5 {
			c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Geo, c.ParticleDelay) // TODO: this used to be +20
		}
	}
}
