package optimization

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

const sampleConfig = `sucrose char lvl=90/90 cons=6 talent=9,9,9;
sucrose add weapon="sacfragments" refine=3 lvl=90/90;
sucrose add set="viridescentvenerer" count=4;
sucrose add stats hp=4780 atk=311 em=187 em=187 em=187; #main
sucrose add stats cr=0.1;
options swap_delay=12 iteration=1;
active sucrose;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
sucrose burst, skill, attack;
`

func TestOptimizeSubstats(t *testing.T) {
	var progress []string
	input := strings.ReplaceAll(sampleConfig, "\n", "\r\n")
	output, err := OptimizeSubstats(input, "", func(stage string) { progress = append(progress, stage) })
	if err != nil {
		t.Fatal(err)
	}
	if len(progress) < 3 || !strings.Contains(output, "*") || strings.Contains(output, "cr=0.1;") {
		t.Fatalf("missing progress or incorrect replacement: %v\n%s", progress, output)
	}
	again, err := OptimizeSubstats(output, "total_liquid_substats=15;indiv_liquid_cap=8;fixed_substats_count=1;fine_tune=0;show_substat_scalars=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(again, "*") || strings.Count(again, "sucrose add stats") != 2 {
		t.Fatalf("unexpected substat lines:\n%s", again)
	}
	before, _ := removeSubstatLines(sampleConfig)
	after, _ := removeSubstatLines(again)
	if before != after {
		t.Fatalf("main stats or rotation changed:\n%s", again)
	}
	if _, _, err := simulator.Parse(ast.NewFile(), again); err != nil {
		t.Fatal(err)
	}
}

func TestOptimizeSubstatsInvalidInput(t *testing.T) {
	missing := strings.Replace(sampleConfig, "hp=4780", "hp=1", 1)
	if _, err := OptimizeSubstats(missing, "", nil); !errors.Is(err, errInvalidStats) {
		t.Fatalf("expected invalid main stats, got %v", err)
	}
	if _, err := OptimizeSubstats(sampleConfig, "unknown=3", nil); err == nil {
		t.Fatal("unknown option accepted")
	}
}

// Uneven partitioning must preserve each sample, including shared seeds for
// paired DPS comparisons. Use a randomized weapon and a seed above 2^53.
func TestOptimizerBatchPartition(t *testing.T) {
	file := ast.NewFile()
	cfg, actions, err := simulator.Parse(file, strings.Replace(sampleConfig, "sacfragments", "widsith", 1))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Settings.Iterations = 11
	cfg.Settings.IgnoreBurstEnergy = true
	for _, energy := range []bool{true, false} {
		b := optstats.NewBatch(cfg, 1734392176912199177, energy)
		whole, err := b.Run(file, cfg, actions, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		const workers = 3
		for index := range workers {
			part, err := b.Run(file, cfg, actions, index, workers)
			if err != nil {
				t.Fatal(err)
			}
			var expected optstats.BatchResult
			for i := index; i < b.Iterations; i += workers {
				if energy {
					expected.Energy = append(expected.Energy, whole.Energy[i])
				} else {
					expected.DPS = append(expected.DPS, whole.DPS[i])
				}
			}
			if !reflect.DeepEqual(part, expected) {
				t.Fatalf("worker %d (energy=%v) differs from single-worker samples", index, energy)
			}
		}
	}
}

func TestFastOptimizer(t *testing.T) {
	file := ast.NewFile()
	clean, _ := removeSubstatLines(sampleConfig)
	cfg, actions, err := simulator.Parse(file, clean)
	if err != nil {
		t.Fatal(err)
	}
	var energy, damage int
	runner := func(input string, b optstats.Batch) ([]optstats.BatchResult, error) {
		if input != clean {
			t.Fatal("batch input includes old substats")
		}
		if b.Energy {
			energy = b.Iterations
		} else if b.IgnoreBurstEnergy {
			damage = b.Iterations
		}
		parts := make([]optstats.BatchResult, 3)
		for i := range parts {
			part, err := b.Run(file, cfg, actions, i, len(parts))
			if err != nil {
				return nil, err
			}
			parts[i] = part
		}
		return parts, nil
	}
	result, err := OptimizeSubstatsWithRunner(sampleConfig, "fast=1", nil, runner)
	if err != nil {
		t.Fatal(err)
	}
	if energy != 70 || damage != 5 || strings.Count(result, "sucrose add stats") != 2 {
		t.Fatalf("unexpected samples (%d, %d) or result: %s", energy, damage, result)
	}
}
