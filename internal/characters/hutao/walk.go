package hutao

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func (c *char) Walk(p map[string]int) (action.Info, error) {
	a, err := c.Character.Walk(p)
	last := c.Core.Player.LastAction
	if _, explicit := p["f"]; err != nil || explicit || last.Char != c.Index() {
		return a, err
	}
	if last.Type != action.ActionAttack && last.Type != action.ActionCharge {
		return a, nil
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

// Until walk cancels are measured, use the next normal's start as the recovery estimate.
func (c *char) withWalk(a action.Info, key string) action.Info {
	base := a.Frames
	walk := base(action.ActionAttack)
	if f := c.walkFrames[key]; f > 0 {
		walk = f
		if a.State == action.NormalAttackState {
			walk = frames.AtkSpdAdjust(f, c.Stat(attributes.AtkSpd))
		}
	}
	walk = max(walk, a.CanQueueAfter)
	a.AnimationLength = max(a.AnimationLength, walk)
	a.Frames = func(next action.Action) int {
		if next == action.ActionWalk {
			return walk
		}
		return base(next)
	}
	return a
}

var normalWalkKeys = [normalHitNum]string{"walk_n1", "walk_n2", "walk_n3", "walk_n4", "walk_n5", "walk_n6"}
