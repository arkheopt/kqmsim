package pingmo

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

// Provisional polearm timings adapted from Shenhe and Hu Tao.
var (
	hitmarks     = [][]int{{14}, {17}, {11, 15, 19}, {18}, {26}}
	normalFrames = [][]int{
		frames.InitNormalCancelSlice(14, 23), frames.InitNormalCancelSlice(17, 29),
		frames.InitNormalCancelSlice(19, 33), frames.InitNormalCancelSlice(18, 27),
		frames.InitNormalCancelSlice(26, 49),
	}
	chargeFrames = frames.InitAbilSlice(81)
)

func init() {
	normalFrames[0][action.ActionCharge] = 22
	normalFrames[1][action.ActionAttack] = 17
	normalFrames[2][action.ActionAttack] = 32
	normalFrames[3][action.ActionAttack] = 25
	chargeFrames[action.ActionAttack] = 48
	chargeFrames[action.ActionSkill] = 49
	chargeFrames[action.ActionBurst] = 49
	chargeFrames[action.ActionDash] = 25
	chargeFrames[action.ActionJump] = 25
	chargeFrames[action.ActionSwap] = 46
}

func (c *char) infused() bool { return c.c6Hits > 0 && c.StatusIsActive(infusionKey) }

func (c *char) Snapshot(ai *info.AttackInfo) info.Snapshot {
	switch ai.AttackTag {
	case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
		if c.infused() {
			ai.Element = attributes.Hydro
			ai.IgnoreInfusion = true
		}
	}
	return c.Character.Snapshot(ai)
}

func (c *char) Attack(map[string]int) (action.Info, error) {
	n := c.NormalCounter
	defer c.AdvanceNormalIndex()
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               fmt.Sprintf("Normal %d", n),
		AttackTag:          attacks.AttackTagNormal,
		ICDTag:             attacks.ICDTagNormalAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               attack[n][c.TalentLvlAttack()],
		PoiseDMG:           16,
		HitlagFactor:       .01,
		HitlagHaltFrames:   1.2,
		CanBeDefenseHalted: true,
	}
	for _, f := range hitmarks[n] {
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: .5}, 2.5), 0, 0)
		}, f)
	}
	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, normalFrames),
		AnimationLength: normalFrames[n][action.InvalidAction],
		CanQueueAfter:   hitmarks[n][len(hitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}

func (c *char) ChargeAttack(map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentLvlAttack()],
		PoiseDMG:           120,
		HitlagFactor:       .01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, .8), 25, 25)
	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: 81,
		CanQueueAfter:   25,
		State:           action.ChargeAttackState,
	}, nil
}

func (c *char) LowPlungeAttack(p map[string]int) (action.Info, error) {
	return c.plungeAttack(p, false)
}

func (c *char) HighPlungeAttack(p map[string]int) (action.Info, error) {
	return c.plungeAttack(p, true)
}

func (c *char) plungeAttack(p map[string]int, high bool) (action.Info, error) {
	if c.Core.Player.Airborne() != player.AirborneXianyun {
		return action.Info{}, errors.New("plunge requires an airborne character")
	}
	defer c.Core.Player.SetAirborne(player.Grounded)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Plunge Collision",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       plunge[c.TalentLvlAttack()],
		PoiseDMG:   25,
	}
	if p["collision"] > 0 {
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 1), 38, 38)
	}
	hit, length, radius := 44, 58, 3.0
	ai.StrikeType = attacks.StrikeTypeBlunt
	ai.Abil, ai.Mult, ai.PoiseDMG = "Low Plunge", lowPlunge[c.TalentLvlAttack()], 100
	if high {
		hit, length, radius = 45, 60, 5
		ai.Abil, ai.Mult, ai.PoiseDMG = "High Plunge", highPlunge[c.TalentLvlAttack()], 150
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, radius), hit, hit)
	return action.Info{
		Frames:          func(action.Action) int { return length },
		AnimationLength: length,
		CanQueueAfter:   length,
		State:           action.PlungeAttackState,
	}, nil
}
