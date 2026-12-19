package optimization

import (
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func TestBalanceCirclet(t *testing.T) {
	for _, tc := range []struct{ name, weapon, sets, main, want string }{
		{"rate weapon", "lostprayertothesacredwinds", "viridescentvenerer", "cr=0.311", "cd=0.622"},
		{"damage weapon", "thewidsith", "viridescentvenerer", "cd=0.622", "cr=0.311"},
		{"four pieces", "sacfragments", "marechausseehunter", "cr=0.311", "cd=0.622"},
		{"two pieces", "sacfragments", "marechausseehunter", "cd=0.622", "cr=0.311"},
		{"four star", "lostprayertothesacredwinds", "viridescentvenerer", "cr=0.232", "cd=0.464"},
		{"non crit", "sacfragments", "viridescentvenerer", "em=187", "em=187"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := strings.NewReplacer("sacfragments", tc.weapon, "viridescentvenerer", tc.sets, "em=187; #main", tc.main+"; #main", "sucrose add stats cr=0.1;", "").Replace(sampleConfig)
			if tc.name == "two pieces" {
				cfg = strings.Replace(cfg, "count=4;", `count=2;
sucrose add set="obsidiancodex" count=2;`, 1)
			}
			sim, _, err := simulator.Parse(ast.NewFile(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			got, err := balanceCirclet(cfg, sim, 0, 2)
			if err != nil {
				t.Fatal(err)
			}
			if got != strings.Replace(cfg, tc.main, tc.want, 1) {
				t.Fatalf("expected %s in %s", tc.want, got)
			}
		})
	}
}

func TestAutoCircletOnlySelected(t *testing.T) {
	cfg := `bennett char lvl=90/90 cons=1 talent=9,9,9;
bennett add weapon="favoniussword" refine=1 lvl=90/90;
bennett add stats hp=4780 atk=311 er=0.518 pyro%=0.466 cd=0.622;
` + strings.Replace(sampleConfig, "em=187; #main", "cd=0.622; #main", 1)
	for _, tc := range []struct{ option, want string }{
		{"", "cd=0.622; #main"},
		{";auto_circlet=2", "cr=0.311; #main"},
	} {
		got, err := OptimizeSubstats(cfg, "fast=1;fine_tune=0;total_liquid_substats=2"+tc.option, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, tc.want) || !strings.Contains(got, "pyro%=0.466 cd=0.622;") {
			t.Fatal(got)
		}
	}
}
