package sim

import "slices"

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
			// A player with every offer slot waiting leaves chests where they lie until it chooses.
			if pk.Kind == PickupBox && p.NumOffers >= MaxOffers {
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
		w.offer(p)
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

// offer rolls a choice of cards for p from the offer stream and queues it behind the offers already waiting (DESIGN.md, Pickups). While one of p's weapons may evolve (Data.Evolvable), the first card evolves it, from Offers.EvolveSeconds into the run. Each other card draws its kind by Data.Pickups.Offers.Weights among the kinds with something left that the offer does not hold yet (a weapon kind p lacks while a slot is free, a weapon below MaxLevel, a boost or a passive item below its most, and with weight Offers.Catalyst the catalysts p's weapons lack, which show only from Offers.EvolveSeconds), then one of those uniformly; a heal card fills the offer when nothing else is left.
func (w *World) offer(p *player) {
	if p.NumOffers >= MaxOffers {
		return
	}
	o := &p.Offers[p.NumOffers]
	*o = Offer{}
	// A weapon that may evolve takes the first card, the lowest slot's when several may; the others roll as ever.
	if s := w.data.Evolvable(&p.PlayerState); s >= 0 && w.evolutionsShow() {
		o.Cards[0] = OfferCard{Kind: OfferEvolve, Weapon: p.Weapons[s].Kind}
		o.NumCards = 1
	}
	od := &w.data.Pickups.Offers
	var opts [8]OfferCard
	for o.NumCards < OfferCards {
		// The kinds of card by OfferKind, and the catalysts p lacks in the slot of the heal card, which never rolls.
		var ws [OfferHeal + 1]float64
		some := false
		for k := OfferWeapon; k < OfferHeal; k++ {
			if len(w.offerOptions(p, o, k, opts[:0])) > 0 {
				ws[k] = od.Weights.Of(k)
				some = some || ws[k] > 0
			}
		}
		if w.evolutionsShow() && len(w.catalystOptions(p, o, opts[:0])) > 0 {
			ws[OfferHeal] = od.Catalyst
			some = some || ws[OfferHeal] > 0
		}
		if !some {
			break
		}
		k := OfferKind(w.offerRand.WeightedIndex(ws[:]))
		var list []OfferCard
		if k == OfferHeal {
			list = w.catalystOptions(p, o, opts[:0])
		} else {
			list = w.offerOptions(p, o, k, opts[:0])
		}
		o.Cards[o.NumCards] = list[w.offerRand.Intn(len(list))]
		o.NumCards++
	}
	if o.NumCards < OfferCards {
		o.Cards[o.NumCards] = OfferCard{Kind: OfferHeal}
		o.NumCards++
	}
	p.NumOffers++
	w.emit(Event{Kind: EventOffer, Source: p.ID, Pos: p.Pos, Level: p.NumOffers})
}

// armoryOffer queues for p an offer of new weapon kinds only (EventArmory): up to OfferCards of the kinds it lacks, drawn from the offer stream, while it has a free slot.
func (w *World) armoryOffer(p *player) {
	if p.NumOffers >= MaxOffers {
		return
	}
	o := &p.Offers[p.NumOffers]
	*o = Offer{}
	var opts [8]OfferCard
	list := w.offerOptions(p, o, OfferWeapon, opts[:0])
	if len(list) == 0 {
		return
	}
	for len(list) > 0 && o.NumCards < OfferCards {
		i := w.offerRand.Intn(len(list))
		o.Cards[o.NumCards] = list[i]
		o.NumCards++
		list = slices.Delete(list, i, i+1)
	}
	p.NumOffers++
	w.emit(Event{Kind: EventOffer, Source: p.ID, Pos: p.Pos, Level: p.NumOffers})
}

// OfferChest gives player id the offer a chest gives, as if it had opened one, for tools and tests that set a scene up. It reports false for a missing or fallen player, or one with MaxOffers waiting.
func (w *World) OfferChest(id PlayerID) bool {
	p := w.playerByID(id)
	if p == nil || !p.Alive || p.NumOffers >= MaxOffers {
		return false
	}
	w.offer(p)
	return true
}

// evolutionsShow reports whether offers hold evolutions, and the catalysts of the weapons at Data.Pickups.Offers.CatalystLevel or above, by now.
func (w *World) evolutionsShow() bool {
	return w.Seconds() >= w.data.Pickups.Offers.EvolveSeconds
}

// hidesCatalyst reports whether an offer for p must leave out card c: the catalyst a weapon of p at Data.Pickups.Offers.CatalystLevel or above still lacks, before evolutions show.
func (w *World) hidesCatalyst(p *player, c OfferCard) bool {
	if w.evolutionsShow() {
		return false
	}
	_, ok := w.data.CatalystFor(&p.PlayerState, c, w.data.Pickups.Offers.CatalystLevel)
	return ok
}

// catalystOptions appends to dst the boost and passive cards offer o does not hold yet that are the catalyst a weapon of p at Data.Pickups.Offers.CatalystLevel or above still lacks.
func (w *World) catalystOptions(p *player, o *Offer, dst []OfferCard) []OfferCard {
	n := len(dst)
	dst = w.offerOptions(p, o, OfferBoost, dst)
	dst = w.offerOptions(p, o, OfferPassive, dst)
	keep := dst[:n]
	for _, c := range dst[n:] {
		if _, ok := w.data.CatalystFor(&p.PlayerState, c, w.data.Pickups.Offers.CatalystLevel); ok {
			keep = append(keep, c)
		}
	}
	return keep
}

// offerOptions appends to dst the cards of kind k that p could take and that offer o does not hold yet.
func (w *World) offerOptions(p *player, o *Offer, k OfferKind, dst []OfferCard) []OfferCard {
	add := func(c OfferCard) {
		if w.hidesCatalyst(p, c) {
			return
		}
		for _, h := range o.CardList() {
			if h == c {
				return
			}
		}
		dst = append(dst, c)
	}
	switch k {
	case OfferWeapon:
		if p.NumWeapons < w.data.Player.MaxWeapons {
			for wk := WeaponKind(0); wk < NumWeaponKinds; wk++ {
				if p.Level(wk) == 0 {
					add(OfferCard{Kind: k, Weapon: wk})
				}
			}
		}
	case OfferLevel:
		for _, ws := range p.WeaponList() {
			if ws.Level < MaxLevel {
				add(OfferCard{Kind: k, Weapon: ws.Kind})
			}
		}
	case OfferBoost:
		for b := BoostKind(0); b < NumBoostKinds; b++ {
			if p.Boosts[b] < w.data.Pickups.Boosts.Boost(b).Max {
				add(OfferCard{Kind: k, Pickup: PickupMight + PickupKind(b)})
			}
		}
	case OfferPassive:
		for pk := PassiveKind(0); pk < NumPassiveKinds; pk++ {
			if p.Passives[pk] < w.data.Pickups.Passives.Passive(pk).Max {
				add(OfferCard{Kind: k, Pickup: PickupVigor + PickupKind(pk)})
			}
		}
	}
	return dst
}

// choose gives p card n (from 1) of its first offer waiting and drops that offer from the queue; it does nothing without an offer waiting or past the offer's cards. The card applies as its pickup would: a new weapon kind joins at level 1 (or, should p own it or have no free slot by now, raises a weapon as a dropped weapon does), a level raises its weapon, a boost or passive adds its stack, each healing like a rune shard instead once at its most.
func (w *World) choose(p *player, n int) {
	if p.NumOffers == 0 || n < 1 || n > p.Offers[0].NumCards {
		return
	}
	c := p.Offers[0].Cards[n-1]
	copy(p.Offers[:], p.Offers[1:p.NumOffers])
	p.NumOffers--
	p.Offers[p.NumOffers] = Offer{}
	switch c.Kind {
	case OfferWeapon:
		w.applyWeaponPickup(p, c.Weapon, 1)
	case OfferLevel:
		for s := 0; s < p.NumWeapons; s++ {
			if p.Weapons[s].Kind == c.Weapon {
				w.raise(p, s, p.Weapons[s].Level+1)
			}
		}
	case OfferBoost:
		if b, ok := c.Pickup.Boost(); ok {
			w.boost(p, b, c.Pickup)
		}
	case OfferPassive:
		if k, ok := c.Pickup.Passive(); ok {
			w.passive(p, k, c.Pickup)
		}
	case OfferHeal:
		w.heal(p, w.data.Pickups.Offers.Heal)
	case OfferEvolve:
		// An evolve card of an older offer may have been taken already, by the offer before it; then it heals as a card at its most does.
		for s := 0; s < p.NumWeapons; s++ {
			if p.Weapons[s].Kind == c.Weapon && w.data.CanEvolve(&p.PlayerState, p.Weapons[s]) {
				w.evolve(p, s)
				return
			}
		}
		w.heal(p, w.data.Pickups.CandyHeal)
	}
}

// recommendPicks is how RecommendedCard rates the cards of an offer: an evolution first, then a new weapon kind, then a boost for every weapon, then a level, then a passive item; a boost or passive that is the catalyst a weapon at recommendCatalyst or above still lacks, and a level that brings a weapon holding its catalyst to MaxLevel, rate recommendCatalystPick, ahead of the other boosts, levels and passives; the heal card only below recommendHeal of the player's health, where it comes first.
var recommendPicks = [...]float64{OfferEvolve: 4.5, OfferWeapon: 4, OfferBoost: 3, OfferLevel: 2, OfferPassive: 1, OfferHeal: 0}

const (
	// recommendHeal is the share of its health below which RecommendedCard takes the heal card first.
	recommendHeal = 0.5
	// recommendCatalyst is the level from which a weapon's catalyst rates recommendCatalystPick.
	recommendCatalyst     = 6
	recommendCatalystPick = 3.5
)

// RecommendedCard is the card (from 1) of player p's first offer waiting that a player who does not choose would do well to take, 0 without an offer: the best by recommendPicks, the heal card first below recommendHeal of its health, the first card on a tie. It depends on the player's state and the data alone, so the hero's offer screen marks it and takes it when its time runs out, and the scripted fighter of the balance tests takes it every time.
func RecommendedCard(d *Data, p PlayerState) int {
	if p.NumOffers == 0 {
		return 0
	}
	best, choice := -1.0, 0
	for i, c := range p.Offers[0].CardList() {
		v := recommendPicks[c.Kind]
		if c.Kind == OfferHeal && p.HP < recommendHeal*p.MaxHP {
			v = 5
		}
		if c.Kind == OfferBoost || c.Kind == OfferPassive || c.Kind == OfferLevel {
			if _, ok := d.CatalystFor(&p, c, recommendCatalyst); ok {
				v = recommendCatalystPick
			}
		}
		if v > best {
			best, choice = v, i+1
		}
	}
	return choice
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
	// Offers still waiting go with the fallen player.
	t.Offers, t.NumOffers = [MaxOffers]Offer{}, 0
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
