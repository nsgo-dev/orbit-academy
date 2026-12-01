package sim

// dropLoot rolls a loot table and scatters the drops around pos.
func (w *World) dropLoot(table string, pos Vec) {
	w.dropBuf, _ = w.roller.AppendRoll(w.dropBuf[:0], table)
	for _, dr := range w.dropBuf {
		it := w.data.c.pickupItems[dr.Item]
		for n := 0; n < dr.Count; n++ {
			w.dropPickup(it.kind, it.weapon, 1, pos)
		}
	}
}

// dropPickup adds a dropped pickup that pops out of pos. It returns false when the world is full.
func (w *World) dropPickup(k PickupKind, wk WeaponKind, level int, pos Vec) bool {
	pd := &w.data.Pickups
	x, y := w.dropRand.InCircle(1)
	off := Vec{x, y}
	pk := pickup{
		PickupState: PickupState{
			ID: PickupID(w.nextPickup), Kind: k, Pos: pos.AddScaled(off, pd.DropScatter), Radius: pd.Radius,
			Dropped: true, SpawnTick: w.tick,
		},
		vel:        off.Scale(pd.DropPopSpeed),
		readyTick:  w.tick + w.t.pickupReady,
		expireTick: w.tick + w.t.dropLife,
		chunkIdx:   -1,
	}
	if k == PickupWeapon {
		pk.Weapon, pk.Level = wk, level
	}
	pk.Prev = pk.Pos
	return w.addPickup(pk)
}

func (w *World) addPickup(pk pickup) bool {
	if len(w.pickups) >= cap(w.pickups) {
		return false
	}
	if pk.Dropped {
		w.nextPickup++
	}
	w.pickups = append(w.pickups, pk)
	return true
}

// updatePickups moves pickups (pop, magnet pull), expires old drops and lets players collect them.
func (w *World) updatePickups() {
	pd := &w.data.Pickups
	dt := w.t.dt
	for i := range w.pickups {
		pk := &w.pickups[i]
		if pk.gone {
			continue
		}
		if pk.Dropped && w.tick >= pk.expireTick && pk.Attractor == 0 {
			pk.gone = true
			continue
		}
		pk.Ready = w.tick >= pk.readyTick
		if pk.Attractor != 0 {
			if a := w.playerByID(pk.Attractor); a != nil && a.Alive {
				pk.vel = a.Pos.Sub(pk.Pos).Normalize().Scale(pd.MagnetSpeed)
			} else {
				pk.Attractor = 0
			}
		} else if pk.vel != (Vec{}) {
			pk.vel = pk.vel.MoveTowards(Vec{}, float64(pd.DropFriction*dt))
		}
		pk.Pos = pk.Pos.AddScaled(pk.vel, dt)
	}
	w.rebuildPickupHash()
	pl := &w.data.Player
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		if p.MagnetTicks > 0 {
			w.buf = w.pickupHash.QueryCircle(point(p.Pos), float32(pl.MagnetRadius), w.buf[:0])
			for _, ki := range w.buf {
				pk := &w.pickups[ki]
				if !pk.gone && pk.Ready && pk.Attractor == 0 && p.Pos.DistSq(pk.Pos) <= pl.MagnetRadius*pl.MagnetRadius {
					pk.Attractor = p.ID
				}
			}
		}
		w.buf = w.pickupHash.QueryCircle(point(p.Pos), float32(w.t.collectRadius), w.buf[:0])
		for _, ki := range w.buf {
			pk := &w.pickups[ki]
			if pk.gone || !pk.Ready || p.Pos.DistSq(pk.Pos) > w.t.collectRadius*w.t.collectRadius {
				continue
			}
			pk.gone = true
			if pk.chunkIdx >= 0 {
				w.taken[pk.chunk] |= 1 << uint(pk.chunkIdx)
			}
			w.applyPickup(p, &pk.PickupState)
		}
	}
}

// applyPickup gives player p the effect of a pickup, as DESIGN.md's pickup table says.
func (w *World) applyPickup(p *player, pk *PickupState) {
	pd := &w.data.Pickups
	w.emit(Event{Kind: EventPickup, Source: p.ID, Pos: pk.Pos, Pickup: pk.Kind, Weapon: pk.Weapon, Level: pk.Level})
	switch pk.Kind {
	case PickupCandy:
		w.runeShards(p, 1)
	case PickupBox:
		if p.NumWeapons < w.data.Player.MaxWeapons && w.pickupRand.Chance(pd.BoxNewChance) {
			if w.grantRandomNew(p) {
				return
			}
		}
		w.runeShards(p, pd.BoxShards)
	case PickupWeapon:
		w.applyWeaponPickup(p, pk.Weapon, pk.Level)
	case PickupHeart:
		w.heal(p, pd.HeartHeal)
	case PickupMagnet:
		p.MagnetTicks = w.t.magnet
		w.emit(Event{Kind: EventMagnet, Source: p.ID, Pos: p.Pos})
	default:
		if b, ok := pk.Kind.Boost(); ok {
			w.boost(p, b, pk.Kind)
		} else if k, ok := pk.Kind.Passive(); ok {
			w.passive(p, k, pk.Kind)
		}
	}
}

// runeShards adds n rune shards to p's gauge. Once the gauge holds what the next level-up costs at p's power (Data.ShardCost), it empties into +1 level for a random weapon below MaxLevel, and shards past that cost are lost; with every weapon at MaxLevel the shards heal instead.
func (w *World) runeShards(p *player, n int) {
	maxed := true
	for _, ws := range p.Weapons[:p.NumWeapons] {
		maxed = maxed && ws.Level >= MaxLevel
	}
	if maxed {
		w.heal(p, w.data.Pickups.CandyHeal)
		return
	}
	p.Shards += n
	if cost := w.data.ShardCost(p.Power); p.Shards < cost {
		w.emit(Event{Kind: EventShard, Source: p.ID, Pos: p.Pos, Level: p.Shards, Amount: float64(cost)})
		return
	}
	p.Shards = 0
	w.levelUpRandom(p)
}

// passive adds a stack of passive k to p, up to its most. Vigor raises max health and heals what it adds. A passive already at its most heals like a rune shard instead.
func (w *World) passive(p *player, k PassiveKind, from PickupKind) {
	if p.Passives[k] >= w.data.Pickups.Passives.Passive(k).Max {
		w.emit(Event{Kind: EventPassive, Source: p.ID, Pos: p.Pos, Pickup: from, Level: p.Passives[k]})
		w.heal(p, w.data.Pickups.CandyHeal)
		return
	}
	p.Passives[k]++
	if k == PassiveVigor {
		before := p.MaxHP
		p.MaxHP = w.maxHP(p.Passives)
		p.HP = min(p.MaxHP, p.HP+p.MaxHP-before)
	}
	w.emit(Event{Kind: EventPassive, Source: p.ID, Pos: p.Pos, Pickup: from, Level: p.Passives[k], Amount: 1})
}

// maxHP returns the max health of a player holding passives ps.
func (w *World) maxHP(ps Passives) float64 {
	return w.data.Player.MaxHP * (1 + w.data.PassiveTotal(PassiveVigor, ps[PassiveVigor]))
}

// boost adds a stack of b to p, up to its most, and lays out p's weapons again so a reach or count stack moves their items at once. A boost already at its most heals like a rune shard instead.
func (w *World) boost(p *player, b BoostKind, from PickupKind) {
	if p.Boosts[b] >= w.data.Pickups.Boosts.Boost(b).Max {
		w.emit(Event{Kind: EventBoost, Source: p.ID, Pos: p.Pos, Pickup: from, Level: p.Boosts[b]})
		w.heal(p, w.data.Pickups.CandyHeal)
		return
	}
	p.Boosts[b]++
	for s := 0; s < p.NumWeapons; s++ {
		w.layoutWeapon(p, s)
	}
	w.emit(Event{Kind: EventBoost, Source: p.ID, Pos: p.Pos, Pickup: from, Level: p.Boosts[b], Amount: 1})
}

// applyWeaponPickup: owned kind keeps the higher level +1; a new kind joins if a slot is free; otherwise the lowest weapon gains a level.
func (w *World) applyWeaponPickup(p *player, k WeaponKind, level int) {
	for s := 0; s < p.NumWeapons; s++ {
		if p.Weapons[s].Kind == k {
			w.raise(p, s, max(p.Weapons[s].Level, level)+1)
			return
		}
	}
	if s := w.grantWeapon(p, k, level); s >= 0 {
		w.emit(Event{Kind: EventNewWeapon, Source: p.ID, Pos: p.Pos, Weapon: k, Level: p.Weapons[s].Level})
		return
	}
	low := 0
	for s := 1; s < p.NumWeapons; s++ {
		if p.Weapons[s].Level < p.Weapons[low].Level {
			low = s
		}
	}
	if p.Weapons[low].Level >= MaxLevel {
		w.heal(p, w.data.Pickups.CandyHeal)
		return
	}
	w.raise(p, low, p.Weapons[low].Level+1)
}

// raise sets a weapon's level, capped at MaxLevel, and announces a level-up when it rose.
func (w *World) raise(p *player, slot, level int) {
	old := p.Weapons[slot].Level
	level = min(level, MaxLevel)
	if level <= old {
		w.heal(p, w.data.Pickups.CandyHeal)
		return
	}
	w.setLevel(p, slot, level)
	w.emit(Event{Kind: EventLevelUp, Source: p.ID, Pos: p.Pos, Weapon: p.Weapons[slot].Kind, Level: level})
}

// levelUpRandom raises a random owned weapon below MaxLevel by one. It reports false when every weapon is maxed.
func (w *World) levelUpRandom(p *player) bool {
	n := 0
	for _, ws := range p.Weapons[:p.NumWeapons] {
		if ws.Level < MaxLevel {
			n++
		}
	}
	if n == 0 {
		return false
	}
	pick := w.pickupRand.Intn(n)
	for s := 0; s < p.NumWeapons; s++ {
		if p.Weapons[s].Level < MaxLevel {
			if pick == 0 {
				w.raise(p, s, p.Weapons[s].Level+1)
				return true
			}
			pick--
		}
	}
	return false
}

// grantRandomNew adds a random weapon kind p does not own at level 1.
func (w *World) grantRandomNew(p *player) bool {
	n := 0
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		if p.Level(k) == 0 {
			n++
		}
	}
	if n == 0 {
		return false
	}
	pick := w.pickupRand.Intn(n)
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		if p.Level(k) != 0 {
			continue
		}
		if pick == 0 {
			if w.grantWeapon(p, k, 1) < 0 {
				return false
			}
			w.emit(Event{Kind: EventNewWeapon, Source: p.ID, Pos: p.Pos, Weapon: k, Level: 1})
			return true
		}
		pick--
	}
	return false
}

func (w *World) heal(p *player, amount float64) {
	before := p.HP
	p.HP = min(p.MaxHP, p.HP+amount)
	w.emit(Event{Kind: EventHeal, Source: p.ID, Pos: p.Pos, Amount: p.HP - before})
}

// killPlayer defeats player pj, by player src or else by monster attacker (either may be absent): credit, what defeated it, its final place in the standings, confetti event and the drop from its weapons.
func (w *World) killPlayer(pj int, src *player, attacker MonsterID) {
	t := &w.players[pj]
	if !t.Alive {
		return
	}
	t.Alive = false
	t.HP = 0
	t.DeathTick = w.tick
	switch {
	case src != nil:
		t.KilledBy = Killer{Kind: RefPlayer, Player: src.ID, Name: src.Name, Skin: src.Skin}
	case attacker != 0:
		if k, ok := w.monsterKind(attacker); ok {
			t.KilledBy = Killer{Kind: RefMonster, Monster: k}
		}
	}
	w.recordRank(pj)
	pos := t.Pos
	ev := Event{Kind: EventDeath, Target: PlayerRef(t.ID), Pos: pos}
	if src != nil {
		src.Knockouts++
		ev.Source = src.ID
		w.emit(Event{Kind: EventKill, Source: src.ID, Target: PlayerRef(t.ID), Pos: pos})
	}
	w.emit(ev)
	pd := &w.data.Pickups
	for _, ws := range t.Weapons[:t.NumWeapons] {
		w.dropBuf, _ = w.roller.AppendRoll(w.dropBuf[:0], pd.PlayerWeapon)
		for _, dr := range w.dropBuf {
			it := w.data.c.pickupItems[dr.Item]
			for n := 0; n < dr.Count; n++ {
				if it.drop {
					w.dropPickup(PickupWeapon, ws.Kind, max(1, ws.Level-pd.WeaponDropDown), pos)
				} else {
					w.dropPickup(it.kind, it.weapon, 1, pos)
				}
			}
		}
	}
	w.dropLoot(pd.PlayerCandy, pos)
}
