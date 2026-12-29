package main

import (
	"os"
	"strings"
	"testing"
)

func TestFinalWait(t *testing.T) {
	old := *tail
	defer func() { *tail = old }()
	for _, team := range []string{"yae", "mitya"} {
		raw, err := os.ReadFile(team + ".gcsl")
		if err != nil {
			t.Fatal(err)
		}
		j := job{Team: team, N: 2, Code: "tsaritsa skill[hold=1], attack, burst, attack, dash, attack, dash, attack:3, skill, attack:3, skill[unseal=2], attack:3, skill[unseal=3], attack:3, skill[unseal=4], attack:3;"}
		run := func(template string, frames int) record {
			*tail = frames
			r := record{job: j}
			if err := r.simulate(template); err != nil {
				t.Fatal(err)
			}
			return r
		}
		simulated := run(string(raw), 90)
		direct := run(string(raw), 0)
		if simulated.DPS != direct.DPS || simulated.Ana != direct.Ana || simulated.MV != direct.MV || simulated.Seconds != direct.Seconds {
			t.Fatal(team, "baseline differs")
		}
		if simulated.Wait != 8 {
			t.Fatal(team, "unexpected wait", simulated.Wait)
		}
		waited := run(strings.TrimSpace(string(raw))+"\nwait(8);", 0)
		if waited.DPS != simulated.WaitDPS || waited.Ana != simulated.WaitAna {
			t.Fatal(team, "wait differs")
		}
	}
}
