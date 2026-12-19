package optimization

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"go.uber.org/zap"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

// RunSubstatOptim handles CLI file input and output.
func RunSubstatOptim(simopt simulator.Options, verbose bool, additionalOptions string) {
	cfg, err := simulator.ReadConfig(simopt.ConfigPath)
	if err != nil {
		log.Fatal(err)
	}
	logger := newLogger(verbose)
	output, err := optimizeSubstats(cfg, additionalOptions, logger, verbose, nil, func(line string) { fmt.Println(line) }, nil)
	if err != nil {
		log.Fatal(err)
	}
	if simopt.ResultSaveToPath != "" {
		if err := os.WriteFile(simopt.ResultSaveToPath, []byte(strings.TrimSpace(output)+"\n"), 0o644); err != nil {
			log.Fatal(err)
		}
		logger.Infof("Saved to the following location: %v", simopt.ResultSaveToPath)
	}
}

// OptimizeSubstats runs the CLI algorithm in memory. No file I/O or process exits.
func OptimizeSubstats(cfg, options string, progress func(string)) (string, error) {
	return OptimizeSubstatsWithRunner(cfg, options, progress, nil)
}

// OptimizeSubstatsWithRunner allows a browser to distribute independent samples.
func OptimizeSubstatsWithRunner(cfg, options string, progress func(string), runner optstats.BatchRunner) (string, error) {
	return optimizeSubstats(cfg, options, zap.NewNop().Sugar(), false, progress, nil, runner)
}

func optimizeSubstats(cfg, options string, logger *zap.SugaredLogger, verbose bool, progress, printLine func(string), runner optstats.BatchRunner) (string, error) {
	settings, err := parseOptimizerCfg(options, map[string]float64{
		"total_liquid_substats": 20,
		"indiv_liquid_cap":      10,
		"fixed_substats_count":  2,
		"fast":                  0,
		"auto_circlet":          0,
		"verbose":               0,
		"fine_tune":             1,
		"show_substat_scalars":  1,
	})
	if err != nil {
		return "", err
	}

	cfg = strings.ReplaceAll(cfg, "\r\n", "\n")
	clean, err := removeSubstatLines(cfg)
	if errors.Is(err, errInvalidStats) {
		return "", fmt.Errorf("%w: each character needs one main stat line starting with add stats hp=4780 (5★) or hp=3571 (4★)", err)
	}
	if err != nil {
		logger.Warn(err.Error())
	}
	file := ast.NewFile()
	simcfg, gcsl, err := simulator.Parse(file, clean)
	if err != nil {
		return "", err
	}
	if len(simcfg.Characters) == 0 || len(simcfg.Characters) != len(regexpLineMainstat.FindAllString(clean, -1)) {
		return "", errInvalidStats
	}
	if slot := int(settings["auto_circlet"]); slot > 0 {
		balanced, err := balanceCirclet(clean, simcfg, slot-1, int(settings["fixed_substats_count"]))
		if err != nil {
			return "", err
		}
		if balanced != clean {
			clean = balanced
			file = ast.NewFile()
			simcfg, gcsl, err = simulator.Parse(file, clean)
			if err != nil {
				return "", err
			}
		}
	}
	if runtime.GOARCH == "wasm" {
		// Parallelism in WASM comes from separate browser workers.
		simcfg.Settings.NumberOfWorkers = 1
	}
	if simcfg.Settings.NumberOfWorkers < 1 {
		return "", errors.New("the optimizer requires at least one worker")
	}
	optimizer := NewSubstatOptimizer(settings, logger, verbose)
	optimizer.runner = runner
	optimizer.progress = progress
	optimizer.printLine = printLine
	if err := optimizer.Run(file, clean, simulator.Options{}, simcfg, gcsl); err != nil {
		return "", err
	}
	return optimizer.PrettyPrint(clean, optimizer.details), nil
}
