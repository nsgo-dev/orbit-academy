package sim

import "math"

// Landmarks: chunk generation places a star altar or a sealed vault in each cell of Data.Landmarks.CellChunks x CellChunks chunks beyond ClearRadius of the origin, from a hash of the world seed and the cell alone, so a landmark is the same every time its chunk loads, and the world can say where the landmarks of chunks not loaded yet stand (for the objective's arrow and the minimap). The landmarks of loaded chunks run their rules every step; one done stays done for the rest of the run (World.landmarkDone).

// landmark is a loaded landmark and its private timers: away counts the steps an altar's holder has stood outside its circle.
type landmark struct {
	LandmarkState
	away int
}

// landmarkSalt keeps the landmarks' hash apart from the chunks'.
const landmarkSalt = 0x6c616e646d61726b

// mix64 is splitmix64's finaliser: a fixed hash step, so placing a landmark needs no random stream and allocates nothing.
func mix64(h uint64) uint64 {
	h += 0x9e3779b97f4a7c15
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return h ^ (h >> 31)
}

// unit returns a number in [0, 1) from h's high bits.
func unit(h uint64) float64 { return float64(h>>11) / (1 << 53) }

func floorDiv(a, b int32) int32 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// cellOf returns the landmark cell holding chunk k.
func (w *World) cellOf(k ChunkKey) ChunkKey {
	n := int32(w.data.Landmarks.CellChunks)
	return ChunkKey{X: floorDiv(k.X, n), Y: floorDiv(k.Y, n)}
}

// landmarkOfCell returns the landmark cell c holds, as generated: its chunk, kind, place and tier, with the phase it has if it is done. A cell within ClearRadius of the origin holds none.
func (w *World) landmarkOfCell(c ChunkKey) (LandmarkState, bool) {
	ld := &w.data.Landmarks
	n := int32(ld.CellChunks)
	h := chunkSeed(w.seed^landmarkSalt^chapterSalt(w.chapter), c)
	h = mix64(h)
	k := ChunkKey{X: c.X*n + int32(h%uint64(n)), Y: c.Y*n + int32((h>>16)%uint64(n))}
	s := w.t.chunkSize
	inner := s - 2*ld.Margin
	h = mix64(h)
	x := float64(k.X)*s + ld.Margin + float64(unit(h)*inner)
	h = mix64(h)
	y := float64(k.Y)*s + ld.Margin + float64(unit(h)*inner)
	pos := Vec{x, y}
	if pos.LenSq() < ld.ClearRadius*ld.ClearRadius {
		return LandmarkState{}, false
	}
	h = mix64(h)
	kind := LandmarkAltar
	if float64(unit(h)*(ld.Altar.Weight+ld.Vault.Weight)) >= ld.Altar.Weight {
		kind = LandmarkVault
	}
	l := LandmarkState{Key: k, Kind: kind, Pos: pos, Tier: w.TierAt(pos)}
	if w.landmarkDone[k] {
		l.Phase = LandmarkDone
	}
	return l, true
}

// LandmarkOf returns the landmark chunk k holds, as generated or, while it is loaded, as it stands now.
func (w *World) LandmarkOf(k ChunkKey) (LandmarkState, bool) {
	for i := range w.landmarks {
		if w.landmarks[i].Key == k {
			return w.landmarks[i].LandmarkState, true
		}
	}
	l, ok := w.landmarkOfCell(w.cellOf(k))
	if !ok || l.Key != k {
		return LandmarkState{}, false
	}
	return l, true
}

// loadLandmark adds chunk k's landmark, if it has one, to the loaded landmarks as it generates.
func (w *World) loadLandmark(k ChunkKey) {
	l, ok := w.landmarkOfCell(w.cellOf(k))
	if !ok || l.Key != k {
		return
	}
	w.landmarks = append(w.landmarks, landmark{LandmarkState: l})
}

// unloadLandmark drops chunk k's landmark with its chunk; an altar half held or a vault's guard awake starts over when it loads again.
func (w *World) unloadLandmark(k ChunkKey) {
	for i := range w.landmarks {
		if w.landmarks[i].Key == k {
			w.landmarks = append(w.landmarks[:i], w.landmarks[i+1:]...)
			return
		}
	}
}

// landmarksNear appends to dst every landmark within radius of center, generated or, while loaded, as it stands now.
func (w *World) landmarksNear(center Vec, radius float64, dst []LandmarkState) []LandmarkState {
	cs := w.t.chunkSize * float64(w.data.Landmarks.CellChunks)
	c := w.cellOf(w.ChunkAt(center))
	rings := int32(math.Ceil(radius/cs)) + 1
	for y := c.Y - rings; y <= c.Y+rings; y++ {
		for x := c.X - rings; x <= c.X+rings; x++ {
			l, ok := w.landmarkOfCell(ChunkKey{x, y})
			if !ok || l.Pos.DistSq(center) > radius*radius {
				continue
			}
			if ll, loaded := w.LandmarkOf(l.Key); loaded {
				l = ll
			}
			dst = append(dst, l)
		}
	}
	return dst
}

// nearestLandmark returns the landmark nearest to pos within radius that is not done, of kind (any kind for zero) and of danger tier minTier to maxTier.
func (w *World) nearestLandmark(pos Vec, radius float64, kind LandmarkKind, minTier, maxTier int) (LandmarkState, bool) {
	var best LandmarkState
	bestD := math.Inf(1)
	w.lmBuf = w.landmarksNear(pos, radius, w.lmBuf[:0])
	for _, l := range w.lmBuf {
		if l.Phase == LandmarkDone || kind != 0 && l.Kind != kind || l.Tier < minTier || l.Tier > maxTier {
			continue
		}
		if d := l.Pos.DistSq(pos); d < bestD {
			best, bestD = l, d
		}
	}
	return best, !math.IsInf(bestD, 1)
}

// updateLandmarks runs the loaded landmarks' rules until the run's length has passed, when every spawn stops and they stand still.
func (w *World) updateLandmarks() {
	if w.tick >= w.t.runLength {
		return
	}
	for i := range w.landmarks {
		l := &w.landmarks[i]
		switch l.Kind {
		case LandmarkAltar:
			w.stepAltar(l)
		case LandmarkVault:
			w.stepVault(l)
		}
	}
}

// landmarkEvent emits an EventLandmark for l, now in its phase, by player src (zero for none).
func (w *World) landmarkEvent(l *landmark, src PlayerID, target Ref) {
	w.emit(Event{Kind: EventLandmark, Source: src, Target: target, Pos: l.Pos, Landmark: l.Kind, Phase: l.Phase, Level: l.Tier})
}

// stepAltar runs a star altar: the first player to step into its circle holds it; it counts the steps they stand in it with no other player there, sending a burst of monsters at them every WaveSeconds of the hold, on top of the live cap; once held for HoldSeconds it is lit: they get an offer (or a chest at the altar while their offers are full) and a starlight. A holder who falls, leaves or stays out of the circle longer than GraceSeconds lets the altar go back to waiting.
func (w *World) stepAltar(l *landmark) {
	ad := &w.data.Landmarks.Altar
	r2 := ad.Radius * ad.Radius
	switch l.Phase {
	case LandmarkIdle:
		for i := range w.players {
			p := &w.players[i]
			if p.Alive && p.Pos.DistSq(l.Pos) <= r2 {
				l.Phase, l.Holder, l.Held, l.away, l.Contested = LandmarkActive, p.ID, 0, 0, false
				w.landmarkEvent(l, p.ID, PlayerRef(p.ID))
				return
			}
		}
	case LandmarkActive:
		h := w.playerByID(l.Holder)
		if h == nil || !h.Alive || h.removed {
			w.resetAltar(l)
			return
		}
		if h.Pos.DistSq(l.Pos) > r2 {
			l.away++
			l.Contested = false
			if l.away > int(math.Round(ad.GraceSeconds*w.t.rate)) {
				w.resetAltar(l)
			}
			return
		}
		l.away = 0
		l.Contested = false
		for i := range w.players {
			p := &w.players[i]
			if p.ID != h.ID && p.Alive && p.Pos.DistSq(l.Pos) <= r2 {
				l.Contested = true
				return
			}
		}
		wave := max(1, int(math.Round(ad.WaveSeconds*w.t.rate)))
		if l.Held%wave == 0 {
			w.altarWave(l, h)
		}
		l.Held++
		if l.Held >= h.mods.altar {
			l.Phase = LandmarkDone
			w.landmarkDone[l.Key] = true
			h.Starlight++
			if h.NumOffers < MaxOffers {
				w.offer(h)
			} else {
				w.dropPickup(PickupBox, 0, 1, l.Pos)
			}
			w.landmarkEvent(l, h.ID, PlayerRef(h.ID))
			w.objectiveEvent(ObjectiveAltar, l.Tier, h)
		}
	}
}

// altarTicks is how many steps an altar must be held by the player with id holder, its character's trait applied; landmarks.altar.holdSeconds for no such player.
func (w *World) altarTicks(holder PlayerID) int {
	if p := w.playerByID(holder); p != nil {
		return p.mods.altar
	}
	return max(1, int(math.Round(w.data.Landmarks.Altar.HoldSeconds*w.t.rate)))
}

// resetAltar sends altar l back to waiting for a holder.
func (w *World) resetAltar(l *landmark) {
	l.Phase, l.Holder, l.Held, l.away, l.Contested = LandmarkIdle, 0, 0, 0, false
	w.landmarkEvent(l, 0, Ref{})
}

// altarWave sends a burst of WaveCount monsters of the altar's tier's local kinds at its holder h, evenly spaced on a ring WaveRadius around the altar, turned a little further each burst.
func (w *World) altarWave(l *landmark, h *player) {
	ad := &w.data.Landmarks.Altar
	base := float64(float64(l.Held)*0.013) + float64(mix64(uint64(uint32(l.Key.X))<<32|uint64(uint32(l.Key.Y)))%628)/100
	w.ringSpawn(w.cc.tierLocal[l.Tier], l.Pos, base, ad.WaveCount, ad.WaveRadius, h.ID)
}

// ringSpawn spawns count monsters, of kinds in turn, evenly spaced on a ring of radius around centre starting at angle base, for owner and on top of the live cap: an altar's wave and a boss's summoning.
func (w *World) ringSpawn(kinds []MonsterKind, centre Vec, base float64, count int, radius float64, owner PlayerID) {
	for i := range count {
		off, _ := itemOffset(base, i, count, radius)
		if w.spawnMonster(kinds[i%len(kinds)], centre.Add(off), rankNormal, owner) {
			w.monsters[len(w.monsters)-1].extra = true
		}
	}
}

// stepVault runs a sealed vault: the first player within WakeRadius wakes its guard, an elite with HPScale times an elite's health, standing at the vault and going for them; a guard that leaves the world (left far behind) lets the vault sleep again. Its fall opens the vault (guardFell).
func (w *World) stepVault(l *landmark) {
	vd := &w.data.Landmarks.Vault
	switch l.Phase {
	case LandmarkIdle:
		for i := range w.players {
			p := &w.players[i]
			if !p.Alive || p.Pos.DistSq(l.Pos) > vd.WakeRadius*vd.WakeRadius {
				continue
			}
			if !w.spawnMonster(w.data.c.vaultGuard, l.Pos, rankElite, p.ID) {
				return
			}
			g := &w.monsters[len(w.monsters)-1]
			g.extra = true
			g.HP *= vd.HPScale
			g.MaxHP = g.HP
			l.Phase, l.Guard = LandmarkActive, g.ID
			w.landmarkEvent(l, p.ID, MonsterRef(g.ID))
			return
		}
	case LandmarkActive:
		for i := range w.monsters {
			if m := &w.monsters[i]; m.ID == l.Guard && m.alive {
				return
			}
		}
		l.Phase, l.Guard = LandmarkIdle, 0
		w.landmarkEvent(l, 0, Ref{})
	}
}

// guardFell opens the vault whose guard id fell at the hands of src (nil for none): it drops the vault's loot at the vault.
func (w *World) guardFell(id MonsterID, src *player) {
	for i := range w.landmarks {
		l := &w.landmarks[i]
		if l.Kind != LandmarkVault || l.Phase != LandmarkActive || l.Guard != id {
			continue
		}
		l.Phase = LandmarkDone
		w.landmarkDone[l.Key] = true
		w.dropLoot(w.data.Landmarks.Vault.Loot, l.Pos)
		var by PlayerID
		if src != nil {
			by = src.ID
		}
		w.landmarkEvent(l, by, MonsterRef(id))
		w.objectiveEvent(ObjectiveVault, l.Tier, src)
		return
	}
}

// objectiveEvent counts something the player did towards the human's current objective: lighting an altar, opening a vault or defeating an elite, in danger tier tier. Only the human's own deeds count, and only for the objective showing.
func (w *World) objectiveEvent(kind string, tier int, by *player) {
	if by == nil || by.ID != w.human || w.objNext >= len(w.ch.Objectives) {
		return
	}
	if o := &w.ch.Objectives[w.objNext]; o.Kind == kind && tier >= o.Tier && w.objectiveGiven() {
		w.completeObjective(by)
	}
}

// updateObjectives completes the human's reach objectives as it stands in their tier, several in a row if it walked past them.
func (w *World) updateObjectives() {
	h := w.humanPlayer()
	if h == nil {
		return
	}
	for w.objNext < len(w.ch.Objectives) && w.objectiveGiven() {
		o := &w.ch.Objectives[w.objNext]
		if o.Kind != ObjectiveReach || h.Tier < o.Tier {
			return
		}
		w.completeObjective(h)
	}
}

// completeObjective completes the human h's current objective: its reward drops at h's feet and the next objective shows.
func (w *World) completeObjective(h *player) {
	o := &w.ch.Objectives[w.objNext]
	w.emit(Event{Kind: EventObjective, Source: h.ID, Pos: h.Pos, Level: w.objNext})
	w.dropLoot(o.Reward, h.Pos)
	w.objNext++
}

// objectiveGiven reports whether the current objective is given yet: its At has come.
func (w *World) objectiveGiven() bool {
	return w.objNext < len(w.ch.Objectives) && w.tick >= int64(math.Round(w.ch.Objectives[w.objNext].At*w.t.rate))
}

// objectiveSearch is how far from the human the objective's arrow looks for a landmark or an elite.
const objectiveSearch = 6000

// Objective returns the human's current objective and where it is: for a reach the nearest point of its danger tier straight out from the origin; for an altar or a vault the nearest of that kind not done yet in its tier or further, in its own tier when it has one; for an elite the nearest elite, or else the nearest vault in its tier or nearer than the human stands, whose guard is one. While the objective is not given yet, and once every objective is done, the target is the nearest landmark not done yet in the tier the human stands in or nearer.
func (w *World) Objective() ObjectiveState {
	st := ObjectiveState{Index: w.objNext, Count: len(w.ch.Objectives)}
	var pos Vec
	if p := w.playerByID(w.human); p != nil {
		pos = p.Pos
	}
	explore := func() {
		if l, ok := w.nearestLandmark(pos, objectiveSearch, 0, 0, w.TierAt(pos)); ok {
			st.Target, st.HasTarget, st.Landmark = l.Pos, true, l.Kind
		}
	}
	if st.Done() {
		explore()
		return st
	}
	o := &w.ch.Objectives[w.objNext]
	st.Kind, st.Tier, st.At = o.Kind, o.Tier, o.At
	if !w.objectiveGiven() {
		st.Waiting = true
		explore()
		return st
	}
	switch o.Kind {
	case ObjectiveReach:
		st.Target, st.HasTarget = w.outward(pos, o.Tier), true
	case ObjectiveAltar, ObjectiveVault:
		kind := LandmarkAltar
		if o.Kind == ObjectiveVault {
			kind = LandmarkVault
		}
		// The nearest in the objective's own tier first, so the arrow does not send the hero further out than the objective asks.
		l, ok := w.nearestLandmark(pos, objectiveSearch, kind, o.Tier, o.Tier)
		if !ok {
			l, ok = w.nearestLandmark(pos, objectiveSearch, kind, o.Tier, MaxTiers)
		}
		if ok {
			st.Target, st.HasTarget, st.Landmark = l.Pos, true, l.Kind
		} else {
			st.Target, st.HasTarget = w.outward(pos, max(o.Tier, w.TierAt(pos)+1)), true
		}
	case ObjectiveElite:
		best := math.Inf(1)
		for i := range w.monsters {
			m := &w.monsters[i]
			if m.alive && m.Elite && m.Tier >= o.Tier {
				if d := m.Pos.DistSq(pos); d < best {
					best, st.Target, st.HasTarget = d, m.Pos, true
				}
			}
		}
		if !st.HasTarget {
			if l, ok := w.nearestLandmark(pos, objectiveSearch, LandmarkVault, o.Tier, max(o.Tier, w.TierAt(pos))); ok {
				st.Target, st.HasTarget, st.Landmark = l.Pos, true, l.Kind
			}
		}
	}
	return st
}

// outward returns the point of danger tier tier nearest to pos, a little past its edge, straight out from the origin; from the origin itself, a direction of the world's own.
func (w *World) outward(pos Vec, tier int) Vec {
	dir := pos.Normalize()
	if dir.LenSq() == 0 {
		s, c := sincos(float64(mix64(w.seed)%628) / 100)
		dir = Vec{c, s}
	}
	r := float64(tier)*w.data.World.TierDistance + w.data.World.TierDistance*0.1
	if l := pos.Len(); l > r {
		r = l
	}
	return dir.Scale(r)
}
