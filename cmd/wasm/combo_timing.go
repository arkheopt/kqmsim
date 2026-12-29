//go:build !codeanalysis && js && wasm

package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func init() {
	js.Global().Set("comboTiming", js.FuncOf(comboTiming))
}

func comboTiming(_ js.Value, args []js.Value) (out any) {
	defer func() {
		if r := recover(); r != nil {
			out = errorRecover(r)
		}
	}()
	before, block, after := args[0].String(), args[1].String(), args[2].String()
	file := ast.NewFile()
	cfg, tree, err := simulator.Parse(file, before+block+after)
	if err != nil {
		return marshal(err)
	}
	c, err := simulation.NewCore(42, false, cfg)
	if err != nil {
		return marshal(err)
	}
	e, err := eval.NewEvaluator(file, tree, c)
	if err != nil {
		return marshal(err)
	}
	s, err := simulation.New(cfg, e, c)
	if err != nil {
		return marshal(err)
	}

	var loop *ast.BlockStmt
	type timing struct {
		Block    int `json:"block"`
		Rotation int `json:"rotation"`
		Count    int `json:"count"`
	}
	var result, current timing
	var elapsed int
	var measuring, seen, inLoop bool
	e.TraceStatement = func(n ast.Node) func() {
		start := c.F
		if n == tree {
			return func() {
				if seen && result.Count == 0 {
					result.Count, result.Rotation = 1, c.F-start
				}
			}
		}
		if measuring {
			return nil
		}
		if loop == nil {
			switch v := n.(type) {
			case *ast.ForStmt:
				loop = v.Body
			case *ast.WhileStmt:
				loop = v.WhileBlock
			}
			if loop != nil {
				current, inLoop = timing{}, false
				return func() { loop = nil }
			}
		}
		if n == loop {
			elapsed = 0
			return func() {
				current.Count++
				current.Rotation += c.F - start
				current.Block += elapsed
				if inLoop {
					result = current
				}
			}
		}
		pos := int(n.Position())
		if call, ok := n.(*ast.CallExpr); ok {
			pos = int(call.Fun.Position())
		}
		if pos < len(before) || pos >= len(before)+len(block) {
			return nil
		}
		measuring = true
		return func() {
			measuring = false
			if loop != nil {
				elapsed += c.F - start
				inLoop = true
			} else {
				seen = true
				result.Block += c.F - start
			}
		}
	}
	_, err = s.Run()
	if err != nil {
		return marshal(err)
	}
	if result.Count == 0 {
		return marshal(errors.New("No complete rotation for this selection."))
	}
	b, _ := json.Marshal(result)
	return string(b)
}
