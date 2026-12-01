package sim

import "testing"

// dashStarts counts the EventDash of player id in the last Step.
func dashStarts(w *World, id PlayerID) int {
	return countEvents(w, EventDash, func(e Event) bool { return e.Source == id })
}

func TestDashMovesItsDistance(t *testing.T) {
	d := quietData(t)
	dash, _ := d.DashTicks()
	if want := int(d.Player.Dash.Seconds * float64(d.World.TickRate)); dash != want {
		t.Fatalf("a dash lasts %d steps, want %d", dash, want)
	}
	for _, dir := range []Vec{{1, 0}, {0, -1}, {0.6, 0.8}} {
		w := newWorld(t, d, 1, false)
		p := addAt(t, w, Vec{}, false)
		start := p.Pos
		w.Step([]PlayerInput{{Player: p.ID, Input: Input{MoveX: dir.X, MoveY: dir.Y, Dash: true}}})
		if dashStarts(w, p.ID) != 1 {
			t.Fatal("no EventDash")
		}
		steps(w, dash-1, PlayerInput{Player: p.ID, Input: Input{MoveX: dir.X, MoveY: dir.Y}})
		if p.DashTicks != 0 {
			t.Fatalf("still dashing after %d steps: %d left", dash, p.DashTicks)
		}
		moved := p.Pos.Sub(start)
		if !near(moved.Len(), d.Player.Dash.Distance, 1e-6) || !near(moved.Normalize().Dot(dir), 1, 1e-9) {
			t.Fatalf("dash along %v moved %v (%.6f units), want %.0f along it", dir, moved, moved.Len(), d.Player.Dash.Distance)
		}
		// It hands over to walking: a step or two of friction and the player walks on at its speed.
		steps(w, 3, PlayerInput{Player: p.ID, Input: Input{MoveX: dir.X, MoveY: dir.Y}})
		if !near(p.Vel.Len(), d.Player.Speed, 1e-6) {
			t.Fatalf("walking at %.2f after the dash, want %.0f", p.Vel.Len(), d.Player.Speed)
		}
	}
}

func TestDashStartsFastAndEasesOut(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	dash, _ := d.DashTicks()
	in := PlayerInput{Player: p.ID, Input: Input{MoveX: 1, Dash: true}}
	last := 0.0
	for i := range dash {
		w.Step([]PlayerInput{in})
		in.Input.Dash = false
		v := p.Vel.Len()
		if i > 0 && v >= last {
			t.Fatalf("step %d: speed %.1f did not ease out from %.1f", i, v, last)
		}
		if i == 0 && v < 3*d.Player.Speed {
			t.Fatalf("the dash starts at %.1f, less than three times the walking speed", v)
		}
		last = v
	}
	if last < d.Player.Speed || last > 1.25*d.Player.Speed {
		t.Fatalf("the dash ends at %.1f, want about the walking speed %.0f", last, d.Player.Speed)
	}
}

func TestDashWhileStandingGoesTheWayThePlayerFaces(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	steps(w, 20, PlayerInput{Player: p.ID, Input: Input{MoveX: -1}})
	steps(w, 30)
	if p.Vel.LenSq() != 0 {
		t.Fatalf("still moving: %v", p.Vel)
	}
	start := p.Pos
	w.Step([]PlayerInput{{Player: p.ID, Input: Input{Dash: true}}})
	dash, _ := d.DashTicks()
	steps(w, dash-1)
	moved := p.Pos.Sub(start)
	if !near(moved.X, -d.Player.Dash.Distance, 1e-6) || moved.Y != 0 {
		t.Fatalf("a standing dash after walking left moved %v", moved)
	}

	// A player that never moved faces down, the way it was added.
	q := addAt(t, w, Vec{X: 500}, false)
	start = q.Pos
	w.Step([]PlayerInput{{Player: q.ID, Input: Input{Dash: true}}})
	steps(w, dash-1)
	if moved := q.Pos.Sub(start); moved.X != 0 || !near(moved.Y, d.Player.Dash.Distance, 1e-6) {
		t.Fatalf("a first dash standing still moved %v, want straight down", moved)
	}
}

func TestDashCooldown(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	dash, cooldown := d.DashTicks()
	if want := int(d.Player.Dash.Cooldown*float64(d.World.TickRate) + 0.5); cooldown != want {
		t.Fatalf("cooldown %d steps, want %d", cooldown, want)
	}
	// Holding the dash fires it again the step the cooldown ends, and never before.
	hold := PlayerInput{Player: p.ID, Input: Input{MoveX: 1, Dash: true}}
	var starts []int
	for i := range 3*(dash+cooldown) + 1 {
		w.Step([]PlayerInput{hold})
		if dashStarts(w, p.ID) > 0 {
			starts = append(starts, i)
		}
		if p.DashTicks > 0 && p.DashCooldown <= cooldown {
			t.Fatalf("step %d: dashing with %d steps of cooldown left, which counts the dash too", i, p.DashCooldown)
		}
	}
	want := []int{0, dash + cooldown, 2 * (dash + cooldown), 3 * (dash + cooldown)}
	if len(starts) != len(want) {
		t.Fatalf("dashes started at steps %v, want %v", starts, want)
	}
	for i := range want {
		if starts[i] != want[i] {
			t.Fatalf("dashes started at steps %v, want %v", starts, want)
		}
	}
}

func TestDashOverridesKnockbackAndDeadPlayersDoNotDash(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	w.Step([]PlayerInput{{Player: p.ID, Input: Input{MoveX: 1, Dash: true}}})
	// A blow from the side during the dash does not bend it.
	p.Vel = p.Vel.Add(Vec{0, 400})
	y := p.Pos.Y
	w.Step([]PlayerInput{{Player: p.ID, Input: Input{MoveX: 1}}})
	if p.Pos.Y != y {
		t.Fatalf("knockback bent the dash: y %v -> %v", y, p.Pos.Y)
	}

	q := addAt(t, w, Vec{X: 800}, false)
	q.Alive, q.HP = false, 0
	before := q.Pos
	w.Step([]PlayerInput{{Player: q.ID, Input: Input{MoveX: 1, Dash: true}}})
	if dashStarts(w, q.ID) != 0 || q.Pos != before {
		t.Fatal("a dead player dashed")
	}
}

func TestDashKeepsTheWorldDeterministic(t *testing.T) {
	d := DefaultData()
	run := func() uint64 {
		w := newWorld(t, d, 5, true)
		w.AddPlayer(HumanSpec("me"))
		var buf []PlayerInput
		for range 40 * d.World.TickRate {
			buf = scripted(w, buf)
			w.Step(buf)
		}
		return w.Checksum()
	}
	a, b := run(), run()
	if a != b {
		t.Fatalf("checksums %x and %x differ", a, b)
	}
	// The dashes the script presses take part in the checksum: the same run without them ends elsewhere.
	w := newWorld(t, d, 5, true)
	w.AddPlayer(HumanSpec("me"))
	var buf []PlayerInput
	dashes := 0
	for range 40 * d.World.TickRate {
		buf = scripted(w, buf)
		for i := range buf {
			buf[i].Input.Dash = false
		}
		w.Step(buf)
		dashes += countEvents(w, EventDash, nil)
	}
	if dashes != 0 {
		t.Fatalf("%d dashes without a press", dashes)
	}
	if w.Checksum() == a {
		t.Fatal("the dashes left no trace in the checksum")
	}
}
