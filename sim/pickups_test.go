package sim

import "testing"

func weaponsOf(p *player) map[WeaponKind]int {
	m := map[WeaponKind]int{}
	for _, ws := range p.WeaponList() {
		m[ws.Kind] = ws.Level
	}
	return m
}

func TestPickupCandy(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 3}, WeaponState{Kind: WeaponZap, Level: MaxLevel})
	w.applyPickup(p, &PickupState{Kind: PickupCandy})
	if got := weaponsOf(p); got[WeaponStar] != 4 || got[WeaponZap] != MaxLevel {
		t.Fatalf("candy: %v, want star 4 (the only weapon below max)", got)
	}
	if countEvents(w, EventLevelUp, func(e Event) bool { return e.Weapon == WeaponStar && e.Level == 4 }) != 1 {
		t.Fatal("no level-up event")
	}
	p.Weapons[0].Level = MaxLevel
	p.HP = 50
	w.applyPickup(p, &PickupState{Kind: PickupCandy})
	if p.HP != 50+d.Pickups.CandyHeal {
		t.Fatalf("candy with every weapon maxed: HP %v, want %v", p.HP, 50+d.Pickups.CandyHeal)
	}
}

func TestPickupBox(t *testing.T) {
	d := quietData(t)
	d.Pickups.BoxNewChance = 1
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 2})
	w.applyPickup(p, &PickupState{Kind: PickupBox})
	got := weaponsOf(p)
	if len(got) != 2 || got[WeaponStar] != 2 {
		t.Fatalf("box with a free slot: %v, want a new kind at level 1", got)
	}
	for k, l := range got {
		if k != WeaponStar && l != 1 {
			t.Fatalf("new weapon at level %d", l)
		}
	}
	if countEvents(w, EventNewWeapon, nil) != 1 {
		t.Fatal("no new-weapon event")
	}

	// Owning every kind leaves only the level-up.
	all := newWorld(t, d, 1, false)
	q := addAt(t, all, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 1}, WeaponState{Kind: WeaponBubble, Level: 1}, WeaponState{Kind: WeaponYoyo, Level: 1}, WeaponState{Kind: WeaponLolly, Level: 1}, WeaponState{Kind: WeaponZap, Level: 1})
	all.applyPickup(q, &PickupState{Kind: PickupBox})
	if q.Power != 6 || q.NumWeapons != 5 {
		t.Fatalf("box with every kind owned: power %d, %d weapons", q.Power, q.NumWeapons)
	}

	// The 40% branch, and a full set of slots, both give +1 level.
	d0 := quietData(t)
	d0.Pickups.BoxNewChance = 0
	d0.Player.MaxWeapons = 1
	if err := d0.Validate(); err != nil {
		t.Fatal(err)
	}
	w0 := newWorld(t, d0, 1, false)
	r := addAt(t, w0, Vec{}, false, WeaponState{Kind: WeaponBubble, Level: 5})
	w0.applyPickup(r, &PickupState{Kind: PickupBox})
	if got := weaponsOf(r); len(got) != 1 || got[WeaponBubble] != 6 {
		t.Fatalf("box without a new kind: %v, want bubble 6", got)
	}
}

func TestPickupWeapon(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 5}, WeaponState{Kind: WeaponYoyo, Level: 3})
	w.applyPickup(p, &PickupState{Kind: PickupWeapon, Weapon: WeaponStar, Level: 2})
	w.applyPickup(p, &PickupState{Kind: PickupWeapon, Weapon: WeaponYoyo, Level: 6})
	w.applyPickup(p, &PickupState{Kind: PickupWeapon, Weapon: WeaponLolly, Level: 4})
	got := weaponsOf(p)
	if got[WeaponStar] != 6 || got[WeaponYoyo] != 7 || got[WeaponLolly] != 4 {
		t.Fatalf("weapon pickups: %v, want star 6 (own higher +1), yoyo 7 (pickup higher +1), lolly 4 (new)", got)
	}
	w.applyPickup(p, &PickupState{Kind: PickupWeapon, Weapon: WeaponYoyo, Level: MaxLevel})
	if weaponsOf(p)[WeaponYoyo] != MaxLevel {
		t.Fatal("weapon level passed the cap")
	}

	// No free slot: the lowest weapon gains a level.
	d1 := quietData(t)
	d1.Player.MaxWeapons = 2
	if err := d1.Validate(); err != nil {
		t.Fatal(err)
	}
	w1 := newWorld(t, d1, 1, false)
	q := addAt(t, w1, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 5}, WeaponState{Kind: WeaponYoyo, Level: 3})
	w1.applyPickup(q, &PickupState{Kind: PickupWeapon, Weapon: WeaponZap, Level: 7})
	if got := weaponsOf(q); len(got) != 2 || got[WeaponYoyo] != 4 || got[WeaponStar] != 5 {
		t.Fatalf("weapon pickup with full slots: %v, want yoyo 4", got)
	}
}

func TestPickupHeartAndMagnet(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	p.HP = 40
	w.applyPickup(p, &PickupState{Kind: PickupHeart})
	if p.HP != 40+d.Pickups.HeartHeal {
		t.Fatalf("heart: HP %v", p.HP)
	}
	w.applyPickup(p, &PickupState{Kind: PickupHeart})
	w.applyPickup(p, &PickupState{Kind: PickupHeart})
	if p.HP != p.MaxHP {
		t.Fatalf("heart overheals: HP %v", p.HP)
	}

	// A magnet pulls pickups within its radius, which are then collected.
	w.addPickup(pickup{PickupState: PickupState{ID: 99, Kind: PickupMagnet, Pos: Vec{10, 0}, Radius: d.Pickups.Radius}, chunkIdx: -1})
	far := Vec{d.Player.MagnetRadius - 20, 0}
	w.addPickup(pickup{PickupState: PickupState{ID: 100, Kind: PickupHeart, Pos: far, Radius: d.Pickups.Radius}, chunkIdx: -1})
	tooFar := Vec{0, d.Player.MagnetRadius + 60}
	w.addPickup(pickup{PickupState: PickupState{ID: 101, Kind: PickupHeart, Pos: tooFar, Radius: d.Pickups.Radius}, chunkIdx: -1})
	w.Step(nil)
	if p.MagnetTicks == 0 || countEvents(w, EventMagnet, nil) != 1 {
		t.Fatal("magnet not active after touching it")
	}
	steps(w, d.World.TickRate)
	v := w.View()
	if v.PickupCount() != 1 || v.PickupAt(0).ID != 101 {
		t.Fatalf("after the magnet: %d pickups left, want only the one outside the radius", v.PickupCount())
	}
	steps(w, int(d.Player.MagnetSeconds)*d.World.TickRate)
	if p.MagnetTicks != 0 {
		t.Fatal("magnet never ran out")
	}
}

func TestPickupCollectedByTouch(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false)
	w.addPickup(pickup{PickupState: PickupState{ID: 7, Kind: PickupCandy, Pos: Vec{d.Player.PickupRadius + d.Pickups.Radius - 1, 0}, Radius: d.Pickups.Radius}, chunkIdx: -1})
	w.addPickup(pickup{PickupState: PickupState{ID: 8, Kind: PickupCandy, Pos: Vec{60, 0}, Radius: d.Pickups.Radius}, chunkIdx: -1})
	w.Step(nil)
	if countEvents(w, EventPickup, func(e Event) bool { return e.Source == p.ID && e.Pickup == PickupCandy }) != 1 {
		t.Fatal("touching pickup not collected")
	}
	if w.View().PickupCount() != 1 || p.Power != 2 {
		t.Fatalf("pickups %d, power %d", w.View().PickupCount(), p.Power)
	}
}

func TestLootDropsOnMonsterDeath(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 3, false)
	p := addAt(t, w, Vec{}, false)
	candies := 0
	pity := 0
	for _, tb := range d.Loot.Tables {
		if tb.Name == "m_small" {
			pity = tb.Pity[0].GuaranteeAt
		}
	}
	for i := 0; i < pity; i++ {
		m := spawnAt(t, w, "blob", Vec{300, 300})
		before := len(w.pickups)
		w.hitMonster(len(w.monsters)-1, 1e6, p, WeaponStar, 0, false, Vec{})
		if m.alive || countEvents(w, EventKill, func(e Event) bool { return e.Target == MonsterRef(m.ID) && e.Source == p.ID }) != 1 {
			t.Fatal("monster not killed with an event")
		}
		for _, pk := range w.pickups[before:] {
			if pk.Kind == PickupCandy {
				candies++
			}
			if !pk.Dropped || pk.Ready {
				t.Fatal("drop is not a fresh dropped pickup")
			}
		}
	}
	if candies == 0 {
		t.Fatalf("no candy in %d kills despite the pity rule", pity)
	}
	if p.Kills != pity {
		t.Fatalf("kills %d, want %d", p.Kills, pity)
	}

	// The boss drops its guaranteed loot and splits into two blobs.
	boss := spawnAt(t, w, "bigblob", Vec{-300, 0})
	before, monsters := len(w.pickups), len(w.monsters)
	w.hitMonster(len(w.monsters)-1, 1e9, p, WeaponStar, 0, false, Vec{})
	boxes := 0
	for _, pk := range w.pickups[before:] {
		if pk.Kind == PickupBox {
			boxes++
		}
	}
	// m_boss guarantees three chests, four to six rune shards, two potions and a charm.
	if boxes != 3 || len(w.pickups)-before < 10 {
		t.Fatalf("boss dropped %d pickups with %d boxes", len(w.pickups)-before, boxes)
	}
	blob, _ := d.MonsterKindByID("blob")
	if len(w.monsters) != monsters+2 || w.monsters[monsters].Kind != blob || w.monsters[monsters+1].Kind != blob {
		t.Fatal("boss did not split into two blobs")
	}
	_ = boss
}

func TestLootDropsOnPlayerDeath(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 5, false)
	killer := addAt(t, w, Vec{}, false)
	vid := addAt(t, w, Vec{400, 0}, true, WeaponState{Kind: WeaponStar, Level: 6}, WeaponState{Kind: WeaponLolly, Level: 2}, WeaponState{Kind: WeaponZap, Level: 4}).ID
	vi := w.playerIndex(vid)
	before := len(w.pickups)
	w.hitPlayer(vi, 1e6, killer, WeaponStar, 0, false, Vec{}, 0)
	v := w.playerByID(vid)
	if v.Alive || killer.Knockouts != 1 || killer.Kills != 0 {
		t.Fatal("victim not dead or no kill credit")
	}
	if countEvents(w, EventDeath, func(e Event) bool { return e.Target == PlayerRef(vid) && e.Source == killer.ID }) != 1 {
		t.Fatal("no death event")
	}
	candies := 0
	for _, pk := range w.pickups[before:] {
		switch pk.Kind {
		case PickupCandy:
			candies++
		case PickupWeapon:
			want := map[WeaponKind]int{WeaponStar: 4, WeaponLolly: 1, WeaponZap: 2}[pk.Weapon]
			if want == 0 || pk.Level != want {
				t.Fatalf("dropped %s at level %d, want level %d", pk.Weapon, pk.Level, want)
			}
		}
	}
	if candies < 2 || candies > 4 {
		t.Fatalf("%d candies dropped, want 2-4", candies)
	}
	// Dead bots leave the world at the end of the step; their drops stay.
	w.Step(nil)
	if w.playerByID(vid) != nil {
		t.Fatal("dead bot still in the world")
	}
	if w.View().PickupCount() < candies {
		t.Fatal("drops vanished with the bot")
	}

	// Weapon drops happen at the configured chance over many deaths.
	dropped := 0
	for i := 0; i < 200; i++ {
		id := addAt(t, w, Vec{float64(i) * 3, 900}, true, WeaponState{Kind: WeaponBubble, Level: 1}).ID
		n := len(w.pickups)
		w.hitPlayer(w.playerIndex(id), 1e6, killer, WeaponStar, 0, false, Vec{}, 0)
		for _, pk := range w.pickups[n:] {
			if pk.Kind == PickupWeapon && pk.Weapon == WeaponBubble && pk.Level == 1 {
				dropped++
			}
		}
		w.Step(nil)
		w.pickups = w.pickups[:0]
	}
	if dropped < 80 || dropped > 140 {
		t.Fatalf("weapon dropped %d times in 200 deaths, want about 110", dropped)
	}
}

func TestHumanDeathEndsRun(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	h := addAt(t, w, Vec{}, false)
	steps(w, 30)
	w.hitPlayer(0, 1e6, nil, 0, 0, false, Vec{}, 0)
	w.Step(nil)
	if !w.Over() {
		t.Fatal("run not over after the human died")
	}
	ps, ok := w.View().Player(h.ID)
	if !ok || ps.Alive || ps.SurvivalTicks(w.Tick()) != 30 || ps.BestWeapon.Kind != WeaponStar {
		t.Fatalf("dead human record: %+v", ps)
	}
}

// A boost pickup adds a stack for every weapon at once (a multi stack shows its new item at once), up to its most; past it, it heals like a rune shard.
func TestPickupBoost(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 1})
	items := p.rt[0].items
	w.applyPickup(p, &PickupState{Kind: PickupMulti})
	if p.Boosts[BoostCount] != 1 || p.rt[0].items != items+int(d.Pickups.Boosts.Count.Step) {
		t.Fatalf("multi: boosts %v, %d items, want one stack and %d items", p.Boosts, p.rt[0].items, items+1)
	}
	if countEvents(w, EventBoost, func(e Event) bool { return e.Pickup == PickupMulti && e.Level == 1 && e.Amount == 1 }) != 1 {
		t.Fatalf("no boost event: %+v", w.Events())
	}
	most := d.Pickups.Boosts.Damage.Max
	for range most {
		w.applyPickup(p, &PickupState{Kind: PickupMight})
	}
	p.HP = 50
	w.applyPickup(p, &PickupState{Kind: PickupMight})
	if p.Boosts[BoostDamage] != most || p.HP != 50+d.Pickups.CandyHeal {
		t.Fatalf("might past its most: %d stacks, HP %v; want %d stacks and a heal", p.Boosts[BoostDamage], p.HP, most)
	}
}
