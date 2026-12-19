package simulation_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/simulator"
)

func TestAnastasyaHonorFrames(t *testing.T) {
	const setup = `anastasya char lvl=90/90 cons=0 talent=10,10,10;
anastasya add weapon="huntersbow" refine=1 lvl=1/20;
diona char lvl=90/90 cons=0 talent=10,10,10;
diona add weapon="huntersbow" refine=1 lvl=1/20;
yelan char lvl=90/90 cons=0 talent=10,10,10;
yelan add weapon="huntersbow" refine=1 lvl=1/20;
amber char lvl=90/90 cons=0 talent=10,10,10;
amber add weapon="huntersbow" refine=1 lvl=1/20;
active anastasya;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
options hitlag=false duration=15 iteration=1;
anastasya skill[hold=1], `
	for _, tc := range []struct {
		rotation    string
		transitions []int
		hits        map[string][]int
	}{
		{"burst, attack:8, skill[unseal=2], attack:3, skill[unseal=3], attack",
			[]int{53, 121, 21, 33, 25, 44, 79, 21, 33, 2, 38, 21, 33, 2, 50},
			map[string][]int{
				"Skill (Hold)": {48},
				"The Evernight Yields to Dawn (Stellar-Conduct)": {168},
				"Normal 0":                 {187, 389, 483, 589},
				"Normal 1":                 {203, 217, 405, 419, 499, 513},
				"Normal 2":                 {240, 442, 536},
				"Normal 3":                 {273, 287, 294},
				"Normal 4":                 {339, 349, 359},
				"Doom 1":                   {439, 445, 451, 457},
				"Doom 1 (Stellar-Conduct)": {469},
				"Doom 2 (Stellar-Conduct)": {561},
			}},
		{"attack:3, walk, attack, dash, attack:3, dash, attack", []int{54, 21, 33, 27, 0, 3, 16, 21, 33, 14, 16}, map[string][]int{"Normal 0": {67, 148, 167, 251}}},
		{"attack, burst, attack", []int{54, 4, 121}, map[string][]int{"Normal 0": {67, 192}}},
		{"attack:3, burst, attack", []int{54, 21, 33, 9, 121}, map[string][]int{"Normal 2": {120}}},
		{"attack:3; diona attack", []int{54, 21, 33, 4}, map[string][]int{"Normal 2": {120}}},
		{"attack:3, walk[f=8], attack", []int{54, 21, 33, 27, 8}, nil},
	} {
		t.Run(tc.rotation, func(t *testing.T) {
			sample, err := simulator.GenerateSampleWithSeed(setup+tc.rotation+";\nwait(140);", 42, simulator.Options{})
			if err != nil {
				t.Fatal(err)
			}
			var transitions []int
			hits := map[string][]int{}
			prev := 0
			for _, entry := range sample.Logs {
				fields := entry.Fields
				frame := int(fields["frame"].GetNumberValue())
				msg := fields["msg"].GetStringValue()
				switch fields["event"].GetStringValue() {
				case "action":
					if msg == "executed wait" || msg == "executed swap" || msg == "executed attack" && fields["char_index"].GetNumberValue() != 0 {
						continue
					}
					if !strings.HasPrefix(msg, "executed ") && !strings.HasPrefix(msg, "swapping ") {
						continue
					}
					if prev > 0 {
						transitions = append(transitions, frame-prev)
					}
					prev = frame
				case "damage":
					hits[msg] = append(hits[msg], frame)
				}
			}
			if !slices.Equal(transitions, tc.transitions) {
				t.Errorf("transitions %v, want %v", transitions, tc.transitions)
			}
			for name, want := range tc.hits {
				if !slices.Equal(hits[name], want) {
					t.Errorf("%s: hits %v, want %v", name, hits[name], want)
				}
			}
		})
	}
}
