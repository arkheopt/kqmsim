package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
)

const skillDashLength = 14

func (c *char) Dash(p map[string]int) (action.Info, error) {
	if !c.StatusIsActive(skillHoldKey) {
		return c.Character.Dash(p)
	}

	// Execute dash CD logic
	c.ApplyDashCD()

	// consume stamina at end of the dash
	c.Core.Tasks.Add(func() {
		req := c.Core.Player.AbilStamCost(c.Index(), action.ActionDash, p)
		c.Core.Player.UseStam(req, action.ActionDash)
	}, skillDashLength)

	dashJumpLength := c.DashToJumpLength()
	return action.Info{
		Frames: func(a action.Action) int {
			switch a {
			case action.ActionAttack:
				return 16
			case action.ActionJump:
				return dashJumpLength
			default:
				return skillDashLength
			}
		},
		AnimationLength: 16,
		CanQueueAfter:   dashJumpLength,
		State:           action.DashState,
	}, nil
}

func (c *char) Walk(p map[string]int) (action.Info, error) {
	a, err := c.Character.Walk(p)
	if _, explicit := p["f"]; err != nil || explicit || c.getBlessing() != honor {
		return a, err
	}
	base := a.Frames
	a.CanQueueAfter = 0
	a.Frames = func(next action.Action) int {
		if next == action.ActionAttack {
			return 0
		}
		return base(next)
	}
	return a, nil
}
