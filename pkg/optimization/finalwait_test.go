package optimization

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

func TestOptimizeFinalWait(t *testing.T) {
	const team = `tsaritsa char lvl=90/90 cons=0 talent=10,10,10;
tsaritsa add weapon="jadevista" refine=1 lvl=90/90;
active tsaritsa;
`
	const target = "target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;\n"
	const n3 = "tsaritsa skill[hold=1], attack:3;"
	const amber = `amber char lvl=1/20 cons=0 talent=1,1,1;
amber add weapon="huntersbow" refine=1 lvl=1/20;
`
	for _, tc := range []struct{ name, input, extra string }{
		{"last hit", target + n3, "\nwait(8);"},
		{"outside loop", target + "for let i = 0; i < 1; i = i + 1 { " + n3 + " } # end", "\nwait(8);"},
		{"no pending damage", target + "tsaritsa skill[hold=1];", ""},
		{"late hit costs more DPS than it adds", amber + target + n3 + " amber attack;", ""},
		{"manual wait", target + n3 + " wait(1); # deliberate", ""},
		{"fixed duration", "target lvl=100 resist=0.1;\noptions duration=10;\n" + n3, ""},
		{"target dies", "target lvl=100 resist=0.1 hp=1;\n" + n3, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := team + tc.input
			cfg, program, err := simulator.Parse(ast.NewFile(), input)
			if err != nil {
				t.Fatal(err)
			}
			got, err := OptimizeFinalWait(input, cfg, program)
			if err != nil {
				t.Fatal(err)
			}
			if got != input+tc.extra {
				t.Fatalf("unexpected config: %q", got)
			}
			if _, _, err := simulator.Parse(ast.NewFile(), got); err != nil {
				t.Fatal(err)
			}
		})
	}
}
