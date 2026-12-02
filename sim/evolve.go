package sim

// Fixed storage of the evolved patterns, so a step allocates nothing.
const (
	// tideHits is how many targets one tide wave remembers having struck; a wave that reaches more strikes no more.
	tideHits = 128
	// maxFields is how many of a player's tempest fields stand at once; a new one takes the place of the oldest.
	maxFields = 64
)

// cometState is a player's comet: the item Index of the weapon in Slot, detached from its orbit while Active. It flies along dir until it has flown the pattern's range or pierced its last target, then flies back to its place in the orbit over the pattern's return ticks, back counting them.
type cometState struct {
	active      bool
	slot, index int
	pos, prev   Vec
	dir, turn   Vec
	flown       float64
	back        int
	n           int
	hits        [MaxPierce]uint32
}

// tideState is a player's tide wave: rings around centres growing from tick start, and the targets the wave has struck.
type tideState struct {
	active  bool
	start   int64
	n       int
	centres [MaxItems]Vec
	nHits   int
	hits    [tideHits]uint32
}

// meteorState is a player's meteor on its way: it marked pos on tick start and lands there on tick tick.
type meteorState struct {
	active      bool
	pos         Vec
	start, tick int64
}

// fieldState is one tempest field: it stands at pos from tick start.
type fieldState struct {
	pos   Vec
	start int64
}

// EffectKind is what an evolved pattern's effect is.
type EffectKind uint8

// Effect kinds.
const (
	// EffectComet is a comet item in flight from Prev to Pos along Dir, Returning once it flies back; Radius is the item's size.
	EffectComet EffectKind = iota + 1
	// EffectWave is one ring of a tide wave around Pos, growing from nothing on tick Start to Radius on tick Tick.
	EffectWave
	// EffectVortex is a gravity wheel's item holding at Pos (from Prev), pulling what is within Radius, from tick Start to tick Tick.
	EffectVortex
	// EffectMeteor is a meteor marked at Pos on tick Start that lands on tick Tick, striking within Radius.
	EffectMeteor
	// EffectField is a tempest's static field of Radius at Pos, from tick Start to tick Tick.
	EffectField
)

// EffectState is one effect of an evolved pattern on show, for the view: Owner's evolved Weapon made it.
type EffectState struct {
	Kind        EffectKind
	Owner       PlayerID
	Weapon      WeaponKind
	Pos, Prev   Vec
	Dir         Vec
	Radius      float64
	Start, Tick int64
	Returning   bool
}

// evolve evolves p's weapon in slot: it keeps its level and slot, its items lay out from its evolution's base row, and its pattern starts on the next step.
func (w *World) evolve(p *player, slot int) {
	ws := &p.Weapons[slot]
	ws.Evolved = true
	rt := &p.rt[slot]
	rt.evoTicks, rt.hold, rt.grind = 0, 0, 0
	lv := w.stats(p, slot)
	if lv.ZapInterval > 0 {
		rt.zapTicks = min(rt.zapTicks, int(lv.ZapInterval*w.t.rate))
	}
	w.layoutWeapon(p, slot)
	w.updatePower(p)
	w.emit(Event{Kind: EventEvolve, Source: p.ID, Pos: p.Pos, Weapon: ws.Kind, Level: ws.Level})
}

// damageBoost is the factor p's damage boost raises damage by.
func (w *World) damageBoost(p *player) float64 {
	b := w.data.Pickups.Boosts.Damage
	return 1 + b.Step*float64(min(p.Boosts[BoostDamage], b.Max))
}

// updateEvolutions runs the evolved weapons' patterns for one step: comets fly, tide waves spread, gravity wheels pull and grind, meteors fall and tempest fields crackle. Vortex holds are counted in advanceWeapons, and tempest fields placed in zap.
func (w *World) updateEvolutions() {
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		for s := 0; s < p.NumWeapons; s++ {
			ws := &p.Weapons[s]
			if !ws.Evolved {
				continue
			}
			e := &w.data.c.evolutions[ws.Kind]
			if !e.ok {
				continue
			}
			pt := &w.data.Evolutions[e.index].Pattern
			lv := w.stats(p, s)
			switch e.pattern {
			case KindComet:
				w.stepComet(pi, s, e, pt, &lv)
			case KindTide:
				w.stepTide(pi, s, e, pt)
			case KindVortex:
				w.stepVortex(pi, s, e, pt, &lv)
			case KindMeteor:
				w.stepMeteor(pi, s, e, pt)
			case KindTempest:
				w.stepFields(pi, ws.Kind, e, pt)
			}
		}
	}
}

// struck reports whether key is among hits, and records it when it is not and there is room.
func struck(hits []uint32, n *int, key uint32) bool {
	for _, h := range hits[:*n] {
		if h == key {
			return true
		}
	}
	if *n < len(hits) {
		hits[*n] = key
		*n++
		return false
	}
	return true
}

// nearestMonster returns the index of the alive monster whose centre is nearest at within radius, or -1.
func (w *World) nearestMonster(at Vec, radius float64) int {
	best, idx := radius*radius, -1
	w.buf2 = w.monsterHash.QueryCircle(point(at), float32(radius), w.buf2[:0])
	for _, mi := range w.buf2 {
		m := &w.monsters[mi]
		if !m.alive {
			continue
		}
		if d := at.DistSq(m.Pos); d <= best {
			best, idx = d, int(mi)
		}
	}
	return idx
}

// stepComet launches p's comet when its interval comes round and a monster is within range, and moves one in flight: out along its line, striking each target it passes once, then back to its place in the orbit.
func (w *World) stepComet(pi, s int, e *evolution, pt *PatternData, lv *WeaponLevel) {
	p := &w.players[pi]
	c := &p.comet
	rt := &p.rt[s]
	if !c.active {
		if rt.evoTicks--; rt.evoTicks > 0 {
			return
		}
		mi := w.nearestMonster(p.Pos, pt.Range)
		if mi < 0 {
			rt.evoTicks = 0
			return
		}
		target := w.monsters[mi].Pos
		best, bestD := -1, 0.0
		for i := 0; i < rt.items; i++ {
			if rt.broken[i] > 0 {
				continue
			}
			if d := rt.pos[i].DistSq(target); best < 0 || d < bestD {
				best, bestD = i, d
			}
		}
		if best < 0 {
			rt.evoTicks = 0
			return
		}
		rt.evoTicks = e.interval
		dir := target.Sub(rt.pos[best]).Normalize()
		if dir == (Vec{}) {
			dir = Vec{1, 0}
		}
		*c = cometState{active: true, slot: s, index: best, pos: rt.pos[best], prev: rt.pos[best], dir: dir}
	}
	c.prev = c.pos
	if c.back > 0 {
		c.pos = c.turn.Lerp(rt.pos[c.index], float64(c.back)/float64(e.ret))
		if c.back++; c.back > e.ret {
			c.active = false
		}
		return
	}
	step := float64(pt.Speed * w.t.dt)
	c.pos = c.pos.AddScaled(c.dir, step)
	c.flown += step
	dmg := float64(lv.Damage * pt.DamageScale)
	from := c.pos.Sub(c.dir)
	w.buf = w.monsterHash.QueryCircle(point(c.pos), float32(lv.Size), w.buf[:0])
	for _, mi := range w.buf {
		if c.n >= pt.Pierce {
			break
		}
		m := &w.monsters[mi]
		rr := lv.Size + m.Radius
		if !m.alive || c.pos.DistSq(m.Pos) >= rr*rr || struck(c.hits[:pt.Pierce], &c.n, uint32(m.ID)) {
			continue
		}
		w.hitMonster(int(mi), dmg, p, p.Weapons[s].Kind, lv.Knockback, lv.Shake, from)
	}
	w.buf = w.playerHash.QueryCircle(point(c.pos), float32(lv.Size), w.buf[:0])
	for _, pj := range w.buf {
		if c.n >= pt.Pierce {
			break
		}
		t := &w.players[pj]
		rr := lv.Size + t.Radius
		if int(pj) == pi || !t.Alive || t.InvulnTicks > 0 || c.pos.DistSq(t.Pos) >= rr*rr || struck(c.hits[:pt.Pierce], &c.n, uint32(t.ID)|playerKeyBit) {
			continue
		}
		cb := &w.data.Combat
		w.hitPlayer(int(pj), float64(dmg*cb.PvPDamageScale), p, p.Weapons[s].Kind, float64(lv.Knockback*cb.PvPKnockbackScale), lv.Shake, from, 0)
	}
	if c.flown >= pt.Range || c.n >= pt.Pierce {
		c.back, c.turn = 1, c.pos
	}
}

// stepTide sends out p's tide wave when its interval comes round, one ring around each whole item, and grows the wave's rings, striking each target a ring reaches once a wave.
func (w *World) stepTide(pi, s int, e *evolution, pt *PatternData) {
	p := &w.players[pi]
	td := &p.tide
	rt := &p.rt[s]
	if rt.evoTicks--; rt.evoTicks <= 0 {
		rt.evoTicks = e.interval
		*td = tideState{active: true, start: w.tick}
		for i := 0; i < rt.items; i++ {
			if rt.broken[i] == 0 {
				td.centres[td.n] = rt.pos[i]
				td.n++
			}
		}
	}
	if !td.active {
		return
	}
	age := w.tick - td.start + 1
	r := float64(pt.Radius * min(1, float64(age)/float64(e.expand)))
	dmg := float64(pt.Damage * w.damageBoost(p))
	cb := &w.data.Combat
	kind := p.Weapons[s].Kind
	for _, at := range td.centres[:td.n] {
		w.buf = w.monsterHash.QueryCircle(point(at), float32(r), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			rr := r + m.Radius
			if !m.alive || at.DistSq(m.Pos) > rr*rr || struck(td.hits[:], &td.nHits, uint32(m.ID)) {
				continue
			}
			// The wave pushes as if the target weighed no more than MassCap, so it moves even a heavy elite.
			kb := float64(pt.Knockback * m.mass / min(m.mass, pt.MassCap))
			w.hitMonster(int(mi), dmg, p, kind, kb, false, at)
		}
		w.buf = w.playerHash.QueryCircle(point(at), float32(r), w.buf[:0])
		for _, pj := range w.buf {
			t := &w.players[pj]
			rr := r + t.Radius
			if int(pj) == pi || !t.Alive || t.InvulnTicks > 0 || at.DistSq(t.Pos) > rr*rr || struck(td.hits[:], &td.nHits, uint32(t.ID)|playerKeyBit) {
				continue
			}
			w.hitPlayer(int(pj), float64(dmg*cb.PvPDamageScale), p, kind, float64(pt.Knockback*cb.PvPKnockbackScale), false, at, 0)
		}
	}
	if age >= int64(e.expand) {
		td.active = false
	}
}

// stepVortex pulls and grinds while p's gravity wheel holds at the outer end of its pulse (advanceWeapons counts the hold): monsters that are not bosses within the pattern's radius of an item drift towards it, and every Every the monsters within its grind radius take the weapon's damage. Players are never pulled.
func (w *World) stepVortex(pi, s int, e *evolution, pt *PatternData, lv *WeaponLevel) {
	p := &w.players[pi]
	rt := &p.rt[s]
	if rt.hold <= 0 {
		return
	}
	pull := float64(pt.Pull * w.t.dt)
	for i := 0; i < rt.items; i++ {
		if rt.broken[i] > 0 {
			continue
		}
		at := rt.pos[i]
		w.buf = w.monsterHash.QueryCircle(point(at), float32(pt.Radius), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			if !m.alive || m.Boss {
				continue
			}
			d := at.Dist(m.Pos)
			if d > pt.Radius+m.Radius || d <= lv.Size {
				continue
			}
			m.Pos = m.Pos.MoveTowards(at, min(pull, d-lv.Size))
		}
	}
	if rt.grind--; rt.grind > 0 {
		return
	}
	rt.grind = e.every
	kind := p.Weapons[s].Kind
	for i := 0; i < rt.items; i++ {
		if rt.broken[i] > 0 {
			continue
		}
		at := rt.pos[i]
		w.buf = w.monsterHash.QueryCircle(point(at), float32(pt.GrindRadius), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			rr := pt.GrindRadius + m.Radius
			if !m.alive || at.DistSq(m.Pos) > rr*rr {
				continue
			}
			w.hitMonster(int(mi), lv.Damage, p, kind, 0, false, at)
		}
	}
}

// stepMeteor lands p's meteor when its telegraph is over, striking everything within its radius, and marks the next when the interval comes round: the monster with the most health within range of p, or, with none, the next step tries again.
func (w *World) stepMeteor(pi, s int, e *evolution, pt *PatternData) {
	p := &w.players[pi]
	mt := &p.meteor
	rt := &p.rt[s]
	kind := p.Weapons[s].Kind
	if mt.active && w.tick >= mt.tick {
		mt.active = false
		dmg := float64(pt.Damage * w.damageBoost(p))
		w.buf = w.monsterHash.QueryCircle(point(mt.pos), float32(pt.Radius), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			rr := pt.Radius + m.Radius
			if !m.alive || mt.pos.DistSq(m.Pos) > rr*rr {
				continue
			}
			w.hitMonster(int(mi), dmg, p, kind, pt.Knockback, true, mt.pos)
		}
		cb := &w.data.Combat
		w.buf = w.playerHash.QueryCircle(point(mt.pos), float32(pt.Radius), w.buf[:0])
		for _, pj := range w.buf {
			t := &w.players[pj]
			rr := pt.Radius + t.Radius
			if int(pj) == pi || !t.Alive || t.InvulnTicks > 0 || mt.pos.DistSq(t.Pos) > rr*rr {
				continue
			}
			w.hitPlayer(int(pj), float64(dmg*cb.PvPDamageScale), p, kind, float64(pt.Knockback*cb.PvPKnockbackScale), true, mt.pos, 0)
		}
		w.emit(Event{Kind: EventMeteor, Source: p.ID, Pos: mt.pos, Weapon: kind, Level: p.Weapons[s].Level, Amount: pt.Radius, Heavy: true})
	}
	if rt.evoTicks--; rt.evoTicks > 0 || mt.active {
		return
	}
	best, idx := 0.0, -1
	w.buf2 = w.monsterHash.QueryCircle(point(p.Pos), float32(pt.Range), w.buf2[:0])
	for _, mi := range w.buf2 {
		m := &w.monsters[mi]
		if m.alive && p.Pos.DistSq(m.Pos) <= pt.Range*pt.Range && (idx < 0 || m.HP > best) {
			best, idx = m.HP, int(mi)
		}
	}
	if idx < 0 {
		rt.evoTicks = 0
		return
	}
	rt.evoTicks = e.interval
	*mt = meteorState{active: true, pos: w.monsters[idx].Pos, start: w.tick, tick: w.tick + int64(e.telegraph)}
}

// addField leaves a tempest field of p at pos, in place of the oldest when p has maxFields standing.
func (p *player) addField(pos Vec, now int64) {
	if p.nFields == maxFields {
		copy(p.fields[:], p.fields[1:])
		p.nFields--
	}
	p.fields[p.nFields] = fieldState{pos: pos, start: now}
	p.nFields++
}

// stepFields lets p's tempest fields crackle, each striking the monsters within it every Every of its life, and clears those whose life is over.
func (w *World) stepFields(pi int, kind WeaponKind, e *evolution, pt *PatternData) {
	p := &w.players[pi]
	dmg := float64(pt.Damage * w.damageBoost(p))
	n := 0
	for _, f := range p.fields[:p.nFields] {
		age := w.tick - f.start
		if age > 0 && age%int64(e.every) == 0 {
			w.buf = w.monsterHash.QueryCircle(point(f.pos), float32(pt.Radius), w.buf[:0])
			for _, mi := range w.buf {
				m := &w.monsters[mi]
				rr := pt.Radius + m.Radius
				if !m.alive || f.pos.DistSq(m.Pos) > rr*rr {
					continue
				}
				w.hitMonster(int(mi), dmg, p, kind, 0, false, f.pos)
			}
		}
		if age < int64(e.field) {
			p.fields[n] = f
			n++
		}
	}
	p.nFields = n
}

// collectEffects lists the effects of every alive player's evolved patterns for the view.
func (w *World) collectEffects() {
	w.effects = w.effects[:0]
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		for s := 0; s < p.NumWeapons; s++ {
			ws := &p.Weapons[s]
			e := &w.data.c.evolutions[ws.Kind]
			if !ws.Evolved || !e.ok {
				continue
			}
			pt := &w.data.Evolutions[e.index].Pattern
			rt := &p.rt[s]
			base := EffectState{Owner: p.ID, Weapon: ws.Kind}
			switch e.pattern {
			case KindComet:
				if c := &p.comet; c.active {
					ef := base
					ef.Kind, ef.Pos, ef.Prev, ef.Dir, ef.Returning = EffectComet, c.pos, c.prev, c.dir, c.back > 0
					ef.Radius = w.stats(p, s).Size
					w.effects = append(w.effects, ef)
				}
			case KindTide:
				if td := &p.tide; td.active {
					for _, at := range td.centres[:td.n] {
						ef := base
						ef.Kind, ef.Pos, ef.Prev, ef.Radius, ef.Start, ef.Tick = EffectWave, at, at, pt.Radius, td.start, td.start+int64(e.expand)
						w.effects = append(w.effects, ef)
					}
				}
			case KindVortex:
				if rt.hold > 0 {
					for i := 0; i < rt.items; i++ {
						if rt.broken[i] > 0 {
							continue
						}
						ef := base
						ef.Kind, ef.Pos, ef.Prev, ef.Radius = EffectVortex, rt.pos[i], rt.prev[i], pt.Radius
						ef.Start, ef.Tick = w.tick-int64(e.hold-rt.hold), w.tick+int64(rt.hold)
						w.effects = append(w.effects, ef)
					}
				}
			case KindMeteor:
				if mt := &p.meteor; mt.active {
					ef := base
					ef.Kind, ef.Pos, ef.Prev, ef.Radius, ef.Start, ef.Tick = EffectMeteor, mt.pos, mt.pos, pt.Radius, mt.start, mt.tick
					w.effects = append(w.effects, ef)
				}
			case KindTempest:
				for _, f := range p.fields[:p.nFields] {
					ef := base
					ef.Kind, ef.Pos, ef.Prev, ef.Radius, ef.Start, ef.Tick = EffectField, f.pos, f.pos, pt.Radius, f.start, f.start+int64(e.field)
					w.effects = append(w.effects, ef)
				}
			}
		}
	}
}

// EffectCount returns the number of evolved patterns' effects on show.
func (v View) EffectCount() int { return len(v.w.effects) }

// EffectAt returns the i-th effect on show, grouped by owner in player order.
func (v View) EffectAt(i int) EffectState { return v.w.effects[i] }
