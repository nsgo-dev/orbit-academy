package sim

import (
	"math"
	"testing"
)

// eventData is quietData with the given timeline.
func eventData(t *testing.T, timeline ...TimedEvent) *Data {
	t.Helper()
	d := quietData(t)
	d.Chapters[0].Timeline = timeline
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

// outsideCamera reports whether pos lies outside the default camera centred on the origin.
func outsideCamera(d *Data, pos Vec) bool {
	return math.Abs(pos.X) > d.World.CameraWidth/2 || math.Abs(pos.Y) > d.World.CameraHeight/2
}

// TestTimelineFiresOnSchedule checks each kind of event at its time: a horde surrounds the human outside its camera, elites come tougher and larger, and a boss is warned of WarnSeconds ahead and arrives where its warning showed.
func TestTimelineFiresOnSchedule(t *testing.T) {
	d := eventData(t,
		TimedEvent{At: 2, Kind: EventHorde, Monster: "jelly", Count: 8},
		TimedEvent{At: 3, Kind: EventElite, Monster: "shroom", Count: 2},
		TimedEvent{At: 6, Kind: EventBoss, Monster: "bigblob"},
	)
	w := newWorld(t, d, 5, false)
	h := addAt(t, w, Vec{}, false)
	h.NumWeapons = 0
	h.HP, h.MaxHP = 1e9, 1e9
	w.collectItems()
	rate := int64(d.World.TickRate)
	jelly, _ := d.MonsterKindByID("jelly")
	shroom, _ := d.MonsterKindByID("shroom")
	blob, _ := d.MonsterKindByID("bigblob")
	var warning Event
	var horde []Vec
	warnings, bosses := 0, 0
	for w.Tick() < 7*rate {
		w.Step(nil)
		for _, e := range w.Events() {
			switch {
			case e.Kind == EventWarning:
				warnings++
				warning = e
				if e.Monster != blob || !e.Boss || w.Tick() != 3*rate {
					t.Fatalf("warning %+v at tick %d, want the great slime's at %d", e, w.Tick(), 3*rate)
				}
				if !outsideCamera(d, e.Pos) {
					t.Fatalf("the boss is to arrive at %v, inside the camera", e.Pos)
				}
			case e.Kind == EventSpawn && e.Target.Kind == RefMonster:
				m := monsterByID(w, MonsterID(e.Target.ID))
				switch e.Monster {
				case jelly:
					if w.Tick() != 2*rate || m.Elite || m.Boss || !outsideCamera(d, e.Pos) {
						t.Fatalf("horde imp %+v spawned at tick %d at %v", m.MonsterState, w.Tick(), e.Pos)
					}
					horde = append(horde, e.Pos)
				case shroom:
					md := d.Monster(shroom)
					if w.Tick() != 3*rate || !m.Elite || !e.Elite || !outsideCamera(d, e.Pos) {
						t.Fatalf("elite golem %+v spawned at tick %d", m.MonsterState, w.Tick())
					}
					if !near(m.Radius, md.Radius*d.Events.Elite.SizeScale, eps) {
						t.Fatalf("elite radius %v, want %v", m.Radius, md.Radius*d.Events.Elite.SizeScale)
					}
					if want := md.HP * d.Events.Elite.HPScale * (1 + d.Spawning.HPPerMinute*w.minutes()); !near(m.MaxHP, want, 1e-6) {
						t.Fatalf("elite HP %v, want %v", m.MaxHP, want)
					}
				case blob:
					bosses++
					if w.Tick() != 6*rate || !m.Boss || e.Pos != warning.Pos {
						t.Fatalf("boss spawned at tick %d at %v, want at %d at the warning's %v", w.Tick(), e.Pos, 6*rate, warning.Pos)
					}
				}
			}
		}
		if n := w.View().WarningCount(); (n == 1) != (w.Tick() >= 3*rate && w.Tick() < 6*rate) {
			t.Fatalf("tick %d: %d warnings listed", w.Tick(), n)
		}
	}
	if warnings != 1 || bosses != 1 {
		t.Fatalf("%d warnings and %d bosses, want one each", warnings, bosses)
	}
	if len(horde) != 8 {
		t.Fatalf("%d horde imps, want 8", len(horde))
	}
	// The horde surrounds the human: its imps came from every side.
	var sides [4]int
	for _, pos := range horde {
		a := math.Atan2(pos.Y, pos.X)
		sides[int(math.Floor((a+math.Pi)/(math.Pi/2)))%4]++
	}
	for i, n := range sides {
		if n == 0 {
			t.Fatalf("no horde imp came from quarter %d: %v", i, sides)
		}
	}
}

// TestEliteDropsAChest checks that an elite's fall always drops a chest, on top of its monster's own loot, and that its kill says it was an elite.
func TestEliteDropsAChest(t *testing.T) {
	d := quietData(t)
	for seed := uint64(1); seed <= 8; seed++ {
		w := newWorld(t, d, seed, false)
		p := addAt(t, w, Vec{}, false)
		k, _ := d.MonsterKindByID("blob")
		if !w.spawnMonster(k, Vec{X: 300}, rankElite, p.ID) {
			t.Fatal("monsters full")
		}
		w.killMonster(len(w.monsters)-1, p)
		boxes := 0
		for i := range w.pickups {
			if w.pickups[i].Kind == PickupBox {
				boxes++
			}
		}
		if boxes < 1 {
			t.Fatalf("seed %d: an elite dropped no chest", seed)
		}
		if countEvents(w, EventKill, func(e Event) bool { return e.Elite }) != 1 {
			t.Fatalf("seed %d: the elite's kill is not marked", seed)
		}
	}
}

// TestChargeTelegraphsItsLane checks that a charger locks its aim as its wind-up starts and then charges along it, even when the player steps aside during the wind-up, so the lane the view draws through the wind-up is where the charge goes. The two mid-run bosses attack the same way.
func TestChargeTelegraphsItsLane(t *testing.T) {
	d := quietData(t)
	for _, id := range []string{"shroom", "bigblob", "phantom"} {
		t.Run(id, func(t *testing.T) {
			w := newWorld(t, d, 1, false)
			p := addAt(t, w, Vec{}, false)
			p.NumWeapons = 0
			p.HP, p.MaxHP = 1e9, 1e9
			w.collectItems()
			m := spawnAt(t, w, id, Vec{X: 120})
			mid := m.ID
			md := d.Monster(m.Kind)
			pid := p.ID
			var aim Vec
			for range 5 * d.World.TickRate {
				// The player steps aside once the wind-up has begun.
				in := PlayerInput{Player: pid}
				if aim != (Vec{}) {
					in.Input = Input{MoveY: 1}
				}
				w.Step([]PlayerInput{in})
				m := monsterByID(w, mid)
				switch m.Mode {
				case ModeWindup:
					if aim == (Vec{}) {
						aim = m.Aim
						if aim.X > -0.99 {
							t.Fatalf("the wind-up aims %v, want at the player to its left", aim)
						}
						if want := int(md.Windup * float64(d.World.TickRate)); m.ModeTicks > want || m.ModeTicks < want-1 {
							t.Fatalf("the wind-up has %d ticks left as it starts, want about %d", m.ModeTicks, want)
						}
					}
					if m.Aim != aim {
						t.Fatalf("the aim moved during the wind-up: %v, then %v", aim, m.Aim)
					}
				case ModeCharge:
					if aim == (Vec{}) {
						t.Fatal("charged without a wind-up")
					}
					if v := m.Vel.Normalize(); v.Dot(aim) < 0.99 || m.Aim != aim {
						t.Fatalf("charges along %v, want the lane %v", v, aim)
					}
					return
				}
			}
			t.Fatal("never charged")
		})
	}
}

// TestArmoryOffersASecondWeapon checks the timeline's armory: at its time every live player holding fewer weapon kinds than its count, the human and a bot alike, is offered a chest of new weapon kinds only, all different and all kinds it lacks, and takes one with a choice; a player who holds enough is passed over, and none is offered anything before.
func TestArmoryOffersASecondWeapon(t *testing.T) {
	d := eventData(t, TimedEvent{At: 1, Kind: EventArmory, Count: 2})
	w := newWorld(t, d, 9, false)
	one := WeaponState{Kind: WeaponStar, Level: 1}
	h := addAt(t, w, Vec{}, false, one)
	bot := addAt(t, w, Vec{900, 0}, true, one)
	armed := addAt(t, w, Vec{-900, 0}, true, one, WeaponState{Kind: WeaponZap, Level: 1})
	for _, p := range []*player{h, bot, armed} {
		invulnerable(p)
	}
	w.collectItems()
	steps(w, int(0.9*float64(d.World.TickRate)))
	for _, p := range []*player{h, bot, armed} {
		if p.NumOffers != 0 {
			t.Fatalf("player %d was offered a chest before the armory", p.ID)
		}
	}
	steps(w, int(0.2*float64(d.World.TickRate)))
	for _, p := range []*player{h, bot} {
		if p.NumOffers != 1 {
			t.Fatalf("player %d with one weapon has %d offers after the armory, want 1", p.ID, p.NumOffers)
		}
		cards := p.Offers[0].CardList()
		if len(cards) != OfferCards {
			t.Fatalf("player %d's armory offer holds %d cards, want %d", p.ID, len(cards), OfferCards)
		}
		seen := map[WeaponKind]bool{}
		for _, c := range cards {
			if c.Kind != OfferWeapon || c.Weapon == WeaponStar || seen[c.Weapon] {
				t.Fatalf("player %d's armory offer holds %+v, want only new weapon kinds, each once", p.ID, cards)
			}
			seen[c.Weapon] = true
		}
	}
	if armed.NumOffers != 0 {
		t.Fatalf("a player with two weapons has %d offers after the armory, want none", armed.NumOffers)
	}
	steps(w, 1, PlayerInput{Player: h.ID, Input: Input{Choice: 1}})
	if h.NumWeapons != 2 || h.NumOffers != 0 {
		t.Fatalf("after taking the armory's first card the human holds %d weapons and %d offers, want 2 and none", h.NumWeapons, h.NumOffers)
	}
}
