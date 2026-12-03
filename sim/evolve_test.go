package sim

import (
	"math"
	"testing"
)

// evolved returns weapon k at MaxLevel, evolved.
func evolved(k WeaponKind) WeaponState { return WeaponState{Kind: k, Level: MaxLevel, Evolved: true} }

// still makes the monster stand where it is: only the pattern under test moves it.
func still(m *monster) *monster {
	m.Speed = 0
	return m
}

// TestEvolutionDataValidates checks that data.yaml's evolutions are refused when a weapon would evolve twice, a catalyst or a pattern is unknown, an id is a weapon's, need is out of range, or a pattern lacks the weapon mechanics it builds on.
func TestEvolutionDataValidates(t *testing.T) {
	if len(DefaultData().Evolutions) != int(NumWeaponKinds) {
		t.Fatalf("%d evolutions, want one for each of the %d weapons", len(DefaultData().Evolutions), NumWeaponKinds)
	}
	for name, change := range map[string]func(d *Data){
		"weapon twice":      func(d *Data) { d.Evolutions[1].From = "star" },
		"unknown weapon":    func(d *Data) { d.Evolutions[0].From = "sword" },
		"unknown catalyst":  func(d *Data) { d.Evolutions[0].Catalyst = "luck" },
		"weapon id":         func(d *Data) { d.Evolutions[0].ID = "bubble" },
		"id twice":          func(d *Data) { d.Evolutions[1].ID = d.Evolutions[0].ID },
		"need zero":         func(d *Data) { d.Evolutions[0].Need = 0 },
		"need past max":     func(d *Data) { d.Evolutions[0].Need = 99 },
		"unknown pattern":   func(d *Data) { d.Evolutions[0].Pattern.Kind = "laser" },
		"pattern twice":     func(d *Data) { d.Evolutions[1].Pattern = d.Evolutions[0].Pattern },
		"vortex no pulse":   func(d *Data) { d.Evolutions[2].Base.Pulse = 0 },
		"tempest no zap":    func(d *Data) { d.Evolutions[4].Base.ZapInterval = 0 },
		"comet pierce":      func(d *Data) { d.Evolutions[0].Pattern.Pierce = MaxPierce + 1 },
		"base count":        func(d *Data) { d.Evolutions[0].Base.Count = MaxItems + 1 },
		"negative interval": func(d *Data) { d.Evolutions[3].Pattern.Interval = -1 },
	} {
		d := DefaultData()
		change(d)
		if d.Validate() == nil {
			t.Errorf("%s: data validates", name)
		}
	}
	d := DefaultData()
	if got := d.MaxPower(); got != int(NumWeaponKinds)*EvolvedLevel {
		t.Fatalf("max power %d, want %d", got, int(NumWeaponKinds)*EvolvedLevel)
	}
}

// TestEvolutionsChangeTheBuild checks what an evolution changes: the weapon keeps its slot and level, its orbit uses the base row, it counts EvolvedLevel in power, and the best weapon the result card shows is the evolved one, named by its evolution's id.
func TestEvolutionsChangeTheBuild(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponBubble, Level: 5}, WeaponState{Kind: WeaponZap, Level: MaxLevel})
	p.Boosts[BoostReach] = 2
	w.evolve(p, 1)
	ws := p.Weapons[1]
	if !ws.Evolved || ws.Level != MaxLevel || ws.Kind != WeaponZap {
		t.Fatalf("evolved weapon %+v", ws)
	}
	if p.Power != 5+EvolvedLevel {
		t.Fatalf("power %d, want %d", p.Power, 5+EvolvedLevel)
	}
	e, _ := d.Evolution(WeaponZap)
	want := d.Stats(WeaponState{Kind: WeaponZap, Level: MaxLevel}, p.Boosts)
	got := w.stats(p, 1)
	if got.ZapInterval != e.Base.ZapInterval || got.Radius == want.Radius || got.Radius != float64(e.Base.Radius*(1+2*d.Pickups.Boosts.Reach.Step)) {
		t.Fatalf("evolved stats %+v, want the base row %+v with the boosts", got, e.Base)
	}
	if p.BestWeapon != (WeaponState{Kind: WeaponZap, Level: MaxLevel, Evolved: true}) || d.WeaponID(p.BestWeapon) != "tempest" {
		t.Fatalf("best weapon %+v (%s), want the evolved tempest", p.BestWeapon, d.WeaponID(p.BestWeapon))
	}
	if countEvents(w, EventEvolve, func(e Event) bool { return e.Source == p.ID && e.Weapon == WeaponZap }) != 1 {
		t.Fatal("no EventEvolve")
	}
}

// TestOffersSurfaceEvolutions checks the offers: once a weapon may evolve, every chest's first card evolves it, the lowest slot's when two may; the other cards roll as ever; an evolution passed over is offered again; an evolved weapon is never offered again; and an evolve card an older offer left stale turns into the next evolution or, with none, the heal card.
func TestOffersSurfaceEvolutions(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 4, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponYoyo, Level: MaxLevel}, WeaponState{Kind: WeaponStar, Level: MaxLevel})
	w.OfferChest(p.ID)
	for _, c := range p.Offers[0].CardList() {
		if c.Kind == OfferEvolve {
			t.Fatal("an evolve card without the catalyst")
		}
	}
	w.choose(p, 1)
	// The star (swift) and the yoyo (vigor) may both evolve: the yoyo is in the lower slot.
	_, swift, _ := d.Catalyst(WeaponStar)
	_, vigor, _ := d.Catalyst(WeaponYoyo)
	p.Passives[PassiveSwift], p.Passives[PassiveVigor] = swift, vigor
	// Before evolutions show, no offer holds one.
	for range 20 {
		w.OfferChest(p.ID)
		for _, c := range p.Offers[0].CardList() {
			if c.Kind == OfferEvolve {
				t.Fatalf("card %+v before evolutions show", c)
			}
		}
		w.choose(p, 1+int(w.tick)%2)
		w.tick++
	}
	w.tick = int64(math.Ceil(d.Pickups.Offers.EvolveSeconds * float64(d.World.TickRate)))
	for range 3 {
		w.OfferChest(p.ID)
	}
	for i := range 3 {
		o := p.Offers[i]
		if o.NumCards != OfferCards || o.Cards[0] != (OfferCard{Kind: OfferEvolve, Weapon: WeaponYoyo}) {
			t.Fatalf("offer %d: %+v, want the yoyo's evolve card first of %d", i, o, OfferCards)
		}
		for _, c := range o.Cards[1:] {
			if c.Kind == OfferEvolve {
				t.Fatalf("offer %d: a second evolve card %+v", i, o)
			}
		}
	}
	// Passing it over keeps it on offer.
	w.choose(p, 2)
	if p.Weapons[0].Evolved || p.NumOffers != 2 || p.Offers[0].Cards[0].Kind != OfferEvolve {
		t.Fatalf("after passing it over: %+v", p.PlayerState)
	}
	w.choose(p, 1)
	if !p.Weapons[0].Evolved {
		t.Fatal("the evolve card did not evolve the yoyo")
	}
	// The third offer's yoyo card would be stale now: it evolves the star instead, the weapon that may evolve next.
	if c := p.Offers[0].Cards[0]; c != (OfferCard{Kind: OfferEvolve, Weapon: WeaponStar}) {
		t.Fatalf("the waiting offer's first card %+v, want the star's evolution now", c)
	}
	w.OfferChest(p.ID)
	if c := p.Offers[1].Cards[0]; c != (OfferCard{Kind: OfferEvolve, Weapon: WeaponStar}) {
		t.Fatalf("first card %+v, want the star's evolution", c)
	}
	w.choose(p, 1)
	if !p.Weapons[1].Evolved {
		t.Fatal("the rewritten card did not evolve the star")
	}
	// With nothing left to evolve, the waiting offer's star card turns into the heal card: it is never recommended at full health and heals when taken.
	if c := p.Offers[0].Cards[0]; c != (OfferCard{Kind: OfferHeal}) {
		t.Fatalf("a stale evolve card %+v, want the heal card", c)
	}
	if RecommendedCard(d, p.PlayerState) == 1 {
		t.Fatalf("the heal card in place of a stale evolution recommended at full health: %+v", p.Offers[0])
	}
	p.HP = 50
	power := p.Power
	w.choose(p, 1)
	if p.HP <= 50 || p.Power != power {
		t.Fatalf("the heal card: HP %.0f, power %d, want a heal and power %d", p.HP, p.Power, power)
	}
	for range 20 {
		w.OfferChest(p.ID)
		for _, c := range p.Offers[0].CardList() {
			if c.Kind == OfferEvolve {
				t.Fatalf("an evolved weapon offered again: %+v", p.Offers[0])
			}
		}
		w.choose(p, 1+int(w.tick)%2)
	}
}

// TestCometReturnsToItsSlot checks the comet: a blade leaves the orbit for the nearest monster beyond its minimum range, strikes it once for DamageScale times the blade's damage, flies on to its range, comes back to the very place it left in the orbit and joins it again; no second comet goes for a monster one already goes for.
func TestCometReturnsToItsSlot(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, evolved(WeaponStar))
	p.MaxHP, p.HP = 1e9, 1e9
	e, _ := d.Evolution(WeaponStar)
	m := still(spawnAt(t, w, "blob", Vec{e.Pattern.MinRange + 40, 0}))
	m.HP, m.MaxHP = 1e6, 1e6
	dmg := float64(w.stats(p, 0).Damage * e.Pattern.DamageScale)
	blade := -1
	back := false
	far, hits := 0.0, 0
	for n := 0; n < 3*d.World.TickRate && !back; n++ {
		w.Step(nil)
		hits += countEvents(w, EventHit, func(ev Event) bool { return ev.Target == MonsterRef(m.ID) && near(ev.Amount, dmg, 1e-6) })
		flying := 0
		for i := range p.comets {
			if p.comets[i].active {
				flying++
				if blade < 0 {
					blade = i
				}
			}
		}
		if flying > 1 {
			t.Fatalf("%d comets go for the one monster", flying)
		}
		if blade < 0 {
			continue
		}
		c := &p.comets[blade]
		if c.active {
			far = max(far, c.pos.Len())
			if n := w.View().ItemCount(); n != w.stats(p, 0).Count-1 {
				t.Fatalf("%d items in the orbit while the comet flies, want %d", n, w.stats(p, 0).Count-1)
			}
			continue
		}
		back = true
		if n := w.View().ItemCount(); n != w.stats(p, 0).Count {
			t.Fatalf("%d items after the comet came back, want %d", n, w.stats(p, 0).Count)
		}
		if c.pos.Dist(p.rt[0].pos[blade]) > 1e-9 {
			t.Fatalf("the comet came back to %v, its place is %v", c.pos, p.rt[0].pos[blade])
		}
	}
	if blade < 0 || !back {
		t.Fatalf("comet launched %v, came back %v", blade >= 0, back)
	}
	if hits != 1 {
		t.Fatalf("the comet struck the monster %d times, want once", hits)
	}
	if far < e.Pattern.Range-w.stats(p, 0).Radius {
		t.Fatalf("the comet flew %.0f from the player, want about its range %.0f", far, e.Pattern.Range)
	}
	// A monster within the minimum range draws no comet.
	w2 := newWorld(t, d, 1, false)
	p2 := addAt(t, w2, Vec{}, false, evolved(WeaponStar))
	near := still(spawnAt(t, w2, "blob", Vec{e.Pattern.MinRange - 30, 0}))
	near.HP, near.MaxHP = 1e6, 1e6
	steps(w2, 2*d.World.TickRate)
	for i := range p2.comets {
		if p2.comets[i].active {
			t.Fatal("a comet flew at a monster within its minimum range")
		}
	}
}

// TestTideHitsEachTargetOncePerWave checks the tide: a wave's rings strike each monster once however many rings reach it, and the next wave strikes it again.
func TestTideHitsEachTargetOncePerWave(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, evolved(WeaponBubble))
	e, _ := d.Evolution(WeaponBubble)
	var ids []MonsterID
	for i := range 12 {
		s, c := sincos(float64(i) * twoPi / 12)
		r := e.Base.Radius + 60
		m := still(spawnAt(t, w, "shroom", Vec{r * c, r * s}))
		m.HP, m.MaxHP, m.mass = 1e6, 1e6, 50
		ids = append(ids, m.ID)
	}
	perWave := map[int64]map[MonsterID]int{}
	for n := 0; n < int(2.2*e.Pattern.Interval*float64(d.World.TickRate)); n++ {
		w.Step(nil)
		for _, ev := range w.Events() {
			if ev.Kind == EventHit && ev.Source == p.ID && near(ev.Amount, e.Pattern.Damage, 1e-6) {
				wave := p.tide.start
				if perWave[wave] == nil {
					perWave[wave] = map[MonsterID]int{}
				}
				perWave[wave][MonsterID(ev.Target.ID)]++
			}
		}
	}
	if len(perWave) < 2 {
		t.Fatalf("%d waves struck, want at least 2", len(perWave))
	}
	for wave, hits := range perWave {
		if len(hits) < len(ids)/2 {
			t.Errorf("wave of tick %d struck %d of %d monsters around the orbs", wave, len(hits), len(ids))
		}
		for id, n := range hits {
			if n != 1 {
				t.Errorf("wave of tick %d struck monster %d %d times", wave, id, n)
			}
		}
	}
	// The wave pushes even the heavy monsters as if they weighed MassCap.
	for _, id := range ids {
		if m := monsterByID(w, id); m.Pos.Len() < e.Base.Radius+60+1 {
			t.Errorf("the wave did not push monster %d of mass %.0f out: at %.1f", id, m.mass, m.Pos.Len())
		}
	}
}

// TestVortexPullsNoBossOrPlayer checks the gravity wheel: it holds at the outer end of its pulse, pulls a blob within its radius towards it and grinds it, and leaves a boss and another student where they stand.
func TestVortexPullsNoBossOrPlayer(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, evolved(WeaponYoyo))
	e, _ := d.Evolution(WeaponYoyo)
	rt := &p.rt[0]
	for n := 0; rt.hold == 0; n++ {
		if n > 5*d.World.TickRate {
			t.Fatal("the wheel never held")
		}
		w.Step(nil)
	}
	if r := rt.pos[0].Dist(p.Pos); r < e.Base.Radius+e.Base.Pulse-1 {
		t.Fatalf("the wheel holds %.0f from the player, want the outer end %.0f", r, e.Base.Radius+e.Base.Pulse)
	}
	at := rt.pos[0]
	out := at.Normalize()
	side := out.Perp()
	blob := still(spawnAt(t, w, "blob", at.AddScaled(out, 100)))
	blob.HP, blob.MaxHP = 1e6, 1e6
	k, _ := d.MonsterKindByID("bigblob")
	if !w.spawnMonster(k, at.AddScaled(side, 110), rankBoss, 0) {
		t.Fatal("monsters full")
	}
	boss := still(&w.monsters[len(w.monsters)-1])
	boss.HP, boss.MaxHP = 1e6, 1e6
	w.rebuildMonsterHash()
	other := addAt(t, w, at.AddScaled(side, -100), true)
	other.NumWeapons = 0
	other.MaxHP, other.HP = 1e9, 1e9
	w.collectItems()
	blobD, bossPos, otherPos := blob.Pos.Dist(at), boss.Pos, other.Pos
	ground := 0
	for rt.hold > 0 {
		w.Step(nil)
		ground += countEvents(w, EventHit, func(ev Event) bool { return ev.Target == MonsterRef(blob.ID) })
		blob, boss = monsterByID(w, blob.ID), monsterByID(w, boss.ID)
	}
	if got := blob.Pos.Dist(at); got > blobD-50 {
		t.Errorf("the blob is %.0f from the wheel after the hold, %.0f before; want pulled in", got, blobD)
	}
	if ground < 2 {
		t.Errorf("the wheel ground the blob %d times during its hold", ground)
	}
	if boss.Pos.Dist(bossPos) > 1 {
		t.Errorf("the boss moved %.1f during the hold", boss.Pos.Dist(bossPos))
	}
	if o := w.playerByID(other.ID); o.Pos.Dist(otherPos) > 1 {
		t.Errorf("the other student moved %.1f during the hold", o.Pos.Dist(otherPos))
	}
}

// TestMeteorPicksTheToughest checks the starfall: it marks the monster with the most health within range, not one beyond it, lands where that monster stood after the telegraph, and strikes everything within its radius.
func TestMeteorPicksTheToughest(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, evolved(WeaponLolly))
	e, _ := d.Evolution(WeaponLolly)
	pt := e.Pattern
	var tough *monster
	for i, hp := range []float64{300, 900, 500} {
		m := still(spawnAt(t, w, "blob", Vec{float64(150 + 100*i), 60}))
		m.HP, m.MaxHP = hp, hp
		if hp == 900 {
			tough = m
		}
	}
	far := still(spawnAt(t, w, "blob", Vec{0, -(pt.Range + 80)}))
	far.HP, far.MaxHP = 5000, 5000
	toughID, toughPos := tough.ID, tough.Pos
	marked := int64(-1)
	for n := 0; n < 3*d.World.TickRate; n++ {
		w.Step(nil)
		if p.meteor.active && marked < 0 {
			marked = w.tick
			if p.meteor.pos != toughPos || p.meteor.tick != marked+int64(math.Round(pt.TelegraphSeconds*float64(d.World.TickRate))) {
				t.Fatalf("meteor %+v, want it on the toughest monster at %v landing after %.2f s", p.meteor, toughPos, pt.TelegraphSeconds)
			}
		}
		if landed := countEvents(w, EventMeteor, nil); landed > 0 {
			if marked < 0 || w.tick != p.meteor.tick {
				t.Fatalf("a meteor landed on tick %d, marked on %d", w.tick, marked)
			}
			got := countEvents(w, EventHit, func(ev Event) bool {
				return ev.Target == MonsterRef(toughID) && ev.Heavy && near(ev.Amount, pt.Damage, 1e-6)
			})
			if got != 1 {
				t.Fatalf("the meteor struck the toughest monster %d times", got)
			}
			if m := monsterByID(w, far.ID); m.HP != 5000 {
				t.Fatal("the meteor struck the monster beyond its range")
			}
			return
		}
	}
	t.Fatal("no meteor landed")
}

// TestMeteorsAndFieldsHitStudents checks that a meteor and a tempest field strike another student within their radius as an orbit does, by the PvP damage scale, and never their own player.
func TestMeteorsAndFieldsHitStudents(t *testing.T) {
	d := quietData(t)
	pvp := d.Combat.PvPDamageScale
	for _, k := range []WeaponKind{WeaponLolly, WeaponZap} {
		w := newWorld(t, d, 1, false)
		id := addAt(t, w, Vec{}, false, evolved(k)).ID
		oid := addAt(t, w, Vec{230, 20}, true).ID
		p, other := w.playerByID(id), w.playerByID(oid)
		other.NumWeapons = 0
		other.MaxHP, other.HP = 1e9, 1e9
		w.collectItems()
		e, _ := d.Evolution(k)
		m := still(spawnAt(t, w, "blob", Vec{230, 0}))
		m.HP, m.MaxHP = 1e6, 1e6
		if k == WeaponZap {
			p.addField(other.Pos, w.tick)
		}
		want := float64(e.Pattern.Damage * pvp)
		hits, self := 0, 0
		for n := 0; n < 3*d.World.TickRate && hits == 0; n++ {
			w.Step(nil)
			hits += countEvents(w, EventHit, func(ev Event) bool {
				return ev.Target == PlayerRef(oid) && ev.Source == id && near(ev.Amount, want, 1e-6)
			})
			self += countEvents(w, EventHit, func(ev Event) bool { return ev.Target == PlayerRef(id) })
		}
		if hits == 0 {
			t.Errorf("%s: the other student in reach took no hit of %.2f", e.ID, want)
		}
		if self > 0 {
			t.Errorf("%s: its own player was hit %d times", e.ID, self)
		}
	}
}

// TestTempestRespectsMaxZapTargets checks the tempest crown: in a crowd, no strike chains past MaxZapTargets, every strike leaves a field where it struck, and the fields strike the monsters standing in them.
func TestTempestRespectsMaxZapTargets(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, evolved(WeaponZap))
	p.Boosts[BoostCount] = d.Pickups.Boosts.Count.Max
	e, _ := d.Evolution(WeaponZap)
	for i := range 40 {
		s, c := sincos(float64(i) * 0.7)
		r := 120 + float64(i*6)
		m := still(spawnAt(t, w, "shroom", Vec{r * c, r * s}))
		m.HP, m.MaxHP = 1e6, 1e6
	}
	zaps, full, fieldHits, maxFields := 0, 0, 0, 0
	for n := 0; n < 3*d.World.TickRate; n++ {
		w.Step(nil)
		for _, ev := range w.Events() {
			if ev.Kind == EventZap && ev.Source == p.ID {
				zaps++
				if ev.ChainN > MaxZapTargets || ev.ChainN > e.Base.ZapChain+1 {
					t.Fatalf("a strike chained %d targets, want at most %d of at most %d", ev.ChainN, e.Base.ZapChain+1, MaxZapTargets)
				}
				if ev.ChainN == e.Base.ZapChain+1 {
					full++
				}
			}
			if ev.Kind == EventHit && ev.Source == p.ID && near(ev.Amount, e.Pattern.Damage, 1e-6) {
				fieldHits++
			}
		}
		maxFields = max(maxFields, p.nFields)
	}
	if zaps == 0 || full*2 < zaps || fieldHits == 0 || maxFields == 0 {
		t.Fatalf("%d strikes, %d of them chained in full, %d field hits, at most %d fields", zaps, full, fieldHits, maxFields)
	}
}

// TestEvolutionsOutclassBase plays each weapon alone, at MaxLevel and then evolved, in a still hero's hands against a pack of 20 blobs as tough as at 7:00, kept at 20, with no sigils, and checks that the evolution kills 1.3 to 2.5 times as many in 30 s and strikes a monster further out than the plain weapon's reach.
func TestEvolutionsOutclassBase(t *testing.T) {
	d := quietData(t)
	const pack, seconds = 20, 30
	// The swarm's health at 7:00: its growth clock runs spawning.pace times as fast after paceAfterSeconds.
	sp := &d.Spawning
	mins := sp.PaceAfterSeconds/60 + float64((7-sp.PaceAfterSeconds/60)*sp.Pace)
	hpScale := 1 + float64(sp.HPPerMinute*mins)
	blob, _ := d.MonsterKindByID("blob")
	type result struct {
		kills int
		reach float64
	}
	run := func(ws WeaponState) result {
		w := newWorld(t, d, 3, false)
		p := addAt(t, w, Vec{}, false, ws)
		p.MaxHP, p.HP = 1e9, 1e9
		var res result
		n := 0
		for step := 0; step < seconds*d.World.TickRate; step++ {
			for alive := len(w.monsters); alive < pack; alive++ {
				s, c := sincos(float64(n) * 2.39996)
				n++
				r := 320 + float64(float64(n%5)*40)
				if !w.spawnScaled(blob, Vec{r * c, r * s}, rankNormal, 0, hpScale, 1, false) {
					t.Fatal("monsters full")
				}
			}
			w.rebuildMonsterHash()
			w.Step(nil)
			for _, ev := range w.Events() {
				if ev.Kind == EventHit && ev.Source == p.ID && ev.Target.Kind == RefMonster {
					res.reach = max(res.reach, ev.Pos.Dist(p.Pos)-d.Monster(blob).Radius)
				}
			}
		}
		res.kills = p.Kills
		return res
	}
	for k := range NumWeaponKinds {
		e, _ := d.Evolution(k)
		base := run(WeaponState{Kind: k, Level: MaxLevel})
		evo := run(evolved(k))
		lv := d.Stats(WeaponState{Kind: k, Level: MaxLevel}, Boosts{})
		reach := lv.Radius + lv.Pulse + lv.Size + 40
		if lv.ZapInterval > 0 {
			reach = lv.Radius + lv.ZapRange + 40
		}
		ratio := float64(evo.kills) / float64(max(base.kills, 1))
		t.Logf("%s: %d kills at level %d, %d evolved (%.2fx); strikes reach %.0f and %.0f, the plain weapon's reach %.0f", e.ID, base.kills, MaxLevel, evo.kills, ratio, base.reach, evo.reach, reach-40)
		if ratio < 1.3 || ratio > 2.5 {
			t.Errorf("%s kills %.2f times what the plain weapon kills, want 1.3 to 2.5", e.ID, ratio)
		}
		if evo.reach <= reach {
			t.Errorf("%s strikes at most %.0f out, want beyond %.0f", e.ID, evo.reach, reach)
		}
	}
}
