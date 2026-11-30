package sim

import (
	"math"
	"sort"

	"github.com/nsgo-dev/game/pkg/spawn"
)

// minutes returns the simulated time in minutes.
func (w *World) minutes() float64 { return float64(w.tick) / w.t.ticksPerMinute }

// spawnMonster creates a monster of kind k at pos for player owner, scaled for the tier at pos and the elapsed time. It returns false when the world is full.
func (w *World) spawnMonster(k MonsterKind, pos Vec, boss bool, owner PlayerID) bool {
	if len(w.monsters) >= cap(w.monsters) {
		return false
	}
	md := &w.data.Monsters[k]
	tier := w.TierAt(pos)
	td := &w.data.Tiers[tier]
	sp := &w.data.Spawning
	mins := w.minutes()
	hp := float64(md.HP*td.HPScale) * (1 + float64(sp.HPPerMinute*mins))
	dmg := float64(md.Damage*td.DamageScale) * (1 + float64(sp.DamagePerMinute*mins))
	id := w.nextMonster
	w.nextMonster++
	m := monster{
		MonsterState: MonsterState{
			ID: id, Kind: k, Tier: tier, Boss: boss,
			Pos: pos, Prev: pos, Radius: md.Radius,
			HP: hp, MaxHP: hp, Damage: dmg, Speed: float64(md.Speed * td.SpeedScale),
			SpawnTick: w.tick, Owner: owner,
		},
		mass:     md.Mass,
		behavior: w.data.c.behaviors[k],
		ghost:    md.Ghost,
		alive:    true,
		wobble:   float64(id%17) * 0.37,
	}
	if m.behavior == behaviorHop {
		m.modeTicks = int(md.HopInterval*w.t.rate) / 2
	}
	w.monsters = append(w.monsters, m)
	w.emit(Event{Kind: EventSpawn, Target: MonsterRef(id), Pos: pos, Monster: k, Boss: boss})
	return true
}

// nearestPlayer returns the index of the alive player nearest to pos within radius.
func (w *World) nearestPlayer(pos Vec, radius float64) (int, bool) {
	w.buf2 = w.playerHash.QueryCircle(point(pos), float32(radius), w.buf2[:0])
	best, bi := radius*radius, -1
	for _, pj := range w.buf2 {
		p := &w.players[pj]
		if !p.Alive {
			continue
		}
		if d := pos.DistSq(p.Pos); d <= best {
			best, bi = d, int(pj)
		}
	}
	return bi, bi >= 0
}

// chaseTarget returns the index of the player monster m goes for: its owner while the owner is alive within the chase radius, so the swarm spawned for a player comes for that player even past others, otherwise the nearest player within it.
func (w *World) chaseTarget(m *monster) (int, bool) {
	if m.Owner != 0 {
		if oi := w.playerIndex(m.Owner); oi >= 0 {
			if o := &w.players[oi]; o.Alive && !o.removed && m.Pos.DistSq(o.Pos) <= w.t.chaseRadius*w.t.chaseRadius {
				return oi, true
			}
		}
	}
	return w.nearestPlayer(m.Pos, w.t.chaseRadius)
}

// moveMonsters runs every monster's behaviour, soft separation and movement.
func (w *World) moveMonsters() {
	dt := w.t.dt
	cb := &w.data.Combat
	for i := range w.monsters {
		m := &w.monsters[i]
		if !m.alive {
			continue
		}
		md := &w.data.Monsters[m.Kind]
		var dir Vec
		var dist float64
		ti, chasing := w.chaseTarget(m)
		m.Target = 0
		if chasing {
			m.Target = w.players[ti].ID
		}
		if chasing {
			d := w.players[ti].Pos.Sub(m.Pos)
			dist = d.Len()
			if dist > 0 {
				dir = d.Scale(1 / dist)
			}
		} else {
			m.wanderTicks--
			if m.wanderTicks <= 0 {
				x, y := w.aiRand.OnCircle()
				m.wander = Vec{x, y}
				m.wanderTicks = w.aiRand.IntRange(int(w.t.rate), int(3*w.t.rate))
			}
			dir = m.wander
		}
		speed := m.Speed
		if !chasing {
			speed = float64(speed * cb.WanderSpeed)
		}
		switch m.behavior {
		case behaviorChase:
			m.Vel = m.Vel.MoveTowards(dir.Scale(speed), float64(cb.MonsterAccel*dt))
		case behaviorDrift:
			m.wobble = wrapAngle(m.wobble + float64(md.WobbleSpeed*dt))
			s, _ := sincos(m.wobble)
			want := dir.Scale(speed).AddScaled(dir.Perp(), float64(md.Wobble*s))
			m.Vel = m.Vel.MoveTowards(want, float64(cb.MonsterAccel*dt))
		case behaviorHop:
			m.modeTicks--
			if m.modeTicks <= 0 {
				m.modeTicks = max(1, int(md.HopInterval*w.t.rate))
				hop := md.HopSpeed
				if !chasing {
					hop = float64(hop * cb.WanderSpeed)
				}
				m.Vel = dir.Scale(float64(hop * m.Speed / md.Speed))
			} else {
				m.Vel = m.Vel.MoveTowards(Vec{}, float64(cb.MonsterFriction*dt))
			}
		case behaviorCharge:
			w.chargeStep(m, md, dir, dist, chasing, speed)
		}
		if !m.ghost {
			w.separate(i)
		}
		m.Pos = m.Pos.AddScaled(m.Vel, dt)
	}
}

// chargeStep walks, winds up, then dashes along the wind-up direction.
func (w *World) chargeStep(m *monster, md *MonsterData, dir Vec, dist float64, chasing bool, speed float64) {
	cb := &w.data.Combat
	dt := w.t.dt
	if m.cooldown > 0 {
		m.cooldown--
	}
	switch m.Mode {
	case ModeWalk:
		m.Vel = m.Vel.MoveTowards(dir.Scale(speed), float64(cb.MonsterAccel*dt))
		if chasing && dist <= md.ChargeRange && m.cooldown == 0 {
			m.Mode = ModeWindup
			m.modeTicks = max(1, int(md.Windup*w.t.rate))
			m.chargeDir = dir
		}
	case ModeWindup:
		m.Vel = m.Vel.MoveTowards(Vec{}, float64(cb.MonsterFriction*dt))
		m.modeTicks--
		if m.modeTicks <= 0 {
			m.Mode = ModeCharge
			m.modeTicks = max(1, int(md.ChargeSeconds*w.t.rate))
			m.Vel = m.chargeDir.Scale(float64(md.ChargeSpeed * m.Speed / md.Speed))
		}
	case ModeCharge:
		m.modeTicks--
		if m.modeTicks <= 0 {
			m.Mode = ModeWalk
			m.cooldown = max(1, int(md.ChargeCooldown*w.t.rate))
		}
	}
}

// separate pushes monster i out of its non-ghost neighbours, softly, so swarms look like a squishy crowd.
func (w *World) separate(i int) {
	m := &w.monsters[i]
	k := w.data.Combat.Separation
	w.buf2 = w.monsterHash.QueryCircle(point(m.Pos), float32(m.Radius), w.buf2[:0])
	n := 0
	for _, j := range w.buf2 {
		if int(j) == i {
			continue
		}
		o := &w.monsters[j]
		if !o.alive || o.ghost {
			continue
		}
		d := m.Pos.Sub(o.Pos)
		dist := d.Len()
		overlap := m.Radius + o.Radius - dist
		if overlap <= 0 {
			continue
		}
		dir := Vec{1, 0}
		if dist > 0 {
			dir = d.Scale(1 / dist)
		} else if m.ID < o.ID {
			dir = Vec{-1, 0}
		}
		m.Pos = m.Pos.AddScaled(dir, float64(overlap*k))
		n++
		if n >= w.data.Combat.MaxNeighbours {
			break
		}
	}
}

// contacts lets monsters touching a player hurt it and keeps them out of the player's body.
func (w *World) contacts() {
	cb := &w.data.Combat
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive {
			continue
		}
		w.buf = w.monsterHash.QueryCircle(point(p.Pos), float32(p.Radius), w.buf[:0])
		for _, mi := range w.buf {
			m := &w.monsters[mi]
			if !m.alive {
				continue
			}
			d := m.Pos.Sub(p.Pos)
			dist := d.Len()
			rr := p.Radius + m.Radius
			if dist >= rr {
				continue
			}
			n := Vec{0, 1}
			if dist > 0 {
				n = d.Scale(1 / dist)
			}
			m.Pos = p.Pos.AddScaled(n, rr)
			if m.contactTicks > 0 || p.InvulnTicks > 0 || !p.Alive || m.Damage <= 0 {
				continue
			}
			m.contactTicks = w.t.contact
			w.hitPlayer(pi, m.Damage, nil, 0, cb.ContactKnockback, m.Boss, m.Pos, m.ID)
		}
	}
}

// killMonster defeats monster mi: credit, loot and the boss split.
func (w *World) killMonster(mi int, src *player) {
	m := &w.monsters[mi]
	m.alive = false
	m.HP = 0
	pos, kind, boss, id, owner := m.Pos, m.Kind, m.Boss, m.ID, m.Owner
	if src != nil {
		src.Kills++
	}
	ev := Event{Kind: EventKill, Target: MonsterRef(id), Pos: pos, Monster: kind, Boss: boss}
	if src != nil {
		ev.Source = src.ID
	}
	w.emit(ev)
	w.dropLoot(w.data.Monsters[kind].Loot, pos)
	if sk := w.data.c.splitKinds[kind]; sk >= 0 {
		n := w.data.Monsters[kind].SplitCount
		for i := 0; i < n; i++ {
			off, _ := itemOffset(float64(id%7), i, n, w.data.Spawning.SplitScatter)
			w.spawnMonster(MonsterKind(sk), pos.Add(off), false, owner)
		}
	}
}

// liveCap returns the main spawner's live monster cap at the current time.
func (w *World) liveCap() int {
	sp := &w.data.Spawning
	c := sp.CapStart + int(math.Floor(float64(sp.CapPerMinute*w.minutes())))
	return min(c, sp.CapMax)
}

// LiveCap returns the current cap on monsters spawned around the human.
func (w *World) LiveCap() int { return w.liveCap() }

func (w *World) aliveMonsters() int {
	n := 0
	for i := range w.monsters {
		if w.monsters[i].alive {
			n++
		}
	}
	return n
}

// viewRect returns a camera rectangle of the current view size centred on c.
func (w *World) viewRect(c Vec) spawn.Rect {
	return spawn.Rect{
		Min: spawn.Vec2{X: c.X - w.t.viewHalfW, Y: c.Y - w.t.viewHalfH},
		Max: spawn.Vec2{X: c.X + w.t.viewHalfW, Y: c.Y + w.t.viewHalfH},
	}
}

// spawnGroup is one group of a tier's spawn document, in the order spawn.Director counts them (waves sorted by start time, stable).
type spawnGroup struct {
	at       float64
	interval float64
	count    int
}

func spawnGroups(doc *spawn.Document) []spawnGroup {
	waves := append([]spawn.Wave(nil), doc.Waves...)
	sort.SliceStable(waves, func(i, j int) bool { return waves[i].At < waves[j].At })
	var gs []spawnGroup
	for _, wv := range waves {
		for _, g := range wv.Groups {
			gs = append(gs, spawnGroup{at: wv.At, interval: g.Interval, count: g.Count})
		}
	}
	return gs
}

// enterTier makes tier t's director the active one. Only the active director is stepped, and its waves follow match time, so on entry its clock jumps to the current time and every spawn that came due while the human was elsewhere is skipped instead of arriving all at once. Works around spawn.Director having no way to drop due spawns: https://github.com/nsgo-dev/game/issues/2638
func (w *World) enterTier(t int) {
	w.spawnTier = t
	e := float64(w.tick-1) * w.t.dt
	if e <= 0 {
		return
	}
	dir := w.directors[t]
	st := dir.State()
	st.Elapsed = e
	for i, g := range w.groups[t] {
		if e < g.at || i >= len(st.Next) {
			continue
		}
		due := 1
		if g.interval > 0 {
			due = int(math.Floor((e-g.at)/g.interval)) + 1
		}
		st.Next[i] = max(st.Next[i], min(due, g.count))
	}
	dir.SetState(st)
}

// spawnMonsters runs the director of the human's tier, the boss timer and the local spawns around far bots.
func (w *World) spawnMonsters() {
	h := w.humanPlayer()
	if h != nil {
		tier := w.TierAt(h.Pos)
		if tier != w.spawnTier {
			w.enterTier(tier)
		}
		centre := h.Pos.Add(w.viewOffset)
		view := w.viewRect(centre)
		target := spawn.Vec2{X: centre.X, Y: centre.Y}
		dir := w.directors[tier]
		// spawn.Director has a fixed maxLive; reporting the live count as maxLive minus the room left makes the cap rise with time, and limiting that room to MaxPerTick spreads a refill over several ticks while the rest stays due in the director. Works around a fixed MaxLive (https://github.com/nsgo-dev/game/issues/1516) and no per-step limit (https://github.com/nsgo-dev/game/issues/2638).
		room := min(w.liveCap()-w.aliveMonsters(), w.data.Spawning.MaxPerTick)
		dir.SetLive(w.data.Tiers[tier].Spawn.MaxLive - room)
		for _, s := range dir.Step(w.t.dt, view, target) {
			k, ok := w.data.c.monsterIndex[s.Enemy]
			if ok {
				w.spawnMonster(k, Vec{s.Position.X, s.Position.Y}, false, h.ID)
			}
		}
		if w.tick >= w.bossNext {
			w.bossNext += w.t.bossInterval
			p := spawn.RingPosition(w.bossRand, target, view, w.data.Boss.RingMargin)
			w.spawnMonster(w.data.c.bossKind, Vec{p.X, p.Y}, true, h.ID)
		}
	}
	w.localSpawns(h)
}

// localSpawns gives bots far from the human a light trickle of monsters of their own tier.
func (w *World) localSpawns(h *player) {
	l := &w.data.Spawning.Local
	if l.Cap == 0 {
		return
	}
	for pi := range w.players {
		p := &w.players[pi]
		if !p.Alive || !p.Bot {
			continue
		}
		if h != nil && h.Pos.DistSq(p.Pos) < l.Distance*l.Distance {
			continue
		}
		p.localTicks--
		if p.localTicks > 0 {
			continue
		}
		p.localTicks = max(1, w.t.localInterval)
		w.buf = w.monsterHash.QueryCircle(point(p.Pos), float32(l.Radius), w.buf[:0])
		near := 0
		for _, mi := range w.buf {
			if w.monsters[mi].alive {
				near++
			}
		}
		if near >= l.Cap {
			continue
		}
		local := w.data.c.tierLocal[w.TierAt(p.Pos)]
		k := local[w.localRand.Intn(len(local))]
		pos := spawn.RingPosition(w.localRand, spawn.Vec2{X: p.Pos.X, Y: p.Pos.Y}, w.viewRect(p.Pos), l.RingMargin)
		w.spawnMonster(k, Vec{pos.X, pos.Y}, false, p.ID)
	}
}

// despawnMonsters silently removes monsters far from every player, checking a slice of them each tick.
func (w *World) despawnMonsters() {
	every := int64(w.data.Spawning.DespawnCheckTicks)
	r := w.data.Combat.DespawnDistance
	for i := range w.monsters {
		m := &w.monsters[i]
		if !m.alive || (int64(m.ID)+w.tick)%every != 0 {
			continue
		}
		if _, ok := w.nearestPlayer(m.Pos, r); !ok {
			m.alive = false
		}
	}
}
