package xianyun

import (
	"strings"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

var burstFrames []int

const (
	burstHeal      = 4 // First heal is about 4f after hitmark
	burstHitmark   = 75
	burstKey       = "xianyun-burst"
	burstDuration  = 16 * 60
	burstRadius    = 7
	burstDoTRadius = 4.8
	burstDoTDelay  = 5
	lossKey        = "xianyun-burst-loss-icd"

	starwickerAbilKey = "Starwicker"
)

// TODO: dummy frame data from shenhe
func init() {
	burstFrames = frames.InitAbilSlice(103) // Q -> J
	burstFrames[action.ActionAttack] = 101  // Q -> N1
	burstFrames[action.ActionCharge] = 102  // Q -> CA
	burstFrames[action.ActionSkill] = 101   // Q -> E
	burstFrames[action.ActionDash] = 101    // Q -> D
	burstFrames[action.ActionWalk] = 101    // Q -> Walk
	burstFrames[action.ActionSwap] = 99     // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(18)
	c.burstCast()
	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstCast() {
	// initial heal
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Stars Gather at Dusk (Initial)",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       burst[c.TalentLvlBurst()],
		}

		burstArea := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstRadius)
		c.Core.QueueAttack(ai, burstArea, 0, 0)

		c.Core.Player.Heal(info.HealInfo{
			Caller:  c.Index(),
			Target:  -1,
			Message: "Stars Gather at Dusk Heal (Initial)",
			Src:     healInstantP[c.TalentLvlBurst()]*c.TotalAtk() + healInstantFlat[c.TalentLvlBurst()],
			Bonus:   c.Stat(attributes.Heal),
		})

		duration := burstDuration
		if c.hasAccord {
			duration += 4 * 60
		}
		c.AddStatus(burstKey, duration, false)

		c.c6()

		for _, char := range c.Core.Player.Chars() {
			// Due to the mechanism for how other characters check if they can do higher jumps
			// The other characters need to have the buff status on themselves.
			char.AddStatus(player.XianyunAirborneBuff, duration, false)
		}

		c.adeptalAssistStacks = 8
		c.c4AdeptalAssistStacks = 2

		src := c.Core.F
		c.burstSrc = src
		for i := burstHeal; i < duration; i += 150 {
			c.Core.Tasks.Add(func() {
				if c.burstSrc == src && c.StatusIsActive(burstKey) {
					c.burstHealDoT()
				}
			}, i)
		}
		if c.Base.Ascension >= 4 {
			c.a4AtkUpdate(src)()
		}
	}, burstHitmark)
}

func (c *char) burstPlungeDoTTrigger() {
	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		ai := args[0].(*info.AttackEvent).Info
		plunge := ai.AttackTag == attacks.AttackTagPlunge
		if !plunge && !strings.Contains(ai.Abil, "Low Plunge") && !strings.Contains(ai.Abil, "High Plunge") {
			return
		}
		c.a4Pending = false
		active := c.Core.Player.ActiveChar()
		if ai.ActorIndex != active.Index() || ai.Durability == 0 || strings.Contains(ai.Abil, "Collision") || !active.StatusIsActive(player.XianyunAirborneBuff) || c.adeptalAssistStacks == 0 {
			return
		}
		if !active.StatusIsActive(lossKey) {
			window := 3
			if c.Enlightened.IsSome() {
				window = 24
			}
			active.AddStatus(lossKey, window, true)
			c.starwickerAttack()
		}
		c.a4Pending = plunge
	}, "xianyun-starwicker-plunge-hook")
}

func (c *char) starwickerAttack() {
	aoe := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstDoTRadius)
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       starwickerAbilKey,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstDot[c.TalentLvlBurst()],
	}
	c.Core.QueueAttack(
		ai,
		aoe,
		burstDoTDelay,
		burstDoTDelay,
		c.grandAccordShredCB(),
	)
	c.adeptalAssistStacks--
	c.Core.Log.NewEvent("Xianyun Adeptal Assistance stack consumed", glog.LogPreDamageMod, c.Core.Player.Active()).
		Write("effect_ends_at", c.StatusExpiry(player.XianyunAirborneBuff)).
		Write("stacks_left", c.adeptalAssistStacks)
	if c.adeptalAssistStacks == 0 {
		for _, char := range c.Core.Player.Chars() {
			char.DeleteStatus(player.XianyunAirborneBuff)
		}
	}
}

func (c *char) burstHealDoT() {
	c.Core.Player.Heal(info.HealInfo{
		Caller:  c.Index(),
		Target:  -1,
		Message: "Starwicker Heal",
		Src:     healDotP[c.TalentLvlBurst()]*c.TotalAtk() + healDotFlat[c.TalentLvlBurst()],
		Bonus:   c.Stat(attributes.Heal),
	})
}
