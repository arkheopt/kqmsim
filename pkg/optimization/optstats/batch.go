package optstats

import (
	"errors"
	"math/rand"

	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

// Batch describes the only inputs that change between optimizer evaluations.
// Each browser worker parses the cleaned rotation once and reuses it.
type Batch struct {
	Stats             [][]float64
	Seed              int64
	Iterations        int
	IgnoreBurstEnergy bool
	Energy            bool
}

type BatchResult struct {
	DPS    []float64
	Energy []CustomEnergyStatsBuffer
}

type BatchRunner func(config string, batch Batch) ([]BatchResult, error)

func NewBatch(cfg *info.ActionList, seed int64, energy bool) Batch {
	b := Batch{Seed: seed, Iterations: cfg.Settings.Iterations, IgnoreBurstEnergy: cfg.Settings.IgnoreBurstEnergy, Energy: energy}
	for _, char := range cfg.Characters {
		b.Stats = append(b.Stats, char.Stats)
	}
	return b
}

// Run partitions the original random stream, so baseline and candidate use
// the same seeds regardless of the number of workers. Keep Seed in Go (int64).
func (b Batch) Run(file *ast.File, cfg *info.ActionList, actions ast.Node, index, workers int) (BatchResult, error) {
	var result BatchResult
	if index < 0 || index >= workers || b.Iterations < 1 || len(b.Stats) != len(cfg.Characters) {
		return result, errors.New("invalid optimizer batch")
	}
	cfg = cfg.Copy()
	cfg.Settings.IgnoreBurstEnergy = b.IgnoreBurstEnergy
	cfg.Settings.CollectStats = []string{""}
	for i := range cfg.Characters {
		cfg.Characters[i].Stats = b.Stats[i]
	}
	src := rand.NewSource(b.Seed)
	damage := NewDamageAggBuffer(cfg)
	for i := range b.Iterations {
		seed := src.Int63()
		if i%workers != index {
			continue
		}
		if b.Energy {
			job := JobCustomStats[CustomEnergyStatsBuffer]{file, cfg.Copy(), actions.Copy(), seed, OptimizerERStat}
			_, sample, err := job.run()
			if err != nil {
				return result, err
			}
			result.Energy = append(result.Energy, sample)
		} else {
			job := JobCustomStats[CustomDamageStatsBuffer]{file, cfg.Copy(), actions.Copy(), seed, OptimizerDmgStat}
			_, sample, err := job.run()
			if err != nil {
				return result, err
			}
			damage.Add(sample)
		}
	}
	result.DPS = damage.ExpectedDps
	return result, nil
}
