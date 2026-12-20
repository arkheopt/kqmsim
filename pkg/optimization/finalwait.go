package optimization

import (
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
)

const maxFinalWait = 90

type waitProbe struct {
	action.Evaluator
	core *core.Core
	last action.Action
	dps  []float64
}

func (p *waitProbe) NextAction() (*action.Eval, error) {
	next, err := p.Evaluator.NextAction()
	if next != nil {
		p.last = next.Action
	}
	if err != nil || next != nil || p.dps != nil || p.last == action.ActionWait {
		return next, err
	}

	// The first tick after the queue empties is the original end frame.
	p.dps = make([]float64, 0, maxFinalWait+1)
	p.core.Events.Subscribe(event.OnTick, func(...any) {
		p.dps = append(p.dps, p.core.Combat.TotalDamage*60/float64(p.core.F))
	}, "final-wait")
	return &action.Eval{Action: action.ActionWait, Param: map[string]int{"f": maxFinalWait}}, nil
}

func OptimizeFinalWait(raw string, cfg *info.ActionList, program ast.Node) (string, error) {
	if !cfg.Settings.DamageMode {
		return raw, nil
	}
	var totals [maxFinalWait + 1]float64
	for seed := int64(1); seed <= 8; seed++ {
		settings := cfg.Copy()
		settings.Settings.CollectStats = []string{""}
		c, err := simulation.NewCore(seed, false, settings)
		if err != nil {
			return raw, err
		}
		e, err := eval.NewEvaluator(ast.NewFile(), program.Copy(), c)
		if err != nil {
			return raw, err
		}
		probe := &waitProbe{Evaluator: e, core: c}
		sim, err := simulation.New(settings, probe, c)
		if err != nil {
			return raw, err
		}
		if _, err := sim.Run(); err != nil {
			return raw, err
		}
		if len(probe.dps) == 0 {
			return raw, nil
		}
		for i := range totals {
			totals[i] += probe.dps[min(i, len(probe.dps)-1)]
		}
	}
	best := slices.Index(totals[:], slices.Max(totals[:]))
	if best <= 0 {
		return raw, nil
	}
	return fmt.Sprintf("%s\nwait(%d);", raw, best), nil
}
