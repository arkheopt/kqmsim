// Package autocomplete owns a private preview of one GCSL document.
// The preview is never shared with the statistics or sample executors.
package autocomplete

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/gcs/parser"
	"github.com/genshinsim/gcsim/pkg/shortcut"
	"github.com/genshinsim/gcsim/pkg/simulation"
)

type Session struct {
	head    string
	cursors []*simulation.Cursor
}
type Request struct {
	Head       string
	Candidates []string
}
type Result struct {
	Allowed []string
	Frame   int
	Mode    string
}

var (
	// Only context-free instructions may run in a fresh evaluator. Any change
	// involving declarations, control flow or variables uses the full parser.
	literal = regexp.MustCompile("(?s)^([a-z0-9_]+)\\s+([a-z_]+)(?:\\[([a-z0-9_=, +.-]*)\\])?(?::([0-9]+))?;$")
	wait    = regexp.MustCompile("^(?:wait|delay)\\(\\s*[0-9]+\\s*\\);$")
	repeat  = regexp.MustCompile(":\\s*([0-9]+)")
)

func delta(old, head string) (string, bool) {
	if old == "" || strings.Contains(old, "execute_action") || strings.Contains(old, "fn ") {
		return "", false
	}
	var add string
	switch {
	case strings.HasPrefix(head, old):
		add = strings.TrimSpace(head[len(old):])
	case strings.HasSuffix(old, ";") && strings.HasPrefix(head, old[:len(old)-1]+","):
		// A trailing comma was provisionally closed with a semicolon.
		prev := old[:len(old)-1]
		last := strings.TrimSpace(prev[strings.LastIndexAny(prev, ";{}")+1:])
		fields := strings.Fields(last)
		if len(fields) < 2 {
			return "", false
		}
		add = fields[0] + " " + strings.TrimSpace(head[len(old):])
	default:
		return "", false
	}
	if !strings.HasSuffix(add, ";") {
		return "", false
	}
	for stmt := range strings.SplitSeq(strings.TrimSuffix(add, ";"), ";") {
		line := strings.TrimSpace(stmt) + ";"
		if wait.MatchString(line) {
			continue
		}
		m := literal.FindStringSubmatch(line)
		if m == nil || action.StringToAction(m[2]) == action.InvalidAction {
			return "", false
		}
		if _, ok := shortcut.CharNameToKey[m[1]]; !ok {
			return "", false
		}
		if m[3] != "" {
			for pair := range strings.SplitSeq(m[3], ",") {
				_, value, ok := strings.Cut(pair, "=")
				if _, err := strconv.Atoi(strings.TrimSpace(value)); !ok || err != nil {
					return "", false
				}
			}
		}
	}
	return add, true
}

func (s *Session) sync(head string) (string, error) {
	if head == s.head && len(s.cursors) > 0 {
		return "cached", nil
	}
	fragment, increment := delta(s.head, head)
	closing := ""
	mode := "advance"
	if !increment {
		mode = "reset"
		fragment = head
		depth := strings.Count(head, "{") - strings.Count(head, "}")
		if depth < 0 || depth > 80 {
			return "", errors.New("unbalanced blocks")
		}
		closing = strings.Repeat("\n}", depth)
	}
	if strings.Contains(fragment, strconv.Itoa(simulation.CursorMarker)) {
		return "", errors.New("reserved cursor marker")
	}
	for _, m := range repeat.FindAllStringSubmatch(fragment, -1) {
		if n, err := strconv.Atoi(m[1]); err != nil || n > 1000 {
			return "", errors.New("repeat limit")
		}
	}
	file := ast.NewFile()
	source := fragment + fmt.Sprintf("\nwait(%d);", simulation.CursorMarker) + closing
	cfg, tree, err := parser.New(file, source).Parse()
	if err != nil {
		return "", err
	}
	if !increment {
		if len(cfg.Errors) > 0 {
			return "", cfg.Errors[0]
		}
		cfg.Settings.CollectStats = []string{"autocomplete"}
		s.cursors = nil
		for _, seed := range []int64{1, 37} {
			copyCfg := cfg.Copy()
			core, err := simulation.NewCore(seed, false, copyCfg)
			if err != nil {
				return "", err
			}
			sim, err := simulation.New(copyCfg, nil, core)
			if err != nil {
				return "", err
			}
			s.cursors = append(s.cursors, &simulation.Cursor{Simulation: sim})
		}
	}
	for _, cursor := range s.cursors {
		evaluator, err := eval.NewEvaluator(file, tree.Copy(), cursor.C)
		if err != nil {
			return "", err
		}
		if err = cursor.Advance(evaluator); err != nil {
			return "", err
		}
	}
	s.head = head
	return mode, nil
}

// Check evaluates all proposals against the same queue boundary. A partial
// update cannot be reused, even if only the second seed failed.
func (s *Session) Check(req Request) (result Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("preview: %v", r)
		}
		if err != nil {
			*s = Session{}
		}
	}()
	if len(req.Head) > 200000 || len(req.Candidates) > 64 {
		return result, errors.New("preview request too large")
	}
	result.Mode, err = s.sync(strings.TrimSpace(req.Head))
	if err != nil {
		return result, err
	}
	result.Frame = s.cursors[0].C.F
	result.Allowed = []string{}
	for _, command := range req.Candidates {
		a, ok := candidate(command)
		if !ok {
			continue
		}
		for _, cursor := range s.cursors {
			if !available(cursor, a) {
				ok = false
				break
			}
		}
		if ok {
			result.Allowed = append(result.Allowed, command)
		}
	}
	return result, nil
}

// Use the game's parser for character aliases, legal parameters and values.
// Ignore only the missing configuration of this isolated action fragment.
func candidate(line string) (action.Eval, bool) {
	var a action.Eval
	if len(line) > 256 || !literal.MatchString(line) || strings.Contains(line, ":") {
		return a, false
	}
	_, tree, err := parser.New(ast.NewFile(), line).Parse()
	if err != nil {
		return a, false
	}
	root := tree.(*ast.BlockStmt)
	if len(root.List) != 1 {
		return a, false
	}
	block, ok := root.List[0].(*ast.BlockStmt)
	if !ok || len(block.List) != 1 {
		return a, false
	}
	call, ok := block.List[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 3 {
		return a, false
	}
	a.Char = shortcut.CharNameToKey[strings.Fields(line)[0]]
	a.Action = action.Action(call.Args[1].(*ast.NumberLit).IntVal)
	a.Param = map[string]int{}
	for key, value := range call.Args[2].(*ast.MapExpr).Fields {
		n, ok := value.(*ast.NumberLit)
		if !ok {
			return a, false
		}
		a.Param[key] = int(n.IntVal)
	}
	return a, true
}

// Inspect availability for queuing, not instantaneous animation cancellation.
// ReadyCheck emits OnActionFailed. Never call it while ranking alternatives.
func available(cursor *simulation.Cursor, a action.Eval) bool {
	p := cursor.C.Player
	ch, ok := p.ByKey(a.Char)
	if !ok || a.Action == action.ActionSwap {
		return false
	}
	current := p.ActiveChar()
	plunge := a.Action == action.ActionHighPlunge || a.Action == action.ActionLowPlunge
	if plunge != (p.Airborne() != player.Grounded) {
		return false
	}
	if current != ch {
		if p.SwapCD > 0 || current.Sealed || p.Airborne() != player.Grounded || a.Action == action.ActionCharge {
			return false
		}
		if ok, _ := current.ActionReady(action.ActionSwap, nil); !ok {
			return false
		}
	}
	if ch.NextQueueItemIsValid(a.Char, a.Action, a.Param) != nil {
		return false
	}
	if a.Action == action.ActionDash && p.DashLockout && p.DashCDExpirationFrame > cursor.C.F {
		return false
	}
	if a.Action == action.ActionDash || a.Action == action.ActionCharge {
		if p.Stam < p.AbilStamCost(ch.Index(), a.Action, a.Param) {
			return false
		}
	}
	ready, _ := ch.ActionReady(a.Action, a.Param)
	return ready
}
