package sim

import (
	"math"
	"testing"
)

// hazardData is quietData with the default sigils (or none when sigils is false) and the default linger pressure from startSeconds on (or none when linger is false).
func hazardData(t *testing.T, sigils, linger bool) *Data {
	t.Helper()
	d := quietData(t)
	def := DefaultData()
	if sigils {
		d.Hazards.Sigils = def.Hazards.Sigils
	}
	if linger {
		d.Hazards.Linger = def.Hazards.Linger
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

// TestSigilVolleysFollowTheCurve stands a human and two bots still through a whole run and checks the bombardment: no sigil before the curve's first step, then a volley every interval of the step in force with its count of sigils, for the human and for each bot alike; the first sigil of each volley lands on its still player and bursts on it; and none falls once the run's length has passed.
func TestSigilVolleysFollowTheCurve(t *testing.T) {
	d := hazardData(t, true, false)
	sg := d.Hazards.Sigils
	w := newWorld(t, d, 3, false)
	h := addAt(t, w, Vec{}, false)
	bots := []*player{addAt(t, w, Vec{2000, 0}, true), addAt(t, w, Vec{-2000, 600}, true)}
	ids := []PlayerID{h.ID, bots[0].ID, bots[1].ID}
	for _, id := range ids {
		p := w.playerByID(id)
		p.NumWeapons = 0
		invulnerable(p)
	}
	w.collectItems()
	rate := float64(d.World.TickRate)
	end := w.RunTicks() + int64(10*rate)
	// volleys[p][i] counts the volleys that fell for player p during the curve's step i, sigils[p][i] their sigils.
	volleys := map[PlayerID][]int{}
	sigils := map[PlayerID][]int{}
	for _, id := range ids {
		volleys[id] = make([]int, len(sg.Curve))
		sigils[id] = make([]int, len(sg.Curve))
	}
	lastVolley := map[PlayerID]int64{}
	bursts, hits := 0, 0
	for w.Tick() < end {
		w.Step(nil)
		now := w.Seconds()
		for _, e := range w.Events() {
			switch e.Kind {
			case EventSigil:
				if now < sg.Curve[0].At || w.Tick() >= w.RunTicks() {
					t.Fatalf("a sigil fell at %.2f s, outside the bombardment", now)
				}
				step := 0
				for i, s := range sg.Curve {
					if now >= s.At {
						step = i
					}
				}
				id := PlayerID(e.Target.ID)
				sigils[id][step]++
				if lastVolley[id] != w.Tick() {
					lastVolley[id] = w.Tick()
					volleys[id][step]++
					p := w.playerByID(id)
					if e.Pos != p.Pos {
						t.Fatalf("the first sigil of a volley for still player %d fell at %v, it stands at %v", id, e.Pos, p.Pos)
					}
				}
			case EventBurst:
				bursts++
			case EventHit:
				if e.Target.Kind == RefPlayer && e.Source == 0 && e.Attacker == 0 {
					hits++
				}
			}
		}
	}
	if first := int64(math.Round(sg.Curve[0].At * rate)); w.Tick() < first {
		t.Fatal("setup: the run ended before the bombardment")
	}
	for i, s := range sg.Curve {
		until := w.data.Run.LengthSeconds
		if i+1 < len(sg.Curve) {
			until = sg.Curve[i+1].At
		}
		want := (until - s.At) / s.Interval
		for _, id := range ids {
			got := volleys[id][i]
			if math.Abs(float64(got)-want) > 1.5 {
				t.Errorf("player %d: %d volleys from %.0f s to %.0f s, want about %.1f (every %.0f s)", id, got, s.At, until, want, s.Interval)
			}
			if sigils[id][i] != got*s.Count {
				t.Errorf("player %d: %d sigils in %d volleys from %.0f s, want %d each", id, sigils[id][i], got, s.At, s.Count)
			}
		}
	}
	if hits < bursts/3 {
		t.Fatalf("%d sigils burst but only %d hit the still players they fell on", bursts, hits)
	}
}

// TestSigilMissesAMovingPlayer checks that the sigil a volley drops on a player is a dodge, not a sure hit: a player walking at full speed has left its circle before it bursts, while one standing still takes every burst. Only the sigil on the player falls here.
func TestSigilMissesAMovingPlayer(t *testing.T) {
	d := hazardData(t, true, false)
	for i := range d.Hazards.Sigils.Curve {
		d.Hazards.Sigils.Curve[i].Count = 1
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	run := func(move bool) (volleys, hits int) {
		w := newWorld(t, d, 4, false)
		h := addAt(t, w, Vec{}, false)
		h.NumWeapons = 0
		invulnerable(h)
		w.collectItems()
		for w.Tick() < w.RunTicks() {
			var in []PlayerInput
			if move {
				in = []PlayerInput{circleInput(h.ID, w.Tick(), 3000)}
			}
			w.Step(in)
			volleys += countEvents(w, EventSigil, nil)
			hits += countEvents(w, EventHit, func(e Event) bool { return e.Source == 0 && e.Attacker == 0 })
		}
		return volleys, hits
	}
	if v, hit := run(false); v == 0 || hit < v-1 {
		t.Fatalf("standing still: %d of %d sigils hit", hit, v)
	}
	if v, hit := run(true); v == 0 || hit != 0 {
		t.Fatalf("walking at full speed: %d of %d sigils hit", hit, v)
	}
}

// TestSigilsHurtWhoeverTheyCatch checks that a burst hurts every player in its circle, the one it fell for or not, through guard but without the student-against-student damage scale, and never a monster.
func TestSigilsHurtWhoeverTheyCatch(t *testing.T) {
	d := hazardData(t, false, false)
	w := newWorld(t, d, 1, false)
	a := addAt(t, w, Vec{}, false)
	b := addAt(t, w, Vec{40, 0}, true)
	c := addAt(t, w, Vec{300, 0}, true)
	b.Passives[PassiveGuard] = 3
	for _, p := range []*player{a, b, c} {
		p.NumWeapons = 0
	}
	w.collectItems()
	m := spawnAt(t, w, "blob", Vec{-50, 0})
	mHP := m.HP
	w.hazards = append(w.hazards, HazardState{Pos: Vec{}, Radius: 70, Start: 0, Tick: 1, Target: a.ID, Damage: 20})
	w.Step(nil)
	if got := a.MaxHP - a.HP; !near(got, 20, 1e-9) {
		t.Fatalf("the player it fell for took %v, want 20", got)
	}
	if got, want := b.MaxHP-b.HP, 20*(1-d.PassiveTotal(PassiveGuard, 3)); !near(got, want, 1e-9) {
		t.Fatalf("a guarded bot beside it took %v, want %v", got, want)
	}
	if c.HP != c.MaxHP {
		t.Fatalf("a bot out of the circle took %v", c.MaxHP-c.HP)
	}
	if m := monsterByID(w, m.ID); m == nil || m.HP != mHP {
		t.Fatal("the burst hurt a monster")
	}
	if len(w.hazards) != 0 {
		t.Fatal("the sigil stayed after bursting")
	}
}

// lingerData is hazardData with the linger pressure from the run's start, its hunters too.
func lingerData(t *testing.T) *Data {
	t.Helper()
	d := hazardData(t, false, true)
	d.Hazards.Linger.StartSeconds, d.Hazards.Linger.HunterStartSeconds = 0, 0
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

// TestLingerGrowsWhileTheHeroStays checks the linger fraction: nothing during the grace, then rising to 1 at fullSeconds for a hero who stands still, the same for one stepping to and fro inside the radius, full for one walking round a wide loop, and draining for one who walks off, until it builds again where that one stops.
func TestLingerGrowsWhileTheHeroStays(t *testing.T) {
	d := lingerData(t)
	l := d.Hazards.Linger
	rate := d.World.TickRate
	type sample struct{ at, f float64 }
	run := func(input func(id PlayerID, tick int64) PlayerInput, seconds float64) (*World, []sample) {
		w := newWorld(t, d, 2, false)
		h := addAt(t, w, Vec{}, false)
		h.NumWeapons = 0
		invulnerable(h)
		w.collectItems()
		var out []sample
		for n := 1; n <= int(seconds*float64(rate)); n++ {
			w.Step([]PlayerInput{input(h.ID, w.Tick())})
			if n%(rate/4) == 0 {
				out = append(out, sample{w.Seconds(), w.Linger()})
			}
		}
		return w, out
	}
	still := func(id PlayerID, _ int64) PlayerInput { return PlayerInput{Player: id} }
	// shuffle steps to and fro along a line about 100 units long, turning every second.
	shuffle := func(id PlayerID, tick int64) PlayerInput {
		dir := 1.0
		if (tick/int64(rate))%2 == 1 {
			dir = -1
		}
		return PlayerInput{Player: id, Input: Input{MoveX: dir}}
	}
	for name, in := range map[string]func(PlayerID, int64) PlayerInput{"still": still, "shuffling": shuffle} {
		_, s := run(in, l.FullSeconds+2)
		for _, x := range s {
			want := clamp((x.at-l.GraceSeconds)/(l.FullSeconds-l.GraceSeconds), 0, 1)
			if !near(x.f, want, 0.05) {
				t.Fatalf("%s: linger %.3f at %.2f s, want %.3f", name, x.f, x.at, want)
			}
		}
	}
	// Walking round a loop wider than the anchor's reach, 12 s at full speed (about 500 units across), is lingering too once the trail has come round: full a lap and fullSeconds in.
	loop := func(id PlayerID, tick int64) PlayerInput { return circleInput(id, tick, float64(12*rate)) }
	if _, s := run(loop, 12+l.FullSeconds+3); s[len(s)-1].f < 1 {
		t.Fatalf("looping: linger %.3f after %.0f s, want 1", s[len(s)-1].f, s[len(s)-1].at)
	}
	// Walking off after lingering in full drains it; standing still again where it stopped builds it from nothing after the grace.
	walk := func(id PlayerID, tick int64) PlayerInput {
		if tick < int64((l.FullSeconds+2)*float64(rate)) || tick > int64((l.FullSeconds+14)*float64(rate)) {
			return PlayerInput{Player: id}
		}
		return PlayerInput{Player: id, Input: Input{MoveX: 1}}
	}
	w, s := run(walk, l.FullSeconds+14+l.GraceSeconds+6)
	drained := false
	for _, x := range s {
		if x.at > l.FullSeconds+4 && x.at < l.FullSeconds+14 && x.f == 0 {
			drained = true
		}
	}
	if !drained {
		t.Fatalf("walking off never drained the linger: %v", s)
	}
	if h := w.humanPlayer(); h.Pos.X < 1000 {
		t.Fatalf("setup: the hero walked only to %v", h.Pos)
	}
	if last := s[len(s)-1]; last.f <= 0 {
		t.Fatalf("standing still at the new place never built the linger again: %v", s)
	}
}

// TestLingerAngersTheSwarm checks what the linger does: the monsters spawned for the human come tougher by its fraction, the bursts hurt the human more, and hunters come once it has been full for hunterAfter seconds, every hunterEvery seconds, elites that the orbit barely moves and that drop no elite chest.
func TestLingerAngersTheSwarm(t *testing.T) {
	d := lingerData(t)
	l := d.Hazards.Linger
	rate := float64(d.World.TickRate)
	w := newWorld(t, d, 6, false)
	h := addAt(t, w, Vec{}, false)
	h.NumWeapons = 0
	invulnerable(h)
	w.collectItems()
	blob, _ := d.MonsterKindByID("blob")
	if !w.spawnMonster(blob, Vec{300, 0}, rankNormal, h.ID) {
		t.Fatal("world full")
	}
	calm := w.monsters[len(w.monsters)-1]
	var hunters []int64
	full := int64(-1)
	for w.Tick() < int64((l.FullSeconds+l.HunterAfter+2.5*l.HunterEvery)*rate) {
		w.Step(nil)
		if full < 0 && w.Linger() >= 1 {
			full = w.Tick()
		}
		for _, e := range w.Events() {
			if e.Kind == EventSpawn && e.Target.Kind == RefMonster && MonsterID(e.Target.ID) != calm.ID {
				m := monsterByID(w, MonsterID(e.Target.ID))
				if !m.Elite || !m.hunter || m.Owner != h.ID || m.Kind != d.c.hunterKind {
					t.Fatalf("a monster spawned that is not a hunter: %+v", m.MonsterState)
				}
				md := d.Monster(m.Kind)
				if want := md.Mass * d.Events.Elite.SizeScale * l.HunterMassScale; !near(m.mass, want, 1e-9) {
					t.Fatalf("hunter mass %v, want %v", m.mass, want)
				}
				hunters = append(hunters, w.Tick())
			}
		}
	}
	if full < 0 || w.Linger() != 1 {
		t.Fatal("the linger never filled")
	}
	every := int64(math.Round(l.HunterEvery * rate))
	want := []int64{full + int64(math.Round(l.HunterAfter*rate)) - 1}
	want = append(want, want[0]+every, want[0]+2*every)
	if len(hunters) != len(want) {
		t.Fatalf("hunters came at ticks %v, want %v (full at %d)", hunters, want, full)
	}
	for i := range want {
		if hunters[i] != want[i] {
			t.Fatalf("hunters came at ticks %v, want %v (full at %d)", hunters, want, full)
		}
	}
	// Linger in full: a monster spawned for the human now is tougher by the linger's scales.
	if !w.spawnMonster(blob, Vec{300, 0}, rankNormal, h.ID) {
		t.Fatal("world full")
	}
	angry := w.monsters[len(w.monsters)-1]
	grow := func(per float64, tick int64) float64 { return 1 + per*float64(tick)/(60*rate) }
	if got, want := angry.MaxHP/calm.MaxHP, (1+l.HPScale)*grow(d.Spawning.HPPerMinute, w.Tick())/grow(d.Spawning.HPPerMinute, calm.SpawnTick); !near(got, want, 1e-9) {
		t.Fatalf("lingering, a blob has %v times the health, want %v", got, want)
	}
	if got, want := angry.Damage/calm.Damage, (1+l.DamageScale)*grow(d.Spawning.DamagePerMinute, w.Tick())/grow(d.Spawning.DamagePerMinute, calm.SpawnTick); !near(got, want, 1e-9) {
		t.Fatalf("lingering, a blob deals %v times the damage, want %v", got, want)
	}
	// A hunter drops its monster's loot but no elite chest.
	for i := range w.monsters {
		if m := &w.monsters[i]; m.alive && m.hunter {
			before := 0
			for _, p := range w.pickups {
				if p.Kind == PickupBox {
					before++
				}
			}
			w.killMonster(i, nil)
			after := 0
			for _, p := range w.pickups {
				if p.Kind == PickupBox {
					after++
				}
			}
			if after != before {
				t.Fatalf("a hunter dropped %d chests", after-before)
			}
			break
		}
	} // A burst hurts the lingering human 1 + sigilDamageScale times as much.
	// The monsters go first, so only the burst hurts.
	for i := range w.monsters {
		w.monsters[i].alive = false
	}
	w.compact()
	hp := h.HP
	w.hazards = append(w.hazards, HazardState{Pos: h.Pos, Radius: 70, Start: w.Tick(), Tick: w.Tick() + 1, Target: h.ID, Damage: 10})
	w.Step(nil)
	if got := hp - h.HP; !near(got, 10*(1+l.SigilDamageScale), 1e-6) {
		t.Fatalf("a burst of 10 hurt the lingering human %v", got)
	}
}

// TestLingerGrowsWithEvolutions checks that each weapon the human holds evolved adds the linger's evolved scales to the health and damage of the monsters spawned for a lingering human and to the sigils' scale, and brings the hunters sooner, while a human with none evolved meets the base scales.
func TestLingerGrowsWithEvolutions(t *testing.T) {
	d := lingerData(t)
	l := d.Hazards.Linger
	rate := float64(d.World.TickRate)
	w := newWorld(t, d, 6, false)
	h := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: MaxLevel}, WeaponState{Kind: WeaponBubble, Level: MaxLevel}, WeaponState{Kind: WeaponZap, Level: 3})
	invulnerable(h)
	blob, _ := d.MonsterKindByID("blob")
	w.linger.frac = 1
	spawn := func() monster {
		if !w.spawnMonster(blob, Vec{400, 0}, rankNormal, h.ID) {
			t.Fatal("world full")
		}
		return w.monsters[len(w.monsters)-1]
	}
	if ls := w.lingerScales(h); ls != (lingerScale{l.HPScale, l.DamageScale, l.SigilDamageScale, int64(math.Round(l.HunterEvery * rate))}) {
		t.Fatalf("no weapon evolved: %+v, want the base scales", ls)
	}
	calm := spawn()
	h.Weapons[0].Evolved, h.Weapons[1].Evolved = true, true
	ls := w.lingerScales(h)
	wantLS := lingerScale{
		hp:          l.HPScale + 2*l.EvolvedHPScale,
		damage:      l.DamageScale + 2*l.EvolvedDamageScale,
		sigil:       l.SigilDamageScale + 2*l.EvolvedSigilDamageScale,
		hunterEvery: int64(math.Round(l.HunterEvery * rate / (1 + 2*l.EvolvedHunterRate))),
	}
	if !near(ls.hp, wantLS.hp, 1e-9) || !near(ls.damage, wantLS.damage, 1e-9) || !near(ls.sigil, wantLS.sigil, 1e-9) || ls.hunterEvery != wantLS.hunterEvery {
		t.Fatalf("two weapons evolved: %+v, want %+v", ls, wantLS)
	}
	if l.EvolvedHPScale <= 0 || l.EvolvedDamageScale <= 0 || l.EvolvedSigilDamageScale <= 0 || l.EvolvedHunterRate <= 0 {
		t.Fatalf("the evolutions add nothing to the linger: %+v", l)
	}
	angry := spawn()
	if got, want := angry.MaxHP/calm.MaxHP, (1+wantLS.hp)/(1+l.HPScale); !near(got, want, 1e-9) {
		t.Fatalf("with two evolutions a blob has %v times the health, want %v", got, want)
	}
	if got, want := angry.Damage/calm.Damage, (1+wantLS.damage)/(1+l.DamageScale); !near(got, want, 1e-9) {
		t.Fatalf("with two evolutions a blob deals %v times the damage, want %v", got, want)
	}
}

// TestClimaxGrowsWithEvolutions checks that the climax's scales rise by their evolved additions for each weapon the human holds evolved, and are the base scales for a human with none evolved and in a world without a human.
func TestClimaxGrowsWithEvolutions(t *testing.T) {
	d := DefaultData()
	cl := d.Spawning.Climax
	if cl.EvolvedHPScale <= 0 || cl.EvolvedDamageScale <= 0 {
		t.Fatalf("the evolutions add nothing to the climax: %+v", cl)
	}
	w := newWorld(t, d, 2, false)
	if got := w.climaxScale(cl.HPScale, cl.EvolvedHPScale); got != cl.HPScale {
		t.Fatalf("no human: climax health scale %v, want %v", got, cl.HPScale)
	}
	h := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: MaxLevel}, WeaponState{Kind: WeaponLolly, Level: MaxLevel})
	if got := w.climaxScale(cl.DamageScale, cl.EvolvedDamageScale); got != cl.DamageScale {
		t.Fatalf("nothing evolved: climax damage scale %v, want %v", got, cl.DamageScale)
	}
	h.Weapons[0].Evolved, h.Weapons[1].Evolved = true, true
	if got, want := w.climaxScale(cl.HPScale, cl.EvolvedHPScale), cl.HPScale+2*cl.EvolvedHPScale; !near(got, want, 1e-12) {
		t.Fatalf("two evolved: climax health scale %v, want %v", got, want)
	}
	if got, want := w.climaxScale(cl.DamageScale, cl.EvolvedDamageScale), cl.DamageScale+2*cl.EvolvedDamageScale; !near(got, want, 1e-12) {
		t.Fatalf("two evolved: climax damage scale %v, want %v", got, want)
	}
}

// TestClimaxAndTimelineScales checks the timeline's scales: a boss's hpScale, an elite's massScale, and the climax, which raises the live cap's ceiling and toughens what spawns after it, the swarm of the inner tiers up to its minTier, their elites up to its eliteMinTier and their bosses not at all.
func TestClimaxAndTimelineScales(t *testing.T) {
	d := eventData(t,
		TimedEvent{At: 3, Kind: EventBoss, Monster: "phantom", HPScale: 2},
		TimedEvent{At: 4, Kind: EventElite, Monster: "shroom", Count: 1, MassScale: 3},
		TimedEvent{At: 5, Kind: EventClimax},
	)
	d.Spawning.CapStart, d.Spawning.CapMax, d.Spawning.CapPerMinute = 10, 10, 600
	d.Spawning.Climax.CapMax = 20
	d.Spawning.Climax.HPScale, d.Spawning.Climax.DamageScale, d.Spawning.Climax.MinTier, d.Spawning.Climax.EliteMinTier = 1.5, 1.4, 2, 1
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, 8, false)
	h := addAt(t, w, Vec{}, false)
	h.NumWeapons = 0
	invulnerable(h)
	w.collectItems()
	phantom, _ := d.MonsterKindByID("phantom")
	shroom, _ := d.MonsterKindByID("shroom")
	blob, _ := d.MonsterKindByID("blob")
	climaxed := false
	for w.Tick() < 6*int64(d.World.TickRate) {
		w.Step(nil)
		if w.LiveCap() != 10 && !w.Climax() || w.Climax() && w.LiveCap() != 20 {
			t.Fatalf("live cap %d at %.2f s, climax %v", w.LiveCap(), w.Seconds(), w.Climax())
		}
		for _, e := range w.Events() {
			switch {
			case e.Kind == EventClimaxBegin:
				climaxed = true
			case e.Kind == EventSpawn && e.Monster == phantom:
				m := monsterByID(w, MonsterID(e.Target.ID))
				if want := d.Monster(phantom).HP * 2 * (1 + d.Spawning.HPPerMinute*w.minutes()); !near(m.MaxHP, want, 1e-6) {
					t.Fatalf("boss health %v, want %v", m.MaxHP, want)
				}
			case e.Kind == EventSpawn && e.Monster == shroom:
				m := monsterByID(w, MonsterID(e.Target.ID))
				if want := d.Monster(shroom).Mass * d.Events.Elite.SizeScale * 3; !near(m.mass, want, 1e-9) {
					t.Fatalf("elite mass %v, want %v", m.mass, want)
				}
			}
		}
	}
	if !climaxed || !w.Climax() {
		t.Fatal("the climax never began")
	}
	// In the climax a blob it brings (the human's swarm, the timeline's, a hunter) in the first tier is as tough as one in minTier, an elite one as one in eliteMinTier and a boss one as one in its own tier, and one further out keeps its own tier's toughness; all on top take the climax's scales times the chapter's, and keep the tier they stand in. A blob the climax does not bring (a split, a landmark's, a far bot's local spawn) keeps its own tier and takes no climax scale.
	for _, c := range []struct {
		pos      Vec
		r        rank
		tier, as int
		climax   bool
	}{{Vec{400, 0}, rankNormal, 0, 2, true}, {Vec{400, 0}, rankElite, 0, 1, true}, {Vec{400, 0}, rankBoss, 0, 0, true}, {Vec{d.World.TierDistance*2 + 100, 0}, rankNormal, 2, 2, true}, {Vec{400, 0}, rankNormal, 0, 0, false}, {Vec{400, 0}, rankElite, 0, 0, false}} {
		if !w.spawnScaled(blob, c.pos, c.r, 0, 1, 1, c.climax) {
			t.Fatal("world full")
		}
		m := w.monsters[len(w.monsters)-1]
		td := &d.Chapters[0].Tiers[c.as]
		el := &d.Events.Elite
		hpRank, dmgRank := 1.0, 1.0
		if c.r == rankElite {
			hpRank, dmgRank = el.HPScale, el.DamageScale
		}
		if c.climax {
			hpRank *= d.Spawning.Climax.HPScale * d.Chapters[0].Climax.HPScale
			dmgRank *= d.Spawning.Climax.DamageScale * d.Chapters[0].Climax.DamageScale
		}
		if m.Tier != c.tier {
			t.Errorf("a blob of rank %d spawned in tier %d is in tier %d", c.r, c.tier, m.Tier)
		}
		if want := d.Monster(blob).HP * td.HPScale * hpRank * (1 + d.Spawning.HPPerMinute*w.minutes()); !near(m.MaxHP, want, 1e-6) {
			t.Errorf("a blob of rank %d spawned in the climax in tier %d (brought by it: %v) has %v health, want %v", c.r, c.tier, c.climax, m.MaxHP, want)
		}
		if want := d.Monster(blob).Damage * td.DamageScale * dmgRank * (1 + d.Spawning.DamagePerMinute*w.minutes()); !near(m.Damage, want, 1e-6) {
			t.Errorf("a blob of rank %d spawned in the climax in tier %d (brought by it: %v) deals %v, want %v", c.r, c.tier, c.climax, m.Damage, want)
		}
	}
}

// TestSigilAheadCatchesAStraightWalker checks the sigil a volley drops ahead of a player, where its velocity takes it in leadSeconds: a player walking straight on at full speed is past the one on it but inside the one ahead when they burst, so it is hit by every volley, while one that turns aside on seeing the sigils, as the fighter of the balance runs does, is hit by none. Only the sigils on the player and ahead of it fall here.
func TestSigilAheadCatchesAStraightWalker(t *testing.T) {
	d := hazardData(t, true, false)
	for i := range d.Hazards.Sigils.Curve {
		d.Hazards.Sigils.Curve[i].Count = 2
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	run := func(turn bool) (volleys, hits int) {
		w := newWorld(t, d, 4, false)
		h := addAt(t, w, Vec{}, false)
		h.NumWeapons = 0
		invulnerable(h)
		w.collectItems()
		var f fighter
		for w.Tick() < w.RunTicks() {
			in := PlayerInput{Player: h.ID, Input: Input{MoveX: 1}}
			if p, _ := w.View().Player(h.ID); turn {
				if dir, ok := f.dodge(w.View(), p); ok {
					in.Input = Input{MoveX: dir.X, MoveY: dir.Y}
				}
			}
			w.Step([]PlayerInput{in})
			volleys += countEvents(w, EventSigil, nil)
			hits += countEvents(w, EventHit, func(e Event) bool { return e.Source == 0 && e.Attacker == 0 })
		}
		return volleys / 2, hits
	}
	if v, hit := run(false); v == 0 || hit < v-1 || hit > v {
		t.Fatalf("walking straight on: %d hits in %d volleys, want one a volley, from the sigil ahead", hit, v)
	}
	if v, hit := run(true); v == 0 || hit != 0 {
		t.Fatalf("turning aside: %d hits in %d volleys, want none", hit, v)
	}
}

// TestSigilStorageHoldsEveryVolley lets volleys fall faster than their sigils burst, every quarter second while each lies 1.2 s, on the human and eight bots, and checks that the world's storage, sized from the curve, holds them all: every volley lands its full count, and the storage never grows.
func TestSigilStorageHoldsEveryVolley(t *testing.T) {
	d := hazardData(t, true, false)
	d.Hazards.Sigils.StartSeconds = 0
	d.Hazards.Sigils.Curve = []SigilStep{{At: 0, Interval: 0.25, Count: MaxVolley}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, 4, false)
	ps := []*player{addAt(t, w, Vec{}, false)}
	for i := range 8 {
		ps = append(ps, addAt(t, w, Vec{float64(i+1) * 900, 0}, true))
	}
	for _, p := range ps {
		p.NumWeapons = 0
		invulnerable(p)
	}
	w.collectItems()
	capacity := cap(w.hazards)
	most := 0
	for range 5 * d.World.TickRate {
		w.Step(nil)
		landed := map[PlayerID]int{}
		for _, e := range w.Events() {
			if e.Kind == EventSigil {
				landed[PlayerID(e.Target.ID)]++
			}
		}
		for id, n := range landed {
			if n != MaxVolley {
				t.Fatalf("a volley for player %d landed %d sigils at %.2f s, want %d", id, n, w.Seconds(), MaxVolley)
			}
		}
		most = max(most, len(w.hazards))
	}
	if cap(w.hazards) != capacity {
		t.Fatalf("the sigils' storage grew from %d to %d", capacity, cap(w.hazards))
	}
	// Five volleys of each of the nine players lie at once.
	if want := 9 * MaxVolley * 5; most < want {
		t.Fatalf("at most %d sigils lay at once, want %d: the volleys did not overlap", most, want)
	}
}

// TestSigilFallNamesTheSigil lets a sigil burst on a player too weak to take it and checks that the fall records the sigil as what felled it.
func TestSigilFallNamesTheSigil(t *testing.T) {
	d := hazardData(t, true, false)
	w := newWorld(t, d, 6, false)
	h := addAt(t, w, Vec{}, false)
	h.NumWeapons = 0
	h.HP = 1
	w.collectItems()
	w.hazards = append(w.hazards, HazardState{Pos: h.Pos, Radius: d.Hazards.Sigils.Radius, Start: w.tick, Tick: w.tick + 1, Target: h.ID, Damage: 10})
	steps(w, 3)
	if p, _ := w.View().Player(h.ID); p.Alive || p.KilledBy != (Killer{Kind: RefSigil}) {
		t.Fatalf("after the burst the player is alive %v, felled by %+v; want felled by a sigil", p.Alive, p.KilledBy)
	}
}
