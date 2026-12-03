package sim

// grantWeapon adds a weapon kind to p at level (clamped to [1, MaxLevel]) and lays out its items. It returns the slot, or -1 when p has no free slot or already owns the kind.
func (w *World) grantWeapon(p *player, k WeaponKind, level int) int {
	if p.NumWeapons >= w.data.Player.MaxWeapons || p.Level(k) > 0 {
		return -1
	}
	level = min(max(level, 1), MaxLevel)
	s := p.NumWeapons
	p.Weapons[s] = WeaponState{Kind: k, Level: level}
	rt := &p.rt[s]
	*rt = weaponRuntime{}
	// Spread the starting phases so a new weapon does not line up with the others.
	rt.phase = wrapAngle(float64(s) * 1.9)
	lv := w.stats(p, s)
	rt.zapTicks = int(lv.ZapInterval * w.t.rate)
	p.NumWeapons++
	w.layoutWeapon(p, s)
	w.updatePower(p)
	return s
}

// setLevel changes a weapon's level and lays out its items again; new items appear without a trail.
// stats returns what p's weapon in slot does now, with p's boosts and its Might (Data.PlayerStats).
func (w *World) stats(p *player, slot int) WeaponLevel {
	lv := w.data.Stats(p.Weapons[slot], p.Boosts)
	lv.Damage *= p.mods.damage
	lv.ZapDamage *= p.mods.damage
	return lv
}

func (w *World) setLevel(p *player, slot, level int) {
	p.Weapons[slot].Level = min(max(level, 1), MaxLevel)
	w.layoutWeapon(p, slot)
	w.updatePower(p)
}

// updatePower sums p's power, each weapon's level and an evolved one's EvolvedLevel (WeaponState.Power), and keeps the most powerful weapon p has held.
func (w *World) updatePower(p *player) {
	power := 0
	for _, ws := range p.Weapons[:p.NumWeapons] {
		power += ws.Power()
		if ws.Power() > p.BestWeapon.Power() {
			p.BestWeapon = WeaponState{Kind: ws.Kind, Level: ws.Level, Evolved: ws.Evolved}
		}
	}
	p.Power = power
}

// itemOffset returns the offset of item i of n from the owner at the given phase and radius, and its angle.
func itemOffset(phase float64, i, n int, radius float64) (Vec, float64) {
	a := phase + float64(i)*twoPi/float64(n)
	s, c := sincos(a)
	return Vec{float64(c * radius), float64(s * radius)}, a
}

// orbitRadius returns the current orbit radius of a weapon, pulsing for the yoyo.
func orbitRadius(lv *WeaponLevel, rt *weaponRuntime) float64 {
	r := lv.Radius
	if lv.Pulse > 0 {
		s, _ := sincos(rt.pulse)
		r += float64(lv.Pulse * s)
	}
	return r
}

// layoutWeapon places a weapon's items at its current phase without moving the old positions into prev, except for items that did not exist before.
func (w *World) layoutWeapon(p *player, slot int) {
	rt := &p.rt[slot]
	lv := w.stats(p, slot)
	r := orbitRadius(&lv, rt)
	for i := 0; i < lv.Count; i++ {
		off, _ := itemOffset(rt.phase, i, lv.Count, r)
		rt.pos[i] = p.Pos.Add(off)
		if i >= rt.items {
			rt.prev[i] = rt.pos[i]
			rt.cool[i] = [hitSlots]hitMark{}
			rt.broken[i] = 0
		}
	}
	rt.items = lv.Count
}

// advanceWeapons spins every weapon one tick and moves its items.
func (w *World) advanceWeapons() {
	dt := w.t.dt
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		for s := 0; s < p.NumWeapons; s++ {
			ws := &p.Weapons[s]
			rt := &p.rt[s]
			lv := w.stats(p, s)
			dir := 1.0
			if ws.ReverseTicks > 0 {
				dir = -1
				ws.ReverseTicks--
			}
			switch {
			case rt.hold > 0:
				// A gravity wheel holding at the outer end of its pulse neither spins nor pulses (stepVortex pulls and grinds meanwhile).
				rt.hold--
			default:
				rt.phase = wrapAngle(rt.phase + float64(dir*lv.Speed)*dt)
				if lv.Pulse > 0 {
					before := rt.pulse
					rt.pulse = wrapAngle(rt.pulse + float64(lv.PulseSpeed*dt))
					if e := &w.data.c.evolutions[ws.Kind]; ws.Evolved && e.ok && e.pattern == KindVortex && before < halfPi && rt.pulse >= halfPi {
						rt.pulse, rt.hold, rt.grind = halfPi, e.hold, 0
					}
				}
			}
			r := orbitRadius(&lv, rt)
			for i := 0; i < lv.Count; i++ {
				off, _ := itemOffset(rt.phase, i, lv.Count, r)
				if i < rt.items {
					rt.prev[i] = rt.pos[i]
				}
				rt.pos[i] = p.Pos.Add(off)
				if i >= rt.items {
					rt.prev[i] = rt.pos[i]
					rt.broken[i] = 0
				}
				if rt.broken[i] > 0 {
					rt.broken[i]--
				}
			}
			rt.items = lv.Count
		}
	}
}

// collectItems lists every alive player's whole items in player and slot order, and apart from them the shattered ones growing back.
func (w *World) collectItems() {
	w.items = w.items[:0]
	w.regrowing = w.regrowing[:0]
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		for s := 0; s < p.NumWeapons; s++ {
			ws := &p.Weapons[s]
			rt := &p.rt[s]
			lv := w.stats(p, s)
			for i := 0; i < rt.items; i++ {
				// A comet in flight has left the orbit; collectEffects shows it.
				if c := &p.comets[i]; c.active && c.slot == s {
					continue
				}
				_, a := itemOffset(rt.phase, i, rt.items, 1)
				st := ItemState{
					Owner: p.ID, Slot: s, Index: i, Kind: ws.Kind, Level: ws.Level, Evolved: ws.Evolved,
					Pos: rt.pos[i], Prev: rt.prev[i], Radius: lv.Size, Angle: a,
				}
				if rt.broken[i] > 0 {
					st.Regrow = 1 - float64(rt.broken[i])/float64(w.t.regrow)
					w.regrowing = append(w.regrowing, st)
					continue
				}
				w.items = append(w.items, item{owner: pi, ItemState: st})
			}
		}
	}
}

// cooling reports whether item i of rt hit key less than the hit cooldown ago, and if not, records a hit now.
func (rt *weaponRuntime) cooling(i int, key uint32, now, cooldown int64) bool {
	marks := &rt.cool[i]
	oldest := 0
	for j := range marks {
		if marks[j].key == key && marks[j].until > now {
			return true
		}
		if marks[j].until < marks[oldest].until {
			oldest = j
		}
	}
	marks[oldest] = hitMark{key: key, until: now + cooldown}
	return false
}

// weaponHits applies contact damage from every item to monsters and other players.
func (w *World) weaponHits() {
	for ii := range w.items {
		it := &w.items[ii]
		owner := &w.players[it.owner]
		if !owner.Alive {
			continue
		}
		rt := &owner.rt[it.Slot]
		lv := w.stats(owner, it.Slot)
		w.buf = w.monsterHash.QueryCircle(point(it.Pos), float32(it.Radius), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			if !m.alive {
				continue
			}
			rr := it.Radius + m.Radius
			if it.Pos.DistSq(m.Pos) >= rr*rr {
				continue
			}
			if rt.cooling(it.Index, uint32(m.ID), w.tick, w.t.hitCooldown) {
				continue
			}
			w.hitMonster(int(mi), lv.Damage, owner, it.Kind, lv.Knockback, lv.Shake, owner.Pos)
		}
		w.buf = w.playerHash.QueryCircle(point(it.Pos), float32(it.Radius), w.buf[:0])
		for _, pj := range w.buf {
			if int(pj) == it.owner {
				continue
			}
			t := &w.players[pj]
			if !t.Alive || t.InvulnTicks > 0 {
				continue
			}
			rr := it.Radius + t.Radius
			if it.Pos.DistSq(t.Pos) >= rr*rr {
				continue
			}
			if rt.cooling(it.Index, uint32(t.ID)|playerKeyBit, w.tick, w.t.hitCooldown) {
				continue
			}
			c := &w.data.Combat
			w.hitPlayer(int(pj), float64(lv.Damage*c.PvPDamageScale), owner, it.Kind, float64(lv.Knockback*c.PvPKnockbackScale), lv.Shake, owner.Pos, 0)
		}
	}
}

// wholeItems counts the items of p's weapon in slot that are not shattered.
func wholeItems(p *player, slot int) int {
	rt := &p.rt[slot]
	n := 0
	for i := 0; i < rt.items; i++ {
		if rt.broken[i] == 0 {
			n++
		}
	}
	return n
}

// clashes settles weapon items of different players that touch, by their weapons' levels: items of the same level bounce off each other, and a higher-level item shatters a lower-level one, unless it is the last whole item of its weapon, which bounces instead.
func (w *World) clashes() {
	c := &w.data.Combat
	for ii := range w.items {
		a := &w.items[ii]
		w.buf = w.itemHash.QueryCircle(point(a.Pos), float32(a.Radius), w.buf[:0])
		for _, jj := range w.buf {
			if int(jj) <= ii {
				continue
			}
			b := &w.items[jj]
			if b.owner == a.owner {
				continue
			}
			rr := a.Radius + b.Radius
			if a.Pos.DistSq(b.Pos) >= rr*rr {
				continue
			}
			pa, pb := &w.players[a.owner], &w.players[b.owner]
			wa, wb := &pa.Weapons[a.Slot], &pb.Weapons[b.Slot]
			if !pa.Alive || !pb.Alive || wa.ReverseTicks > 0 || wb.ReverseTicks > 0 {
				continue
			}
			// A dash breaks a guard: for a moment from a dash's start the dasher's weapons pass the other's without a bounce, so a dash carries an orbit onto a rival that keeps away, and a rival dashing away is not knocked back into it.
			if w.data.BreaksGuard(&pa.PlayerState) || w.data.BreaksGuard(&pb.PlayerState) {
				continue
			}
			if a.Level != b.Level {
				strong, weak := a, b
				if a.Level < b.Level {
					strong, weak = b, a
				}
				if pw := &w.players[weak.owner]; wholeItems(pw, weak.Slot) > 1 {
					w.shatter(strong, weak)
					continue
				}
			}
			// The whole weapon set of both players reverses, not only the two weapons that touched.
			for s := 0; s < pa.NumWeapons; s++ {
				pa.Weapons[s].ReverseTicks = w.t.clash
			}
			for s := 0; s < pb.NumWeapons; s++ {
				pb.Weapons[s].ReverseTicks = w.t.clash
			}
			n := pb.Pos.Sub(pa.Pos).Normalize()
			if n == (Vec{}) {
				n = Vec{1, 0}
			}
			pa.Vel = pa.Vel.AddScaled(n, -c.ClashKnockback)
			pb.Vel = pb.Vel.AddScaled(n, c.ClashKnockback)
			w.emit(Event{Kind: EventClash, Source: pa.ID, Other: pb.ID, Pos: a.Pos.Lerp(b.Pos, 0.5), Weapon: a.Kind, Level: a.Level})
		}
	}
}

// shatter breaks the weaker item, which grows back after Data.Combat.ShatterRegrowSeconds. The stronger weapon spins on; the weaker player's whole weapon set reverses, as in a bounce, which keeps its other items from meeting another weapon until it turns back, and the weaker player alone is knocked back.
func (w *World) shatter(strong, weak *item) {
	ps, pw := &w.players[strong.owner], &w.players[weak.owner]
	pw.rt[weak.Slot].broken[weak.Index] = w.t.regrow
	for s := 0; s < pw.NumWeapons; s++ {
		pw.Weapons[s].ReverseTicks = w.t.clash
	}
	n := pw.Pos.Sub(ps.Pos).Normalize()
	if n == (Vec{}) {
		n = Vec{1, 0}
	}
	pw.Vel = pw.Vel.AddScaled(n, w.data.Combat.ClashKnockback)
	w.emit(Event{Kind: EventShatter, Source: ps.ID, Other: pw.ID, Pos: weak.Pos, Weapon: strong.Kind, Level: strong.Level, OtherWeapon: weak.Kind, OtherLevel: weak.Level})
}

// zaps lets every zapping weapon strike when its interval comes round.
func (w *World) zaps() {
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		for s := 0; s < p.NumWeapons; s++ {
			ws := &p.Weapons[s]
			lv := w.stats(p, s)
			if lv.ZapInterval <= 0 {
				continue
			}
			rt := &p.rt[s]
			rt.zapTicks--
			if rt.zapTicks > 0 {
				continue
			}
			rt.zapTicks = max(1, int(lv.ZapInterval*w.t.rate))
			e := &w.data.c.evolutions[ws.Kind]
			fields := ws.Evolved && e.ok && e.pattern == KindTempest
			for i := 0; i < rt.items; i++ {
				ev := w.zap(pi, rt.pos[i], ws.Kind, &lv)
				if fields {
					// A tempest's every strike leaves a static field where it struck.
					for _, at := range ev.Chain[:ev.ChainN] {
						p.addField(at, w.tick)
					}
				}
			}
		}
	}
}

// zap strikes the enemy nearest to from within the zap range, then chains to the nearest enemies not yet struck, and returns the EventZap it emitted (ChainN 0 when it struck nothing).
func (w *World) zap(pi int, from Vec, kind WeaponKind, lv *WeaponLevel) Event {
	p := &w.players[pi]
	ev := Event{Kind: EventZap, Source: p.ID, Pos: from, Weapon: kind, Level: p.Level(kind)}
	at, radius := from, lv.ZapRange
	for n := 0; n <= lv.ZapChain; n++ {
		ref, idx, pos, ok := w.nearestEnemy(pi, at, radius, &ev)
		if !ok {
			break
		}
		ev.Chain[ev.ChainN] = pos
		ev.ChainRefs[ev.ChainN] = ref
		ev.ChainN++
		if ref.Kind == RefMonster {
			w.hitMonster(idx, lv.ZapDamage, p, kind, lv.Knockback, false, at)
		} else {
			c := &w.data.Combat
			w.hitPlayer(idx, float64(lv.ZapDamage*c.PvPDamageScale), p, kind, float64(lv.Knockback*c.PvPKnockbackScale), false, at, 0)
		}
		at, radius = pos, lv.ChainRange
		if radius <= 0 {
			break
		}
	}
	if ev.ChainN > 0 {
		w.emit(ev)
	}
	return ev
}

// nearestEnemy finds the alive monster or other vulnerable player nearest to at within radius that the zap has not struck yet.
func (w *World) nearestEnemy(pi int, at Vec, radius float64, ev *Event) (Ref, int, Vec, bool) {
	best := radius * radius
	var ref Ref
	idx := -1
	var pos Vec
	struck := func(r Ref) bool {
		for _, c := range ev.ChainRefs[:ev.ChainN] {
			if c == r {
				return true
			}
		}
		return false
	}
	w.buf2 = w.monsterHash.QueryCircle(point(at), float32(radius), w.buf2[:0])
	for _, mi := range w.buf2 {
		m := &w.monsters[mi]
		if !m.alive || struck(MonsterRef(m.ID)) {
			continue
		}
		if d := at.DistSq(m.Pos); d <= best {
			best, ref, idx, pos = d, MonsterRef(m.ID), int(mi), m.Pos
		}
	}
	w.buf2 = w.playerHash.QueryCircle(point(at), float32(radius), w.buf2[:0])
	for _, pj := range w.buf2 {
		t := &w.players[pj]
		if int(pj) == pi || !t.Alive || t.InvulnTicks > 0 || struck(PlayerRef(t.ID)) {
			continue
		}
		if d := at.DistSq(t.Pos); d < best {
			best, ref, idx, pos = d, PlayerRef(t.ID), int(pj), t.Pos
		}
	}
	return ref, idx, pos, idx >= 0
}

// hitMonster damages a monster, knocks it away from from and handles its defeat.
func (w *World) hitMonster(mi int, dmg float64, src *player, kind WeaponKind, knockback float64, heavy bool, from Vec) {
	m := &w.monsters[mi]
	if m.Kind == w.cc.finalKind {
		// The starlight of the altars a student lit cuts through the eclipse colossus.
		dmg = float64(dmg * w.data.StarlightScale(src.Starlight))
	}
	before := m.HP
	m.HP -= dmg
	m.HitFlashTicks = w.t.hitFlash
	n := m.Pos.Sub(from).Normalize()
	if n == (Vec{}) {
		n = Vec{0, -1}
	}
	m.Vel = m.Vel.AddScaled(n, knockback/m.mass)
	w.emit(Event{Kind: EventHit, Source: src.ID, Target: MonsterRef(m.ID), Pos: m.Pos, Amount: dmg, Weapon: kind, Level: src.Level(kind), Heavy: heavy, Monster: m.Kind})
	if m.HP <= 0 {
		w.killMonster(mi, src)
		return
	}
	w.splitAt(mi, before)
}

// hitPlayer damages player pj and knocks it away from from. src is the attacking player, or nil when the monster attacker hit it.
func (w *World) hitPlayer(pj int, dmg float64, src *player, kind WeaponKind, knockback float64, heavy bool, from Vec, attacker MonsterID) {
	t := &w.players[pj]
	if w.won && t.ID == w.human {
		// A won run is over for the hero: nothing hurts them any more.
		return
	}
	dmg *= 1 - w.data.PassiveTotal(PassiveGuard, t.Passives[PassiveGuard])
	t.HP -= dmg
	t.HitFlashTicks = w.t.hitFlash
	n := t.Pos.Sub(from).Normalize()
	if n == (Vec{}) {
		n = Vec{0, -1}
	}
	t.Vel = t.Vel.AddScaled(n, knockback)
	ev := Event{Kind: EventHit, Attacker: attacker, Target: PlayerRef(t.ID), Pos: t.Pos, Amount: dmg, Weapon: kind, Heavy: heavy}
	if src != nil {
		ev.Source = src.ID
		ev.Level = src.Level(kind)
	}
	w.emit(ev)
	if t.HP <= 0 {
		w.killPlayer(pj, src, attacker)
	}
}
