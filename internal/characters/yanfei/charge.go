package yanfei

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	chargeFrames []int
	chargeRadius = []float64{2.5, 3, 3.5, 4, 4}
)

const chargeHitmark = 63

func init() {
	chargeFrames = frames.InitAbilSlice(79)          // CA -> N1
	chargeFrames[action.ActionCharge] = 78           // CA -> CA
	chargeFrames[action.ActionSkill] = chargeHitmark // CA -> E
	chargeFrames[action.ActionBurst] = chargeHitmark // CA -> Q
	chargeFrames[action.ActionDash] = 51             // CA -> D
	chargeFrames[action.ActionJump] = 49             // CA -> J
	chargeFrames[action.ActionSwap] = 59             // CA -> Swap
}

// Charge attack function - handles seal use
func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	consumed := c.seals()
	bonus := chargeBonus{verdict: c.sealedVerdict}
	if c.hasC6Enlightened() {
		bonus.crit = 0.05 * float64(consumed)
	}
	c.sealedVerdict = false
	c.sealCount = 0
	c.DeleteStatus(sealBuffKey)
	c.a1(consumed)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   80,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       charge[consumed][c.TalentLvlAttack()],
	}
	if c.hasAccord {
		ai.Mult *= 2.4
	}

	// add windup if we're in idle or swap only
	windup := 16
	if c.Core.Player.CurrentState() == action.Idle || c.Core.Player.CurrentState() == action.SwapState {
		windup = 0
	}
	radius := chargeRadius[consumed]
	// TODO: Not sure of snapshot timing
	c.QueueCharTask(func() {
		snap := bonus.apply(c.Snapshot(&ai))
		c.Core.QueueAttackWithSnap(
			ai,
			snap,
			combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, radius),
			0,
			c.makeA4CB(bonus),
		)
	}, chargeHitmark-windup)

	c.Core.Log.NewEvent("yanfei charge attack consumed seals", glog.LogCharacterEvent, c.Index()).
		Write("current_seals", consumed)

	return action.Info{
		Frames:          func(next action.Action) int { return chargeFrames[next] - windup },
		AnimationLength: chargeFrames[action.InvalidAction] - windup,
		CanQueueAfter:   chargeFrames[action.ActionJump] - windup, // earliest cancel is before hitmark
		State:           action.ChargeAttackState,
	}, nil
}

type chargeBonus struct {
	verdict bool
	crit    float64
}

func (b chargeBonus) apply(s info.Snapshot) info.Snapshot {
	if b.verdict {
		s.Stats[attributes.PyroP] += 0.2
	}
	s.Stats[attributes.CR] += b.crit
	return s
}
