package autocomplete

import (
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/event"
)

const team = `bennett char lvl=90/90 cons=6 talent=9,9,9;
bennett add weapon="alleyflash" refine=1 lvl=90/90;
xingqiu char lvl=90/90 cons=6 talent=9,9,9;
xingqiu add weapon="favoniussword" refine=1 lvl=90/90;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
active bennett;
`

func check(t *testing.T, s *Session, head, mode string) Result {
	t.Helper()
	r, err := s.Check(Request{Head: head, Candidates: []string{
		"bennett skill;", "bennett burst;", "bennett attack;", "xingqiu burst;",
		"bennett skill[hold=1];", "bennett skill:2;", "furina burst;", "bennett high_plunge;",
	}})
	if slices.Contains(r.Allowed, "bennett high_plunge;") {
		t.Fatal("grounded plunge")
	}
	if err != nil || r.Mode != mode {
		t.Fatalf("got %+v, err=%v; want %v", r, err, mode)
	}
	return r
}

func TestIncrementalBatch(t *testing.T) {
	var s Session
	r := check(t, &s, team, "reset")
	if !slices.Contains(r.Allowed, "bennett burst;") || !slices.Contains(r.Allowed, "bennett skill[hold=1];") || slices.Contains(r.Allowed, "furina burst;") || slices.Contains(r.Allowed, "bennett skill:2;") {
		t.Fatalf("%+v", r)
	}
	first := s.cursors[0].C
	failures := 0
	first.Events.Subscribe(event.OnActionFailed, func(...any) { failures++ }, "observe")
	head := team + "bennett skill;"
	r = check(t, &s, head, "advance")
	if slices.Contains(r.Allowed, "bennett skill;") || !slices.Contains(r.Allowed, "bennett attack;") {
		t.Fatal(r)
	}
	for range 10 {
		cached := check(t, &s, head, "cached")
		if cached.Frame != r.Frame || !slices.Equal(cached.Allowed, r.Allowed) || first != s.cursors[0].C || failures != 0 {
			t.Fatal("query changed combat state")
		}
	}
	combo := team + "bennett skill, burst;"
	check(t, &s, combo, "advance")
	after := combo + " wait(1100);"
	r = check(t, &s, after, "advance")
	if first != s.cursors[0].C || slices.Contains(r.Allowed, "bennett burst;") || !slices.Contains(r.Allowed, "xingqiu burst;") {
		t.Fatal(r)
	}
	fresh := check(t, &Session{}, after, "reset")
	if fresh.Frame != r.Frame || !slices.Equal(fresh.Allowed, r.Allowed) {
		t.Fatalf("replay %+v incremental %+v", fresh, r)
	}
	check(t, &s, team, "reset")
	if first == s.cursors[0].C {
		t.Fatal("prefix deletion reused stale state")
	}
}

func TestSeparateEnergyAndCooldown(t *testing.T) {
	var s Session
	head := "energy once interval=150 amount=60;\n" + team + "bennett burst; wait(300);"
	r := check(t, &s, head, "reset")
	ch := s.cursors[0].C.Player.ActiveChar()
	if ch.Energy != ch.EnergyMax || slices.Contains(r.Allowed, "bennett burst;") {
		t.Fatal(r, ch.Energy)
	}
	r = check(t, &s, head+" wait(900);", "advance")
	if !slices.Contains(r.Allowed, "bennett burst;") {
		t.Fatal(r)
	}
}
func TestBlockAndInvalidation(t *testing.T) {
	var s Session
	head := team + "for let i=0; i<2; i=i+1 { bennett skill;"
	check(t, &s, head, "reset")
	check(t, &s, head+" bennett attack:2;", "advance")
	if _, err := s.Check(Request{Head: "broken!"}); err == nil || len(s.cursors) != 0 {
		t.Fatal("stale session")
	}
	check(t, &s, team, "reset")
}
