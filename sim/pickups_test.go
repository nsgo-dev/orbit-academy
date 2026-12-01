package sim

import (
	"math"
	"testing"
)

func weaponsOf(p *player) map[WeaponKind]int {
	m := map[WeaponKind]int{}
	for _, ws := range p.WeaponList() {
		m[ws.Kind] = ws.Level
	}
	return m
}

// A rune shard fills the gauge; once it holds what a level-up costs at the player's power it raises a random weapon below MaxLevel. With every weapon maxed it heals.
func TestPickupCandy(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 3}, WeaponState{Kind: WeaponZap, Level: MaxLevel})
	cost := d.ShardCost(p.Power)
	if cost < 2 {
		t.Fatalf("a power-%d player pays %d shards a level-up; this test wants a dearer one", p.Power, cost)
	}
	for n := 1; n < cost; n++ {
		w.applyPickup(p, &PickupState{Kind: PickupCandy})
		if p.Shards != n || p.Level(WeaponStar) != 3 {
			t.Fatalf("shard %d of %d: %d shards, star %d; want the gauge filling and no level-up yet", n, cost, p.Shards, p.Level(WeaponStar))
		}
		if countEvents(w, EventShard, func(e Event) bool { return e.Level == n && e.Amount == float64(cost) }) != 1 {
			t.Fatalf("shard %d of %d: no shard event", n, cost)
		}
	}
	w.applyPickup(p, &PickupState{Kind: PickupCandy})
	if got := weaponsOf(p); got[WeaponStar] != 4 || got[WeaponZap] != MaxLevel || p.Shards != 0 {
		t.Fatalf("full gauge: %v, %d shards; want star 4 (the only weapon below max) and an empty gauge", got, p.Shards)
	}
	if countEvents(w, EventLevelUp, func(e Event) bool { return e.Weapon == WeaponStar && e.Level == 4 }) != 1 {
		t.Fatal("no level-up event")
	}
	p.Weapons[0].Level = MaxLevel
	p.HP = 50
	w.applyPickup(p, &PickupState{Kind: PickupCandy})
	if p.HP != 50+d.Pickups.CandyHeal || p.Shards != 0 {
		t.Fatalf("candy with every weapon maxed: HP %v, %d shards; want %v and no shard", p.HP, p.Shards, 50+d.Pickups.CandyHeal)
	}
}

// Rune-shard level-ups grow dearer with power: one shard each up to shardStart, then one more for every shardStep levels past it.
func TestShardCostGrowsWithPower(t *testing.T) {
	d := DefaultData()
	start, step := d.Pickups.ShardStart, d.Pickups.ShardStep
	for pw, want := range map[int]int{1: 1, start: 1, start + 1: 2, start + step: 2, start + step + 1: 3} {
		if got := d.ShardCost(pw); got != want {
			t.Errorf("power %d pays %d shards a level-up, want %d", pw, got, want)
		}
	}
	for pw := 2; pw <= MaxLevel*int(NumWeaponKinds); pw++ {
		if d.ShardCost(pw) < d.ShardCost(pw-1) {
			t.Fatalf("power %d pays less than power %d", pw, pw-1)
		}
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

	// Without a new kind a chest is worth BoxShards rune shards: a strong player whose level-ups cost more only fills the gauge, and never past one level-up.
	strong := newWorld(t, d0, 1, false)
	s := addAt(t, strong, Vec{}, false, WeaponState{Kind: WeaponLolly, Level: 7})
	s.Shards = d0.ShardCost(s.Power) - 1
	strong.applyPickup(s, &PickupState{Kind: PickupBox})
	if s.Level(WeaponLolly) != 8 || s.Shards != 0 {
		t.Fatalf("box one shard short of a level-up: lolly %d, %d shards; want lolly 8 and an empty gauge", s.Level(WeaponLolly), s.Shards)
	}
	d1 := quietData(t)
	d1.Pickups.BoxNewChance = 0
	d1.Pickups.ShardStart, d1.Pickups.ShardStep = 1, 1
	if err := d1.Validate(); err != nil {
		t.Fatal(err)
	}
	w1 := newWorld(t, d1, 1, false)
	u := addAt(t, w1, Vec{}, false, WeaponState{Kind: WeaponYoyo, Level: 5})
	w1.applyPickup(u, &PickupState{Kind: PickupBox})
	if want := min(d1.Pickups.BoxShards, d1.ShardCost(5)-1); u.Level(WeaponYoyo) != 5 || u.Shards != want {
		t.Fatalf("box for a dear level-up: yoyo %d, %d shards; want yoyo 5 and %d shards", u.Level(WeaponYoyo), u.Shards, want)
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
	// m_boss guarantees two chests, four to six rune shards, two potions, a charm, a might and a multi.
	if boxes != 2 || len(w.pickups)-before < 11 {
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

// Passive items raise the player's own stats, up to their most stacks: vigor max health (healing what it adds), swift speed, guard the damage taken and regen heals over time. Past the most stacks they heal like a rune shard.
func TestPickupPassives(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 1})
	base := d.Player.MaxHP
	p.HP = base - 20
	w.applyPickup(p, &PickupState{Kind: PickupVigor})
	add := base * d.Pickups.Passives.Vigor.Step
	if p.Passives[PassiveVigor] != 1 || math.Abs(p.MaxHP-(base+add)) > 1e-9 || math.Abs(p.HP-(base-20+add)) > 1e-9 {
		t.Fatalf("vigor: %v stacks, HP %v/%v; want one stack, HP %v/%v", p.Passives, p.HP, p.MaxHP, base-20+add, base+add)
	}
	if countEvents(w, EventPassive, func(e Event) bool { return e.Pickup == PickupVigor && e.Level == 1 && e.Amount == 1 }) != 1 {
		t.Fatalf("no passive event: %+v", w.Events())
	}
	most := d.Pickups.Passives.Vigor.Max
	for range most {
		w.applyPickup(p, &PickupState{Kind: PickupVigor})
	}
	if want := base * (1 + d.Pickups.Passives.Vigor.Step*float64(most)); p.Passives[PassiveVigor] != most || p.MaxHP != want {
		t.Fatalf("vigor past its most: %d stacks, max HP %v; want %d stacks, %v", p.Passives[PassiveVigor], p.MaxHP, most, want)
	}
	p.HP = 50
	w.applyPickup(p, &PickupState{Kind: PickupVigor})
	if p.HP != 50+d.Pickups.CandyHeal {
		t.Fatalf("vigor at its most: HP %v, want a heal to %v", p.HP, 50+d.Pickups.CandyHeal)
	}
	if countEvents(w, EventPassive, func(e Event) bool { return e.Pickup == PickupVigor && e.Amount == 0 }) == 0 {
		t.Fatal("no passive event at its most")
	}

	// Guard takes its share off every hit.
	w.applyPickup(p, &PickupState{Kind: PickupGuard})
	w.applyPickup(p, &PickupState{Kind: PickupGuard})
	p.HP = 100
	w.hitPlayer(w.playerIndex(p.ID), 10, nil, 0, 0, false, Vec{}, 0)
	if want := 100 - 10*(1-2*d.Pickups.Passives.Guard.Step); math.Abs(p.HP-want) > 1e-9 {
		t.Fatalf("guard x2: HP %v after a 10-damage hit, want %v", p.HP, want)
	}

	// Regen heals every step, up to max health.
	w.applyPickup(p, &PickupState{Kind: PickupRegen})
	p.HP = 50
	steps(w, d.World.TickRate)
	if want := 50 + d.Pickups.Passives.Regen.Step; math.Abs(p.HP-want) > 1e-6 {
		t.Fatalf("regen x1: HP %v a second later, want %v", p.HP, want)
	}
	p.HP = p.MaxHP
	steps(w, 10)
	if p.HP != p.MaxHP {
		t.Fatalf("regen past max health: %v of %v", p.HP, p.MaxHP)
	}
}

// Swift raises a walking player's top speed.
func TestSwiftRaisesSpeed(t *testing.T) {
	d := quietData(t)
	top := func(swift int) float64 {
		w := newWorld(t, d, 1, false)
		id := w.AddPlayer(PlayerSpec{Name: "p", Skin: "hero", Passives: Passives{PassiveSwift: swift}})
		steps(w, d.World.TickRate, PlayerInput{Player: id, Input: Input{MoveX: 1}})
		p, _ := w.View().Player(id)
		return p.Vel.Len()
	}
	slow, fast := top(0), top(2)
	want := d.Player.Speed * (1 + 2*d.Pickups.Passives.Swift.Step)
	if math.Abs(slow-d.Player.Speed) > 1e-6 || math.Abs(fast-want) > 1e-6 {
		t.Fatalf("top speed %v without swift and %v with two stacks, want %v and %v", slow, fast, d.Player.Speed, want)
	}
}

// A player spawned with passives starts with them, each kept to its most, and with the max health vigor gives, full.
func TestSpawnWithPassives(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	id := w.AddPlayer(PlayerSpec{Name: "p", Skin: "hero", Passives: Passives{PassiveVigor: 2, PassiveGuard: 99}})
	p, _ := w.View().Player(id)
	want := d.Player.MaxHP * (1 + 2*d.Pickups.Passives.Vigor.Step)
	if p.Passives[PassiveVigor] != 2 || p.Passives[PassiveGuard] != d.Pickups.Passives.Guard.Max || p.MaxHP != want || p.HP != want {
		t.Fatalf("spawned with %v, HP %v/%v; want vigor 2, guard at its most and full HP %v", p.Passives, p.HP, p.MaxHP, want)
	}
}
