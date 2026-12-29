package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

const window = 91

type job struct {
	Team, Combo, Code, Order string
	N                        int
}
type record struct {
	job
	DPS, Ana, Damage, Personal, Seconds, Stacks, MinStam, MV, Time, WaitDPS, WaitAna, SD float64
	Wait                                                                                 int
	Error                                                                                string `json:",omitempty"`
}
type sample struct{ total, ana float64 }

var trace = flag.Bool("trace", false, "log the first iteration")
var tail = flag.Int("tail", 90, "maximum final wait in frames, 0..90")

func (r *record) simulate(template string) error {
	raw := strings.Replace(template, "#COMBO", r.Code, 1)
	if *tail > 0 {
		raw += fmt.Sprintf("\nwait(%d);", *tail)
	}
	file := ast.NewFile()
	cfg, prog, err := simulator.Parse(file, raw)
	if err != nil {
		return err
	}
	cfg.Settings.CollectStats = []string{""}
	var total [window]sample
	var hits int
	r.MinStam = 240
	for seed := 1; seed <= r.N; seed++ {
		settings := cfg.Copy()
		c, err := simulation.NewCore(int64(seed), false, settings)
		if err != nil {
			return err
		}
		e, err := eval.NewEvaluator(file, prog.Copy(), c)
		if err != nil {
			return err
		}
		sim, err := simulation.New(settings, e, c)
		if err != nil {
			return err
		}
		var recent [window]sample
		var personal float64
		var start, swaps, bursts, uses, special int
		log := *trace && seed == 1
		c.Events.Subscribe(event.OnActionExec, func(args ...any) {
			if args[0].(int) != 0 {
				return
			}
			a := args[1].(action.Action)
			if log && uses < 2 {
				fmt.Fprintln(os.Stderr, c.F, a, args[2])
			}
			if a == action.ActionSkill && args[2].(map[string]int)["hold"] == 1 {
				start = c.F
				uses++
			}
			if a == action.ActionBurst {
				bursts++
			}
			if a == action.ActionSwap && start > 0 {
				r.Time += float64(c.F - start)
				swaps++
				start = 0
			}
		}, "combo-actions")
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			a := args[1].(*info.AttackEvent).Info
			if a.ActorIndex != 0 || a.SourceIsSim {
				return
			}
			personal += args[2].(float64)
			if log && uses == 1 {
				fmt.Fprintln(os.Stderr, c.F, a.Abil, a.Mult)
			}
			if a.AttackTag != attacks.AttackTagDirectStellarConduct {
				return
			}
			if strings.HasPrefix(a.Abil, "Doom 3 (C6)") {
				special++
			}
			if uses <= 5 {
				r.MV += a.Mult
				hits++
				r.Stacks += float64(c.Player.ByIndex(0).Tags[reactable.PolestarFieldStacksKey])
			}
		}, "combo-damage")
		c.Events.Subscribe(event.OnTick, func(...any) {
			r.MinStam = min(r.MinStam, c.Player.Stam)
			recent[c.F%window] = sample{c.Combat.TotalDamage, personal}
		}, "combo-end")
		res, err := sim.Run()
		if err != nil {
			return err
		}
		if uses != 6 || bursts != 6 || swaps != 5 || special != 6*strings.Count(r.Code, ", skill,") {
			return fmt.Errorf("invalid cycle: holds=%d bursts=%d swaps=%d C6 hits=%d", uses, bursts, swaps, special)
		}
		end := res.Duration - *tail
		if recent[res.Duration%window].total != res.TotalDamage {
			return fmt.Errorf("unexpected simulation end")
		}
		for w := 0; w <= *tail; w++ {
			f := end + w
			s := recent[f%window]
			dps := s.total * 60 / float64(f)
			total[w].total += dps
			total[w].ana += s.ana * 60 / float64(f)
			if w == 0 {
				r.Damage += s.total
				r.Personal += s.ana
				r.Seconds += float64(f) / 60
				r.SD += dps * dps
			}
		}
	}
	n := float64(r.N)
	r.DPS = total[0].total / n
	r.Ana = total[0].ana / n
	r.Seconds /= n
	r.Damage /= n
	r.Personal /= n
	r.Time /= 5 * 60 * n
	r.MV /= 5 * n
	r.Stacks /= float64(hits)
	for w := 1; w <= *tail; w++ {
		if total[w].total > total[r.Wait].total {
			r.Wait = w
		}
	}
	r.WaitDPS = total[r.Wait].total / n
	r.WaitAna = total[r.Wait].ana / n
	r.SD = math.Sqrt(max(0, r.SD/n-r.DPS*r.DPS))
	return nil
}

func main() {
	jobs := flag.String("jobs", "", "JSON task file")
	workers := flag.Int("workers", min(10, runtime.GOMAXPROCS(0)), "parallel simulations")
	flag.Parse()
	if *tail < 0 || *tail >= window || *workers < 1 {
		panic("invalid options")
	}
	templates := map[string]string{}
	for _, name := range []string{"mitya", "yae"} {
		b, err := os.ReadFile("scripts/anastasya/" + name + ".gcsl")
		if err != nil {
			panic(err)
		}
		templates[name] = string(b)
	}
	b, err := os.ReadFile(*jobs)
	if err != nil {
		panic(err)
	}
	var list []job
	if err = json.Unmarshal(b, &list); err != nil {
		panic(err)
	}
	in := make(chan job)
	out := make(chan record)
	var wg sync.WaitGroup
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range in {
				r := record{job: j}
				if err := r.simulate(templates[j.Team]); err != nil {
					r.Error = err.Error()
				}
				out <- r
			}
		}()
	}
	go func() {
		for _, j := range list {
			in <- j
		}
		close(in)
		wg.Wait()
		close(out)
	}()
	encoder := json.NewEncoder(os.Stdout)
	t := time.Now()
	i, bad := 0, 0
	for r := range out {
		if r.Error != "" {
			bad++
		}
		if err := encoder.Encode(r); err != nil {
			panic(err)
		}
		i++
		if i%50 == 0 || i == len(list) {
			fmt.Fprintf(os.Stderr, "%d/%d, %d invalid, %.1fs\n", i, len(list), bad, time.Since(t).Seconds())
		}
	}
}
