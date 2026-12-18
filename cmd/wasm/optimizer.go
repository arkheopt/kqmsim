//go:build !codeanalysis && js && wasm

package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

// optimizeParallel(config, options, progress, workers, dispatch, finish).
// Return to JS before waiting for messages from the other browser workers.
func optimizeParallel(_ js.Value, args []js.Value) any {
	workers, dispatch, finish := args[3].Int(), args[4], args[5]
	go func() {
		var local batchSimulator
		runner := func(clean string, batch optstats.Batch) ([]optstats.BatchResult, error) {
			encoded, err := json.Marshal(batch)
			if err != nil {
				return nil, err
			}
			replies := make(chan js.Value, 1)
			done := js.FuncOf(func(_ js.Value, args []js.Value) any {
				replies <- args[0]
				return nil
			})
			defer done.Release()
			// Send the config once. Forward the batch as an opaque string to
			// avoid losing precision in the 64-bit simulation seed.
			if local.file != nil {
				clean = ""
			}
			dispatch.Invoke(clean, string(encoded), done)
			first, err := local.run(clean, batch, 0, workers)
			// Drain the callback even on a local error before releasing it.
			reply := <-replies
			if err != nil {
				return nil, err
			}
			results := make([]optstats.BatchResult, workers)
			results[0] = first
			if reply.Type() == js.TypeString {
				return nil, errors.New(reply.String())
			}
			if reply.Length() != workers-1 {
				return nil, errors.New("incomplete optimizer batch")
			}
			for i := 1; i < workers; i++ {
				if err := json.Unmarshal([]byte(reply.Index(i-1).String()), &results[i]); err != nil {
					return nil, err
				}
			}
			return results, nil
		}
		finish.Invoke(runOptimizer(args, runner))
	}()
	return nil
}

type batchSimulator struct {
	file    *ast.File
	config  *info.ActionList
	actions ast.Node
}

func (s *batchSimulator) run(clean string, batch optstats.Batch, index, workers int) (optstats.BatchResult, error) {
	if clean != "" {
		s.file = ast.NewFile()
		var err error
		s.config, s.actions, err = simulator.Parse(s.file, clean)
		if err != nil {
			return optstats.BatchResult{}, err
		}
	}
	if s.config == nil {
		return optstats.BatchResult{}, errors.New("missing optimizer configuration")
	}
	return batch.Run(s.file, s.config, s.actions, index, workers)
}

// Each helper is a dedicated WASM instance, discarded when optimization ends.
var helper batchSimulator

func optimizerBatch(_ js.Value, args []js.Value) (out any) {
	defer func() {
		if r := recover(); r != nil {
			out = errorRecover(r)
		}
	}()
	var batch optstats.Batch
	if err := json.Unmarshal([]byte(args[1].String()), &batch); err != nil {
		return marshal(err)
	}
	result, err := helper.run(args[0].String(), batch, args[2].Int(), args[3].Int())
	if err != nil {
		return marshal(err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		return marshal(err)
	}
	return string(data)
}
