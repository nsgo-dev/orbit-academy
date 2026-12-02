package sim

import (
	"math"
	"slices"
	"testing"
)

func TestSincosMatchesMath(t *testing.T) {
	for x := -20.0; x <= 20; x += 0.0137 {
		s, c := sincos(x)
		if !near(s, math.Sin(x), 1e-10) || !near(c, math.Cos(x), 1e-10) {
			t.Fatalf("sincos(%v) = %v, %v; want %v, %v", x, s, c, math.Sin(x), math.Cos(x))
		}
	}
}

func TestWeaponOrbitPositions(t *testing.T) {
	d := quietData(t)
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		for _, level := range []int{1, 4, MaxLevel} {
			w := newWorld(t, d, 1, false)
			owner := Vec{100, -50}
			p := addAt(t, w, owner, false, WeaponState{Kind: k, Level: level})
			lv := d.Level(k, level)
			phase0 := p.rt[0].phase
			w.Step(nil)
			v := w.View()
			if v.ItemCount() != lv.Count {
				t.Fatalf("%s L%d: %d items, want %d", k, level, v.ItemCount(), lv.Count)
			}
			wantPhase := wrapAngle(phase0 + lv.Speed/float64(d.World.TickRate))
			if !near(p.rt[0].phase, wantPhase, 1e-9) {
				t.Fatalf("%s L%d: phase %v, want %v", k, level, p.rt[0].phase, wantPhase)
			}
			r := orbitRadius(lv, &p.rt[0])
			for i := 0; i < v.ItemCount(); i++ {
				it := v.ItemAt(i)
				if it.Owner != p.ID || it.Kind != k || it.Index != i || it.Radius != lv.Size {
					t.Fatalf("%s L%d: item %d = %+v", k, level, i, it)
				}
				off := it.Pos.Sub(p.Pos)
				if !near(off.Len(), r, 1e-6) {
					t.Fatalf("%s L%d: item %d at distance %v, want %v", k, level, i, off.Len(), r)
				}
				if lv.Pulse > 0 && (r < lv.Radius-lv.Pulse-eps || r > lv.Radius+lv.Pulse+eps) {
					t.Fatalf("%s: pulsing radius %v outside its band", k, r)
				}
				want := p.rt[0].phase + float64(i)*twoPi/float64(lv.Count)
				s, c := sincos(want)
				if !near(off.X, c*r, 1e-6) || !near(off.Y, s*r, 1e-6) {
					t.Fatalf("%s L%d: item %d not evenly spaced", k, level, i)
				}
			}
		}
	}
}

func TestYoyoRadiusPulses(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponYoyo, Level: 1})
	lv := d.Level(WeaponYoyo, 1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := 0; i < 3*d.World.TickRate; i++ {
		w.Step(nil)
		r := w.View().ItemAt(0).Pos.Sub(p.Pos).Len()
		lo, hi = math.Min(lo, r), math.Max(hi, r)
	}
	if hi-lo < 1.8*lv.Pulse {
		t.Fatalf("yoyo radius swept [%v, %v], want a band of about %v", lo, hi, 2*lv.Pulse)
	}
}

// pinned keeps a monster on top of item 0 of player p's slot 0 and returns the ticks of the hits it took from p.
func pinnedHits(t *testing.T, w *World, p *player, m MonsterID, ticks int) []int64 {
	var hits []int64
	for i := 0; i < ticks; i++ {
		if mm := monsterByID(w, m); mm != nil {
			mm.Pos, mm.Vel = p.rt[0].pos[0], Vec{}
			mm.HP = 1e9
		}
		w.rebuildMonsterHash()
		w.Step(nil)
		if countEvents(w, EventHit, func(e Event) bool { return e.Target == MonsterRef(m) && e.Source == p.ID }) > 0 {
			hits = append(hits, w.Tick())
		}
	}
	return hits
}

func TestHitCooldownPerItemAndTarget(t *testing.T) {
	d := quietData(t)
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		w := newWorld(t, d, 1, false)
		p := addAt(t, w, Vec{}, false, WeaponState{Kind: k, Level: 1})
		p.Pos = Vec{}
		m := spawnAt(t, w, "blob", Vec{900, 900}).ID
		hits := pinnedHits(t, w, p, m, 2*d.World.TickRate)
		if len(hits) < 3 {
			t.Fatalf("%s: %d hits in 2 s", k, len(hits))
		}
		cd := int64(math.Round(d.Combat.HitCooldown * float64(d.World.TickRate)))
		for i := 1; i < len(hits); i++ {
			gap := hits[i] - hits[i-1]
			if k != WeaponZap && d.Level(k, 1).Count == 1 && gap != cd {
				t.Fatalf("%s: hits %d ticks apart, want %d", k, gap, cd)
			}
			if gap <= 0 {
				t.Fatalf("%s: two hits in one tick from one item", k)
			}
		}
	}
}

func TestPvPDamageAndNoSelfHit(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	a := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponLolly, Level: 1})
	bID := addAt(t, w, Vec{500, 500}, true).ID
	b := w.playerByID(bID)
	b.NumWeapons = 0
	w.collectItems()
	lv := d.Level(WeaponLolly, 1)
	// Put b where a's hammer will be after the next step.
	off, _ := itemOffset(wrapAngle(a.rt[0].phase+lv.Speed/float64(d.World.TickRate)), 0, 1, lv.Radius)
	b.Pos = off
	w.rebuildPlayerHash()
	aHP := a.HP
	w.Step(nil)
	b = w.playerByID(bID)
	a = w.playerByID(a.ID)
	want := 100 - lv.Damage*d.Combat.PvPDamageScale
	if !near(b.HP, want, 1e-9) {
		t.Fatalf("b HP %v, want %v", b.HP, want)
	}
	if a.HP != aHP {
		t.Fatal("attacker took damage")
	}
	if countEvents(w, EventHit, func(e Event) bool { return e.Source == a.ID && e.Target == PlayerRef(bID) && e.Heavy }) != 1 {
		t.Fatal("no heavy hit event")
	}
	if b.Vel.Len() == 0 {
		t.Fatal("no knockback")
	}

	// Own items never hit their owner, even when the orbit overlaps the body.
	d2 := quietData(t)
	d2.Weapons[WeaponStar].Levels[0].Radius = 4
	if err := d2.Validate(); err != nil {
		t.Fatal(err)
	}
	w2 := newWorld(t, d2, 1, false)
	solo := addAt(t, w2, Vec{}, false)
	steps(w2, 60)
	if solo.HP != d2.Player.MaxHP {
		t.Fatalf("player hit itself: HP %v", solo.HP)
	}
}

func TestPvPInvulnerableAfterSpawn(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	a := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponLolly, Level: 1})
	bID := w.AddPlayer(PlayerSpec{Name: "b", Bot: true, Pos: Vec{64, 0}})
	w.playerByID(bID).NumWeapons = 0
	steps(w, 60)
	if b := w.playerByID(bID); b.HP != d.Player.MaxHP {
		t.Fatalf("invulnerable player took damage: %v", b.HP)
	}
	_ = a
}

func TestClashBouncesBothPlayers(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	a := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponLolly, Level: 1}, WeaponState{Kind: WeaponStar, Level: 1})
	// Far enough apart that only the two lollies, each at its orbit radius, meet halfway.
	bID := addAt(t, w, Vec{2 * d.Level(WeaponLolly, 1).Radius, 0}, true, WeaponState{Kind: WeaponLolly, Level: 1}, WeaponState{Kind: WeaponYoyo, Level: 1}).ID
	a = w.playerByID(a.ID)
	b := w.playerByID(bID)
	a.rt[0].phase = 0
	b.rt[0].phase = math.Pi
	a.InvulnTicks, b.InvulnTicks = 0, 0
	w.Step(nil)
	a, b = w.playerByID(a.ID), w.playerByID(bID)
	if countEvents(w, EventClash, func(e Event) bool { return e.Source == a.ID && e.Other == bID }) != 1 {
		t.Fatalf("no clash event: %+v", w.Events())
	}
	ct := int(math.Round(d.Combat.ClashReverseSeconds * float64(d.World.TickRate)))
	// Every weapon of both players reverses, not only the two that touched.
	for _, p := range []*player{a, b} {
		for s := 0; s < p.NumWeapons; s++ {
			if p.Weapons[s].ReverseTicks != ct {
				t.Fatalf("player %d weapon %v: reverse ticks %d; want %d", p.ID, p.Weapons[s].Kind, p.Weapons[s].ReverseTicks, ct)
			}
		}
	}
	if a.Vel.X >= 0 || b.Vel.X <= 0 {
		t.Fatalf("owners not knocked apart: %v %v", a.Vel, b.Vel)
	}
	before := a.rt[0].phase
	w.Step(nil)
	a = w.playerByID(a.ID)
	if a.rt[0].phase >= before {
		t.Fatalf("weapon did not reverse: %v -> %v", before, a.rt[0].phase)
	}
	if countEvents(w, EventClash, nil) != 0 {
		t.Fatal("clashed again while reversed")
	}
}

// meetingStars sets up two players whose stars, at levels la and lb, meet halfway between them on the next step: their first items face each other at their orbit radius.
func meetingStars(t *testing.T, la, lb int) (*Data, *World, PlayerID, PlayerID) {
	t.Helper()
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	a := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: la})
	gap := d.Level(WeaponStar, la).Radius + d.Level(WeaponStar, lb).Radius
	b := addAt(t, w, Vec{gap, 0}, true, WeaponState{Kind: WeaponStar, Level: lb})
	a.rt[0].phase = 0
	b.rt[0].phase = math.Pi
	return d, w, a.ID, b.ID
}

func TestHigherLevelShattersTheLowerItem(t *testing.T) {
	d, w, aID, bID := meetingStars(t, 3, 1)
	w.Step(nil)
	a, b := w.playerByID(aID), w.playerByID(bID)
	if n := countEvents(w, EventShatter, func(e Event) bool {
		return e.Source == aID && e.Other == bID && e.Weapon == WeaponStar && e.Level == 3 && e.OtherWeapon == WeaponStar && e.OtherLevel == 1
	}); n != 1 {
		t.Fatalf("%d shatter events; want 1: %+v", n, w.Events())
	}
	if countEvents(w, EventClash, nil) != 0 {
		t.Fatal("a shatter also bounced")
	}
	regrow := int(math.Round(d.Combat.ShatterRegrowSeconds * float64(d.World.TickRate)))
	if b.rt[0].broken[0] != regrow || b.rt[0].broken[1] != 0 {
		t.Fatalf("broken %v; want the first item broken for %d steps", b.rt[0].broken[:2], regrow)
	}
	// The stronger weapon spins on and its owner stands; the weaker set reverses and its owner is knocked back.
	if a.Weapons[0].ReverseTicks != 0 || a.Vel != (Vec{}) {
		t.Fatalf("stronger side bounced: reverse %d, velocity %v", a.Weapons[0].ReverseTicks, a.Vel)
	}
	ct := int(math.Round(d.Combat.ClashReverseSeconds * float64(d.World.TickRate)))
	if b.Weapons[0].ReverseTicks != ct || b.Vel.X <= 0 {
		t.Fatalf("weaker side: reverse %d, velocity %v", b.Weapons[0].ReverseTicks, b.Vel)
	}
	v := w.View()
	for i := range v.ItemCount() {
		if it := v.ItemAt(i); it.Owner == bID && it.Index == 0 {
			t.Fatal("the shattered item is still listed as whole")
		}
	}
	if v.RegrowingCount() != 1 || v.RegrowingAt(0).Owner != bID || v.RegrowingAt(0).Regrow != 0 {
		t.Fatalf("regrowing %d items", v.RegrowingCount())
	}
}

func TestShatteredItemRegrows(t *testing.T) {
	d, w, aID, bID := meetingStars(t, 2, 1)
	w.Step(nil)
	if countEvents(w, EventShatter, nil) != 1 {
		t.Fatalf("no shatter: %+v", w.Events())
	}
	// Part them so nothing meets while the item grows back.
	b := w.playerByID(bID)
	b.Pos, b.Prev, b.Vel = Vec{2000, 0}, Vec{2000, 0}, Vec{}
	_ = aID
	regrow := int(math.Round(d.Combat.ShatterRegrowSeconds * float64(d.World.TickRate)))
	v := w.View()
	last := 0.0
	for i := 1; i < regrow; i++ {
		w.Step(nil)
		if v.RegrowingCount() != 1 {
			t.Fatalf("step %d of %d: %d items regrowing", i, regrow, v.RegrowingCount())
		}
		if g := v.RegrowingAt(0).Regrow; g <= last || g >= 1 {
			t.Fatalf("step %d: regrow %v after %v", i, g, last)
		} else {
			last = g
		}
	}
	w.Step(nil)
	if v.RegrowingCount() != 0 {
		t.Fatalf("still regrowing after %d steps", regrow)
	}
	whole := 0
	for i := range v.ItemCount() {
		if v.ItemAt(i).Owner == bID {
			whole++
		}
	}
	if want := d.Level(WeaponStar, 1).Count; whole != want {
		t.Fatalf("%d whole items; want %d", whole, want)
	}
}

func TestLastWholeItemBouncesInsteadOfShattering(t *testing.T) {
	_, w, aID, bID := meetingStars(t, 3, 1)
	// The weaker star's other item is already broken, so the one that meets is its last.
	w.playerByID(bID).rt[0].broken[1] = 1000
	w.Step(nil)
	if countEvents(w, EventShatter, nil) != 0 {
		t.Fatal("the last whole item shattered")
	}
	if countEvents(w, EventClash, func(e Event) bool { return e.Source == aID && e.Other == bID }) != 1 {
		t.Fatalf("no bounce: %+v", w.Events())
	}
	if w.playerByID(bID).rt[0].broken[0] != 0 {
		t.Fatal("the last item broke")
	}
}

func TestEqualLevelsBounce(t *testing.T) {
	_, w, aID, bID := meetingStars(t, 4, 4)
	w.Step(nil)
	if countEvents(w, EventShatter, nil) != 0 || countEvents(w, EventClash, func(e Event) bool { return e.Source == aID && e.Other == bID }) != 1 {
		t.Fatalf("equal levels did not just bounce: %+v", w.Events())
	}
}

func TestDashPassesThroughAStrongerWeapon(t *testing.T) {
	for _, dasher := range []string{"weaker", "stronger"} {
		t.Run(dasher, func(t *testing.T) {
			d, w, aID, bID := meetingStars(t, 3, 1)
			id := bID
			if dasher == "stronger" {
				id = aID
			}
			dash, cooldown := d.DashTicks()
			w.playerByID(id).DashCooldown = dash + cooldown + 1
			w.Step(nil)
			if countEvents(w, EventShatter, nil) != 0 || countEvents(w, EventClash, nil) != 0 {
				t.Fatalf("a guard-breaking dash met the other weapon: %+v", w.Events())
			}
			if w.playerByID(bID).rt[0].broken != [MaxItems]int{} {
				t.Fatal("an item broke during a dash")
			}
		})
	}
}

// A student walking a slow circle while another with stars two levels below keeps walking into it shatters and regrows items over and over; two such runs end equal, and a broken item counts in the checksum.
func TestShatterKeepsTheWorldDeterministic(t *testing.T) {
	run := func() (uint64, int, *World) {
		_, w, aID, bID := meetingStars(t, 3, 1)
		for _, p := range w.players {
			w.playerByID(p.ID).HP = 1e9
		}
		shatters := 0
		for tick := range int64(20 * 60) {
			a, b := w.playerByID(aID), w.playerByID(bID)
			to := a.Pos.Sub(b.Pos).Normalize()
			w.Step([]PlayerInput{circleInput(aID, tick, 600), {Player: bID, Input: Input{MoveX: to.X, MoveY: to.Y}}})
			shatters += countEvents(w, EventShatter, nil)
		}
		return w.Checksum(), shatters, w
	}
	a, n, w := run()
	b, _, _ := run()
	if a != b {
		t.Fatalf("checksums %x and %x differ", a, b)
	}
	if n == 0 {
		t.Fatal("no shatter in the run")
	}
	w.players[1].rt[0].broken[0]++
	if w.Checksum() == a {
		t.Fatal("a broken item leaves no trace in the checksum")
	}
}

func TestZapChains(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponZap, Level: MaxLevel})
	lv := d.Level(WeaponZap, MaxLevel)
	var ids []MonsterID
	for i := 0; i < 6; i++ {
		m := spawnAt(t, w, "blob", Vec{50 + float64(i)*45, 0})
		m.HP = 1e6
		ids = append(ids, m.ID)
	}
	p.rt[0].zapTicks = 1
	w.Step(nil)
	n := 0
	for _, e := range w.Events() {
		if e.Kind == EventZap && e.Source == p.ID {
			n++
			if e.ChainN != lv.ZapChain+1 {
				t.Fatalf("zap chained to %d targets, want %d", e.ChainN, lv.ZapChain+1)
			}
			seen := map[Ref]bool{}
			for _, r := range e.ChainRefs[:e.ChainN] {
				if seen[r] {
					t.Fatal("zap struck a target twice")
				}
				seen[r] = true
			}
		}
	}
	if n != lv.Count {
		t.Fatalf("%d zaps, want one per cloud (%d)", n, lv.Count)
	}
	_ = ids
}

// The star, every hero's first weapon, guards the inner ring: at every level its blades sweep a slime pressed against the player, so pushing weapons out to reach further never leaves a hole the commonest monster can sit in.
func TestStarReachesSlimeTouchingThePlayer(t *testing.T) {
	d := DefaultData()
	i := slices.IndexFunc(d.Monsters, func(m MonsterData) bool { return m.ID == "blob" })
	if i < 0 {
		t.Fatal("no blob")
	}
	far := d.Player.Radius + 2*d.Monsters[i].Radius
	for level := 1; level <= MaxLevel; level++ {
		lv := d.Level(WeaponStar, level)
		if inner := lv.Radius - lv.Size; inner >= far {
			t.Errorf("star level %d sweeps from %.0f out, past a touching slime's far edge at %.0f", level, inner, far)
		}
	}
}

// Boosts raise every weapon: damage, spin, orbit radius and items, each up to its most stacks.
func TestStatsApplyBoosts(t *testing.T) {
	d := DefaultData()
	ws := WeaponState{Kind: WeaponZap, Level: 3}
	base := *d.Level(ws.Kind, ws.Level)
	bt := &d.Pickups.Boosts
	var b Boosts
	if got := d.Stats(ws, b); got != base {
		t.Fatalf("no boosts changed the stats: %+v, want %+v", got, base)
	}
	b = Boosts{2, 1, 3, 1}
	got := d.Stats(ws, b)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(got.Damage, base.Damage*(1+2*bt.Damage.Step)) || !near(got.ZapDamage, base.ZapDamage*(1+2*bt.Damage.Step)) {
		t.Errorf("damage %v/%v, want both raised by two stacks", got.Damage, got.ZapDamage)
	}
	if !near(got.Speed, base.Speed*(1+bt.Speed.Step)) {
		t.Errorf("speed %v, want raised by one stack", got.Speed)
	}
	if !near(got.Radius, base.Radius*(1+3*bt.Reach.Step)) || !near(got.ZapRange, base.ZapRange*(1+3*bt.Reach.Step)) {
		t.Errorf("radius %v and zap range %v, want raised by three stacks", got.Radius, got.ZapRange)
	}
	if got.Count != base.Count+int(bt.Count.Step) {
		t.Errorf("count %d, want %d", got.Count, base.Count+int(bt.Count.Step))
	}
	if got.Knockback != base.Knockback || got.Size != base.Size {
		t.Errorf("knockback and size changed: %+v", got)
	}
	over := d.Stats(ws, Boosts{BoostDamage: bt.Damage.Max + 5})
	if !near(over.Damage, base.Damage*(1+float64(bt.Damage.Max)*bt.Damage.Step)) {
		t.Errorf("damage %v past the most stacks, want capped", over.Damage)
	}
	if many := d.Stats(WeaponState{Kind: WeaponStar, Level: MaxLevel}, Boosts{BoostCount: bt.Count.Max}); many.Count > MaxItems {
		t.Errorf("count %d, more than MaxItems", many.Count)
	}
}
