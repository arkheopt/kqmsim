package pingmo

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	lakeLotus = iota
	mountainPavilion
	arboredZithersong
)

const (
	// Provisional EQ timings from https://lunaris.moe/run/vJIvBtMm7F
	skillHit      = 31
	skillFrames   = 42
	burstHit      = 102
	burstFrames   = 114
	fieldDuration = 20 * 60
)

func (c *char) Skill(map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Sanctifying Strains",
		AttackTag:  attacks.AttackTagElementalArt,
		Element:    attributes.Hydro,
		Durability: 25,
		PoiseDMG:   50,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.Tasks.Add(func() {
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), 0, 0, c.particles)
		c.openField(false)
	}, skillHit)
	c.SetCD(action.ActionSkill, 15*60)
	return action.Info{
		Frames:          func(action.Action) int { return skillFrames },
		AnimationLength: skillFrames,
		CanQueueAfter:   skillFrames,
		State:           action.SkillState,
	}, nil
}

func (c *char) particles(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive("pingmo-particles") {
		return
	}
	c.AddStatus("pingmo-particles", 12*60, false)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Hydro, c.ParticleDelay)
}

func (c *char) Burst(map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Threefold Heart-Strings",
		AttackTag:  attacks.AttackTagElementalBurst,
		Element:    attributes.Hydro,
		Durability: 25,
		PoiseDMG:   100,
		Mult:       burst[c.TalentLvlBurst()],
	}
	if c.Base.Cons >= 6 {
		c.AddStatus(infusionKey, 8*60, false)
		c.c6Hits = 7
	}
	for i := range c.sceneryUntil {
		c.sceneryUntil[i] = c.Core.F + 360
	}
	c.panorama()
	c.Core.Tasks.Add(func() {
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 8), 0, 0)
		c.grantCleansing(3)
		c.openField(true)
	}, burstHit)
	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(4)
	return action.Info{
		Frames:          func(action.Action) int { return burstFrames },
		AnimationLength: burstFrames,
		CanQueueAfter:   burstFrames,
		State:           action.BurstState,
	}, nil
}

func (c *char) openField(epiphany bool) {
	fresh := c.Core.F >= c.fieldUntil
	c.fieldUntil = c.Core.F + fieldDuration
	if fresh {
		c.enigmas = 0
		c.createEnigma()
	}
	if epiphany {
		c.epiphanyUntil = c.fieldUntil
		c.scheduleZither()
	}
}

func (c *char) nearbyEnemy() info.Enemy {
	return c.Core.Combat.ClosestEnemyWithinArea(combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10), nil)
}

func (c *char) createEnigma() {
	if c.Core.F >= c.fieldUntil {
		return
	}
	if c.nearbyEnemy() != nil {
		c.enigmas++
	}
	interval := 192 - c.reduction
	c.nextEnigma = c.Core.F + interval
	c.Core.Tasks.Add(func() {
		if c.Core.F == c.nextEnigma {
			c.createEnigma()
		}
	}, interval)
}

func (c *char) scheduleZither() {
	interval := 204 - c.reduction
	c.nextZither = c.Core.F + interval
	c.Core.Tasks.Add(func() {
		if c.Core.F != c.nextZither || c.Core.F >= c.epiphanyUntil {
			return
		}
		if target := c.nearbyEnemy(); target != nil {
			c.manifest(arboredZithersong, target)
		}
		c.scheduleZither()
	}, interval)
}

func (c *char) trigger(kind int) {
	if c.Core.F >= c.fieldUntil || c.enigmas == 0 || c.Core.F < c.ready[kind] {
		return
	}
	target := c.nearbyEnemy()
	if target == nil {
		return
	}
	c.enigmas--
	c.ready[kind] = c.Core.F + [2]int{180, 240}[kind] - c.reduction
	c.manifest(kind, target)
}

func (c *char) manifest(kind int, target info.Enemy) {
	name := [3]string{"Lake Lotus", "Mountain Pavilion", "Arbored Zithersong"}[kind]
	area := combat.NewCircleHitOnTarget(target, nil, 4)
	c.sceneryUntil[kind] = c.Core.F + 360
	if c.Base.Cons >= 1 {
		c.atkBuff("pingmo-c1-"+name, .10, 360)
	}
	if min(c.sceneryUntil[0], c.sceneryUntil[1], c.sceneryUntil[2]) > c.Core.F {
		c.panorama()
	}
	if c.Base.Cons >= 4 {
		for _, e := range c.Core.Combat.EnemiesWithinArea(area, nil) {
			e.AddDefMod(info.DefMod{
				Base:  modifier.NewBaseWithHitlag("pingmo-c4", 360),
				Value: -.30})
		}
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       name,
		ICDTag:     attacks.ICDTagPingmoGadget,
		ICDGroup:   attacks.ICDGroupPingmoGadget,
		Element:    attributes.Hydro,
		Durability: 25,
		PoiseDMG:   20,
	}
	if c.Core.F < c.epiphanyUntil {
		ai.Mult = [3][]float64{lotus, pavilion, zithersong}[kind][c.TalentLvlBurst()]
		ai.PoiseDMG = 40
		ai.AttackTag = attacks.AttackTagElementalArt
		if kind == arboredZithersong {
			ai.AttackTag = attacks.AttackTagElementalBurst
		}
	}
	c.Core.QueueAttack(ai, area, 0, 0)
	c.grantCleansing(1)
}
