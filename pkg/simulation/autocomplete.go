package simulation

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
)

// Cursor is an editor-only driver. It reuses the normal simulation phases but
// yields at a queue boundary, before the sentinel wait can consume any frames.
// A failed cursor must be discarded. No collectors are flushed between edits.
type Cursor struct {
	*Simulation
	initialized bool
}

const CursorMarker = 97011301

var errCursor = errors.New("editor cursor reached")

type cursorEvaluator struct{ action.Evaluator }

func (e cursorEvaluator) NextAction() (*action.Eval, error) {
	a, err := e.Evaluator.NextAction()
	if err == nil && a != nil && a.Action == action.ActionWait && a.Param["f"] == CursorMarker {
		return nil, errCursor
	}
	if a == nil && err == nil {
		return nil, errors.New("cursor not reached")
	}
	if a != nil && a.Action == action.ActionWait && a.Param["f"] > 18000 {
		return nil, errors.New("wait too long")
	}
	return a, err
}

// Advance starts an evaluator for just the appended fragment. The core retains
// pending particles, animation, RNG, cooldowns, event subscriptions and tasks.
func (c *Cursor) Advance(e action.Evaluator) error {
	s := c.Simulation
	s.eval = cursorEvaluator{e}
	defer func() { e.Exit(); s.eval = nil }()
	state := stateFn(initialize)
	if c.initialized {
		go e.Start()
		state = queuePhase
	}
	for steps := 0; state != nil; steps++ {
		if s.C.F > 18000 || steps > 100000 {
			return fmt.Errorf("editor simulation budget exceeded")
		}
		next, err := state(s)
		if errors.Is(err, errCursor) {
			c.initialized = true
			return nil
		}
		if err != nil {
			return err
		}
		state = next
	}
	return errors.New("simulation ended before cursor")
}
