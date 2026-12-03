package sim

import (
	"maps"
	"math"
	"slices"
	"testing"
)

// TestStarlightEarnings checks what finished runs earn (Data.Starlight) against meta.earn and the chapters' clear rewards: survival up to the run's length, altars, bosses and elites, a clear and a first clear, in each chapter.
func TestStarlightEarnings(t *testing.T) {
	d := DefaultData()
	rate := int64(d.World.TickRate)
	run := int64(d.Run.LengthSeconds) * rate
	for _, c := range []struct {
		name string
		r    RunSummary
		want int
	}{
		{"nothing", RunSummary{}, 0},
		{"a fall at 19 s", RunSummary{Ticks: 19 * rate}, 0},
		{"a fall at 20 s", RunSummary{Ticks: 20 * rate}, 1},
		{"a fall at 6:00 with two altars, a boss and two elites", RunSummary{Ticks: 360 * rate, Altars: 2, Bosses: 1, Elites: 2}, 18 + 6 + 3 + 2},
		{"the whole run", RunSummary{Ticks: run}, 30},
		{"past the run's length", RunSummary{Ticks: run + 90*rate}, 30},
		{"negative counts", RunSummary{Ticks: -5, Altars: -1, Bosses: -1, Elites: -1}, 0},
		{"a courtyard clear", RunSummary{Ticks: run + 30*rate, Altars: 3, Bosses: 4, Elites: 6, Cleared: true}, 30 + 9 + 12 + 6 + 20},
		{"a first courtyard clear", RunSummary{Ticks: run, Cleared: true, FirstClear: true}, 30 + 20 + 40},
		{"a forest clear", RunSummary{Chapter: 1, Ticks: run, Cleared: true}, 30 + 30},
		{"a first ruins clear", RunSummary{Chapter: 2, Ticks: run, Cleared: true, FirstClear: true}, 30 + 40 + 40},
		{"a first clear that is no clear", RunSummary{Ticks: run, FirstClear: true}, 30},
	} {
		if got := d.Starlight(c.r); got != c.want {
			t.Errorf("%s: %d starlight, want %d", c.name, got, c.want)
		}
	}
}

// TestCharacters checks the characters' table: the first, the hero, is free and the others cost what the issue sets, every bot skin is a character's, and each starts with a weapon of its own.
func TestCharacters(t *testing.T) {
	d := DefaultData()
	want := map[string]struct {
		weapon WeaponKind
		cost   int
	}{"hero": {WeaponStar, 0}, "frog": {WeaponBubble, 100}, "cat": {WeaponYoyo, 150}, "bear": {WeaponLolly, 200}, "bunny": {WeaponZap, 250}}
	if len(d.Characters) != len(want) || d.Characters[0].Skin != "hero" {
		t.Fatalf("characters %v, want the hero first and %d in all", d.Characters, len(want))
	}
	total := 0
	for _, c := range d.Characters {
		w, ok := want[c.Skin]
		k, sig := d.Signature(c.Skin)
		if !ok || !sig || k != w.weapon || c.Cost != w.cost {
			t.Errorf("%s: weapon %v cost %d, want %v and %d", c.Skin, k, c.Cost, w.weapon, w.cost)
		}
		total += c.Cost
	}
	if total != 700 {
		t.Errorf("unlocking every character costs %d, want 700", total)
	}
	for _, skin := range d.Bots.Skins {
		if _, ok := d.Character(skin); !ok {
			t.Errorf("bot skin %s is no character", skin)
		}
	}
	if _, ok := d.Signature("ghost"); ok {
		t.Error("a skin no character wears has a weapon")
	}
}

// TestUpgradesShop checks the shop's upgrades: their ranks and costs as the issue sets them, 1540 starlight in all, and what every rank bought adds.
func TestUpgradesShop(t *testing.T) {
	d := DefaultData()
	want := map[string][]int{"vitality": {20, 40, 70, 110, 160}, "swiftness": {30, 70, 120}, "might": {30, 60, 100, 150, 210}, "magnet": {20, 40, 70}, "headstart": {80, 160}}
	total := 0
	full := map[string]int{}
	for _, u := range d.Meta.Upgrades {
		if !slices.Equal(u.Costs, want[u.ID]) {
			t.Errorf("%s costs %v, want %v", u.ID, u.Costs, want[u.ID])
		}
		for _, c := range u.Costs {
			total += c
		}
		full[u.ID] = u.Ranks()
	}
	if len(d.Meta.Upgrades) != len(want) || total != 1540 {
		t.Errorf("%d upgrades costing %d in all, want %d and 1540", len(d.Meta.Upgrades), total, len(want))
	}
	m := d.MetaBonus(full)
	if !near(m.MaxHP, 50, 1e-9) || !near(m.Speed, 0.09, 1e-9) || !near(m.Damage, 0.25, 1e-9) || !near(m.PickupRadius, 24, 1e-9) {
		t.Errorf("every upgrade at its most adds %+v, want 50 health, 9%% speed, 25%% damage and 24 pickup radius", m)
	}
	if d.UpgradePower(full) != 18 {
		t.Errorf("every upgrade at its most has power %d, want 18", d.UpgradePower(full))
	}
	// Ranks past an upgrade's most, below zero or of upgrades that do not exist add nothing more.
	over := maps.Clone(full)
	for id := range over {
		over[id] = 99
	}
	over["luck"] = 3
	if d.MetaBonus(over) != m || d.UpgradePower(over) != 18 {
		t.Errorf("ranks past the most add %+v (power %d)", d.MetaBonus(over), d.UpgradePower(over))
	}
	if d.MetaBonus(map[string]int{"vitality": -2}) != (MetaBonus{}) {
		t.Error("a negative rank adds something")
	}
}

// TestLoadoutSpec checks the spec of a loadout: the character's skin and weapon, the head start's second weapon from rank 1 and the character's weapon at level 2 from rank 2, the upgrades' bonus, and the first character for an unknown one.
func TestLoadoutSpec(t *testing.T) {
	d := DefaultData()
	spec := d.LoadoutSpec("me", Loadout{Hero: "cat", Extra: "star"})
	if spec.Skin != "cat" || spec.Bot || len(spec.Weapons) != 1 || spec.Weapons[0] != (WeaponState{Kind: WeaponYoyo, Level: 1}) || spec.Meta != (MetaBonus{}) {
		t.Fatalf("the cat with nothing bought: %+v", spec)
	}
	spec = d.LoadoutSpec("me", Loadout{Hero: "cat", Extra: "star", Upgrades: map[string]int{"headstart": 1, "vitality": 2}})
	if len(spec.Weapons) != 2 || spec.Weapons[1] != (WeaponState{Kind: WeaponStar, Level: 1}) || spec.Weapons[0].Level != 1 || spec.Meta.MaxHP != 20 {
		t.Fatalf("the cat with a head start and two ranks of vitality: %+v", spec)
	}
	spec = d.LoadoutSpec("me", Loadout{Hero: "cat", Extra: "yoyo", Upgrades: map[string]int{"headstart": 2}})
	if len(spec.Weapons) != 1 || spec.Weapons[0].Level != 2 {
		t.Fatalf("the cat with its own weapon as the second and the full head start: %+v", spec)
	}
	if spec := d.LoadoutSpec("me", Loadout{Hero: "dragon", Extra: "sword"}); spec.Skin != "hero" || spec.Weapons[0].Kind != WeaponStar {
		t.Fatalf("an unknown character: %+v", spec)
	}
	// The default loadout is HumanSpec's: the hero with the starter weapon.
	w := newWorld(t, quietData(t), 1, false)
	a, b := w.AddPlayer(HumanSpec("me")), w.AddPlayer(d.LoadoutSpec("me", Loadout{}))
	pa, _ := w.View().Player(a)
	pb, _ := w.View().Player(b)
	if pa.Skin != pb.Skin || pa.WeaponList()[0] != pb.WeaponList()[0] || pa.MaxHP != pb.MaxHP {
		t.Fatalf("HumanSpec gives %+v, the default loadout %+v", pa, pb)
	}
}

// TestTraitsChangeTheirNumber plays each character beside a student wearing a skin no character wears, so without a trait, and checks that each trait changes exactly its number: the altar's hold, the dash's cooldown, the speed, the max health and the rune shards' cost.
func TestTraitsChangeTheirNumber(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	base := w.playerByID(w.AddPlayer(PlayerSpec{Name: "plain", Skin: "ghost", Pos: Vec{X: -500}}))
	if k := base.WeaponList()[0].Kind; k.String() != d.Player.StartWeapon {
		t.Fatalf("a student no character wears starts with %v, want the starter weapon", k)
	}
	rate := float64(d.World.TickRate)
	want := map[string]mods{
		"hero": {altar: int(math.Round(d.Landmarks.Altar.HoldSeconds * 0.8 * rate))},
		"frog": {dashCooldown: 158},
		"cat":  {speed: 0.08},
		"bear": {speed: -0.05, baseHP: d.Player.MaxHP + 20},
		// The bunny's trait is read as its shards' cost is paid, below.
		"bunny": {},
	}
	for skin, changed := range want {
		p := w.playerByID(w.AddPlayer(PlayerSpec{Name: skin, Skin: skin, Pos: Vec{X: 500}}))
		got, exp := p.mods, base.mods
		switch skin {
		case "hero":
			exp.altar = changed.altar
		case "frog":
			exp.dashCooldown = changed.dashCooldown
		case "cat":
			exp.speed = changed.speed
		case "bear":
			exp.speed, exp.baseHP = changed.speed, changed.baseHP
		}
		if got != exp {
			t.Errorf("%s: mods %+v, want %+v (no trait: %+v)", skin, got, exp, base.mods)
		}
		if k, _ := d.Signature(skin); p.WeaponList()[0].Kind != k {
			t.Errorf("%s starts with %v, want %v", skin, p.WeaponList()[0].Kind, k)
		}
	}
	// The numbers as the world reads them: the bear's health and speed, the frog's cooldown, the bunny's shard cost.
	var bear, frog, bunny *player
	for i := range w.players {
		switch w.players[i].Skin {
		case "bear":
			bear = &w.players[i]
		case "frog":
			frog = &w.players[i]
		case "bunny":
			bunny = &w.players[i]
		}
	}
	if bear.MaxHP != base.MaxHP+20 || !near(w.speed(bear), w.speed(base)*0.95, 1e-9) {
		t.Errorf("the bear has %.0f health and speed %.2f, the plain student %.0f and %.2f", bear.MaxHP, w.speed(bear), base.MaxHP, w.speed(base))
	}
	if d.DashCooldown("frog") != 158 || d.DashCooldown("hero") != d.DashCooldown("ghost") {
		t.Errorf("dash cooldowns: frog %d, hero %d, none %d", d.DashCooldown("frog"), d.DashCooldown("hero"), d.DashCooldown("ghost"))
	}
	for _, power := range []int{1, 8, 20, 40} {
		bunny.Power, base.Power = power, power
		if got, plain := d.ShardCostFor(&bunny.PlayerState), d.ShardCostFor(&base.PlayerState); got != max(1, plain*85/100) {
			t.Errorf("at power %d the bunny's level-up costs %d shards, the plain student's %d", power, got, plain)
		}
	}
	w.Step(nil)
	frog.InvulnTicks = 0
	w.Step([]PlayerInput{{Player: frog.ID, Input: Input{MoveX: 1, Dash: true}}})
	if frog = w.playerByID(frog.ID); frog.DashTicks == 0 || frog.DashCooldown != len(d.c.dashSpeeds)+158 {
		t.Errorf("the frog's dash cools down for %d steps, want %d", frog.DashCooldown, len(d.c.dashSpeeds)+158)
	}
}

// TestMetaBonusInPlay checks that a player's upgrades work where the world reads them: more health, faster walking, more damage per hit and a wider collect radius.
func TestMetaBonusInPlay(t *testing.T) {
	d := quietData(t)
	full := map[string]int{"vitality": 5, "swiftness": 3, "might": 5, "magnet": 3}
	w := newWorld(t, d, 1, false)
	plain := w.playerByID(w.AddPlayer(d.LoadoutSpec("plain", Loadout{})))
	meta := w.playerByID(w.AddPlayer(d.LoadoutSpec("meta", Loadout{Upgrades: full})))
	if meta.MaxHP != plain.MaxHP+50 || meta.HP != meta.MaxHP {
		t.Errorf("full vitality: %.0f of %.0f health, plain %.0f", meta.HP, meta.MaxHP, plain.MaxHP)
	}
	if !near(w.speed(meta), w.speed(plain)*1.09, 1e-9) {
		t.Errorf("full swiftness walks at %.2f, plain at %.2f", w.speed(meta), w.speed(plain))
	}
	if a, b := w.stats(meta, 0).Damage, w.stats(plain, 0).Damage; !near(a, b*1.25, 1e-9) {
		t.Errorf("full might hits for %.2f, plain for %.2f", a, b)
	}
	if a, b := d.PlayerStats(&meta.PlayerState, meta.Weapons[0]), w.stats(meta, 0); a != b {
		t.Errorf("Data.PlayerStats gives %+v, the world %+v", a, b)
	}
	if !near(meta.mods.collect, plain.mods.collect+24, 1e-9) {
		t.Errorf("full magnet collects within %.0f, plain within %.0f", meta.mods.collect, plain.mods.collect)
	}
	// Vitality is base health, which the vigor passive multiplies.
	meta.Passives[PassiveVigor] = 2
	plain.Passives[PassiveVigor] = 2
	if f := 1 + d.PassiveTotal(PassiveVigor, 2); !near(w.maxHP(meta), (d.Player.MaxHP+50)*f, 1e-9) || !near(w.maxHP(plain), d.Player.MaxHP*f, 1e-9) {
		t.Errorf("with vigor, max health %.1f and %.1f", w.maxHP(meta), w.maxHP(plain))
	}
}

// TestBotsPlayBySameRules checks that the bots the world keeps play by the human's rules: none wears the human's skin, each holds its character's weapon in its set and gets the human's upgrades, and its trait follows its skin.
func TestBotsPlayBySameRules(t *testing.T) {
	d := DefaultData()
	full := map[string]int{"vitality": 5, "swiftness": 3, "might": 5, "magnet": 3, "headstart": 2}
	for _, hero := range []string{"hero", "bear"} {
		w := newWorld(t, d, 7, true)
		h := w.AddPlayer(d.LoadoutSpec("me", Loadout{Hero: hero, Upgrades: full}))
		hp, _ := w.View().Player(h)
		bots := 0
		for range 30 * d.World.TickRate {
			w.Step(nil)
		}
		for i := range w.players {
			p := &w.players[i]
			if !p.Bot {
				continue
			}
			bots++
			if p.Skin == hero {
				t.Errorf("a bot wears the human's skin %s", hero)
			}
			if p.Meta != hp.Meta {
				t.Errorf("a bot has upgrades %+v, the human %+v", p.Meta, hp.Meta)
			}
			if k, _ := d.Signature(p.Skin); !slices.ContainsFunc(p.Weapons[:p.NumWeapons], func(s WeaponState) bool { return s.Kind == k }) {
				t.Errorf("a %s bot holds %v, want its weapon %v among them", p.Skin, p.Weapons[:p.NumWeapons], k)
			}
			if p.mods != w.playerMods(p.Skin, hp.Meta) {
				t.Errorf("a %s bot plays with %+v", p.Skin, p.mods)
			}
		}
		if bots == 0 {
			t.Fatal("no bots came")
		}
	}
}

// TestKillCountersAreTheHumans checks the counters a run's starlight reads: the human's timeline bosses and elites count, a bot's kills do not, and neither do the final boss or a hunter.
func TestKillCountersAreTheHumans(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	h := addAt(t, w, Vec{}, false)
	b := addAt(t, w, Vec{X: 300}, true)
	kill := func(src *player, id string, rank rank, hunter bool) {
		k, _ := d.MonsterKindByID(id)
		if !w.spawnMonster(k, Vec{X: 2000}, rank, h.ID) {
			t.Fatal("no room for a monster")
		}
		m := &w.monsters[len(w.monsters)-1]
		m.hunter = hunter
		w.killMonster(len(w.monsters)-1, src)
	}
	kill(h, "bigblob", rankBoss, false)
	kill(h, "blob", rankElite, false)
	kill(h, "blob", rankElite, true)
	kill(h, "blob", rankNormal, false)
	kill(b, "bigblob", rankBoss, false)
	kill(b, "blob", rankElite, false)
	if h.BossKills != 1 || h.EliteKills != 1 || b.BossKills != 0 || b.EliteKills != 0 {
		t.Fatalf("the human counts %d bosses and %d elites, the bot %d and %d; want 1, 1, 0 and 0", h.BossKills, h.EliteKills, b.BossKills, b.EliteKills)
	}
	sum := w.Summary(h.PlayerState, w.Tick(), true)
	if sum.Bosses != 1 || sum.Elites != 1 || sum.Cleared || sum.FirstClear {
		t.Fatalf("summary %+v", sum)
	}
	before := w.Checksum()
	h.EliteKills++
	if w.Checksum() == before {
		t.Fatal("the checksum misses the elite counter")
	}
}
