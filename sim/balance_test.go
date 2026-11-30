package sim

import "testing"

// balanceRun plays the human walking slow circles near the origin with idle bots for the given number of seconds and reports what happened to it.
type balanceStats struct {
	alive      bool
	hp         float64
	minHP      float64
	power      int
	weapons    int
	pickups    int
	kills      int
	nearby     float64
	spawned    int
	maxPickGap float64
	pvpDamage  float64
	kinds      [NumPickupKinds]int
	levelUps   int
	mobDamage  float64
}

// fighter plays like a casual human: grab a nearby pickup, otherwise walk into the nearest monster so the orbit sweeps it, keep away from crowds when hurt, otherwise roam in a slow circle.
type fighter struct {
	mons []MonsterState
	pks  []PickupState
}

func (f *fighter) input(w *World, id PlayerID) PlayerInput {
	v := w.View()
	p, ok := v.Player(id)
	if !ok || !p.Alive {
		return PlayerInput{Player: id}
	}
	// Test bots keep out of the human's way; hunting is the bot package's decision.
	if hid, ok := v.Human(); ok && p.Bot {
		if h, ok := v.Player(hid); ok && h.Alive && p.Pos.DistSq(h.Pos) < 350*350 {
			dir := p.Pos.Sub(h.Pos).Normalize()
			return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
		}
	}
	f.pks = v.PickupsNear(p.Pos, 260, f.pks[:0])
	best, target := 1e18, Vec{}
	for _, pk := range f.pks {
		if d := p.Pos.DistSq(pk.Pos); pk.Ready && d < best {
			best, target = d, pk.Pos
		}
	}
	f.mons = v.MonstersNear(p.Pos, 420, f.mons[:0])
	crowd := 0
	var away Vec
	for _, m := range f.mons {
		if p.Pos.DistSq(m.Pos) < 70*70 {
			crowd++
		}
		away = away.Add(p.Pos.Sub(m.Pos).Normalize())
	}
	if (p.HP < 0.5*p.MaxHP || crowd >= 3) && len(f.mons) > 0 {
		if best < 1e18 && best < 120*120 {
			away = away.Add(target.Sub(p.Pos).Normalize())
		}
		dir := away.Normalize()
		return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
	}
	if best == 1e18 {
		for _, m := range f.mons {
			if d := p.Pos.DistSq(m.Pos); d < best {
				best, target = d, m.Pos
			}
		}
		if best < 1e18 && best < 30*30 {
			return PlayerInput{Player: id}
		}
	}
	if best == 1e18 {
		return circleInput(id, w.Tick(), 1500)
	}
	dir := target.Sub(p.Pos).Normalize()
	return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
}

func balanceRun(t *testing.T, seed uint64, seconds int, hp float64) balanceStats {
	d := DefaultData()
	if hp > 0 {
		d.Player.MaxHP = hp
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, seed, true)
	h := w.AddPlayer(HumanSpec("me"))
	st := balanceStats{minHP: d.Player.MaxHP}
	last := int64(0)
	var f fighter
	var in []PlayerInput
	for n := 0; n < seconds*d.World.TickRate; n++ {
		// Bots play like the human here; the real bot brain lives in package bot.
		in = in[:0]
		for i := 0; i < w.View().PlayerCount(); i++ {
			in = append(in, f.input(w, w.View().PlayerAt(i).ID))
		}
		w.Step(in)
		for _, e := range w.Events() {
			switch {
			case e.Kind == EventPickup && e.Source == h:
				st.pickups++
				st.kinds[e.Pickup]++
				st.maxPickGap = max(st.maxPickGap, float64(w.Tick()-last)/float64(d.World.TickRate))
				last = w.Tick()
			case (e.Kind == EventLevelUp || e.Kind == EventNewWeapon) && e.Source == h:
				st.levelUps++
			case e.Kind == EventSpawn && e.Target.Kind == RefMonster:
				st.spawned++
			case e.Kind == EventHit && e.Target == PlayerRef(h) && e.Source != 0:
				st.pvpDamage += e.Amount
			case e.Kind == EventHit && e.Target == PlayerRef(h):
				st.mobDamage += e.Amount
			}
		}
		p, _ := w.View().Player(h)
		st.minHP = min(st.minHP, p.HP)
		if last := seconds * d.World.TickRate; n >= last-60*d.World.TickRate && n%30 == 0 {
			st.nearby += float64(len(w.View().MonstersNear(p.Pos, 600, nil))) / float64(2*min(60, seconds))
		}
		if w.Over() {
			break
		}
	}
	p, _ := w.View().Player(h)
	st.alive, st.hp, st.power, st.weapons, st.kills = p.Alive, p.HP, p.Power, p.NumWeapons, p.Kills
	return st
}

func TestBalanceFirstMinuteIsEasy(t *testing.T) {
	const seeds = 6
	var monster, pickups, power float64
	for seed := uint64(1); seed <= seeds; seed++ {
		st := balanceRun(t, seed, 60, 0)
		t.Logf("seed %d after 1 min: %+v", seed, st)
		if !st.alive || st.minHP < 25 {
			t.Fatalf("seed %d: the first minute is too hard: %+v", seed, st)
		}
		monster += st.mobDamage / seeds
		pickups += float64(st.pickups) / seeds
		power += float64(st.power) / seeds
	}
	t.Logf("first minute on average: %.1f monster damage, %.1f pickups, power %.1f", monster, pickups, power)
	// This fighter walks into monsters on purpose, so it takes some contact damage; an easy start keeps that well below one life.
	if monster > 75 {
		t.Fatalf("monsters deal %.1f damage in the first minute on average, want an easy start", monster)
	}
	// Weapons grow from the first minute, but slowly enough that there is still room to grow at minute ten (maximum power is five kinds at level 8).
	if pickups < 4 || power < 3 {
		t.Fatalf("weapons grow too slowly: %.1f pickups and power %.1f after a minute", pickups, power)
	}
	if power > 8 {
		t.Fatalf("weapons grow too fast: power %.1f after a minute", power)
	}
}

func TestBalanceBusyByMinuteFive(t *testing.T) {
	if testing.Short() {
		t.Skip("five minutes")
	}
	// One run is chaotic: a last-bit change anywhere (such as a game-layer update) sends it down another path, so judge the crowd over several seeds. Monsters spawned outside the camera all chase now, so a strong human kills most of them on arrival; about two dozen within 600 units is a crowd on a 420-unit-high screen.
	const seeds = 4
	total := 0.0
	for seed := uint64(1); seed <= seeds; seed++ {
		st := balanceRun(t, seed, 5*60, 1e6)
		t.Logf("seed %d after 5 min: %+v", seed, st)
		if st.nearby < 15 {
			t.Fatalf("seed %d: only %.1f monsters around the human on average in minute 5", seed, st.nearby)
		}
		if st.spawned < 400 || st.kills < 150 {
			t.Fatalf("seed %d: not busy: %+v", seed, st)
		}
		total += st.nearby
	}
	if mean := total / seeds; mean < 20 {
		t.Fatalf("only %.1f monsters around the human on average in minute 5 over %d seeds", mean, seeds)
	}
}
