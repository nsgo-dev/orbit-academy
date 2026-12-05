package sim

// View is a read-only window on a World for bots and the renderer. Every accessor returns copies of plain data; ids, not pointers, identify entities across ticks. A View stays valid for the world's lifetime and always shows its current state.
type View struct {
	w *World
}

// View returns a read-only view of the world.
func (w *World) View() View { return View{w: w} }

// Data returns the tunables. Treat it as read-only.
func (v View) Data() *Data { return v.w.data }

// Tick returns the number of completed steps.
func (v View) Tick() int64 { return v.w.tick }

// Seconds returns the simulated time.
func (v View) Seconds() float64 { return v.w.Seconds() }

// TickRate returns the number of steps per second.
func (v View) TickRate() int { return v.w.data.World.TickRate }

// Human returns the human player's id.
func (v View) Human() (PlayerID, bool) { return v.w.Human() }

// Over reports whether the human has died.
func (v View) Over() bool { return v.w.Over() }

// Won reports whether the final boss has fallen while the human stood.
func (v View) Won() bool { return v.w.Won() }

// RunTicks returns the run's length in ticks, after which the final boss appears.
func (v View) RunTicks() int64 { return v.w.RunTicks() }

// TierAt returns the danger tier at pos.
func (v View) TierAt(pos Vec) int { return v.w.TierAt(pos) }

// LiveCap returns the current cap on monsters around the human.
func (v View) LiveCap() int { return v.w.liveCap() }

// Events returns what happened during the last Step. The slice is reused by the next Step; copy what you keep.
func (v View) Events() []Event { return v.w.events }

// PlayerCount returns the number of players, dead humans included.
func (v View) PlayerCount() int { return len(v.w.players) }

// PlayerAt returns the i-th player in a stable order (the order they joined).
func (v View) PlayerAt(i int) PlayerState { return v.w.players[i].PlayerState }

// Player returns the player with the given id.
func (v View) Player(id PlayerID) (PlayerState, bool) {
	if p := v.w.playerByID(id); p != nil {
		return p.PlayerState, true
	}
	return PlayerState{}, false
}

// MonsterCount returns the number of monsters.
func (v View) MonsterCount() int { return len(v.w.monsters) }

// MonsterAt returns the i-th monster in spawn order.
func (v View) MonsterAt(i int) MonsterState { return v.w.monsters[i].MonsterState }

// WarningCount returns the number of bosses on their way (Data.Events.WarnSeconds).
func (v View) WarningCount() int { return len(v.w.warnings) }

// WarningAt returns the i-th boss on its way, the earliest warned first.
func (v View) WarningAt(i int) WarningState { return v.w.warnings[i] }

// HazardCount returns the number of sigils on the ground (Data.Hazards.Sigils).
func (v View) HazardCount() int { return len(v.w.hazards) }

// HazardAt returns the i-th sigil on the ground, the earliest first.
func (v View) HazardAt(i int) HazardState { return v.w.hazards[i] }

// Linger returns the human's linger fraction (World.Linger).
func (v View) Linger() float64 { return v.w.Linger() }

// Climax reports whether the run's climax has begun.
func (v View) Climax() bool { return v.w.climax }

// PickupCount returns the number of pickups on the ground.
func (v View) PickupCount() int { return len(v.w.pickups) }

// PickupAt returns the i-th pickup.
func (v View) PickupAt(i int) PickupState { return v.w.pickups[i].PickupState }

// ItemCount returns the number of orbiting weapon items.
func (v View) ItemCount() int { return len(v.w.items) }

// ItemAt returns the i-th weapon item, grouped by owner and slot.
func (v View) ItemAt(i int) ItemState { return v.w.items[i].ItemState }

// RegrowingCount returns the number of shattered weapon items growing back; ItemCount does not count them.
func (v View) RegrowingCount() int { return len(v.w.regrowing) }

// RegrowingAt returns the i-th shattered item growing back, with how far it has grown in Regrow.
func (v View) RegrowingAt(i int) ItemState { return v.w.regrowing[i] }

// ChunkCount returns the number of loaded chunks.
func (v View) ChunkCount() int { return len(v.w.chunks) }

// ChunkAt returns the i-th loaded chunk with its decorations.
func (v View) ChunkAt(i int) ChunkState { return v.w.chunks[i].ChunkState }

// ChunkOf returns the key of the chunk containing pos.
func (v View) ChunkOf(pos Vec) ChunkKey { return v.w.ChunkAt(pos) }

// MonstersNear appends the monsters whose bodies reach within radius of center to dst, in the spatial hash's deterministic order.
func (v View) MonstersNear(center Vec, radius float64, dst []MonsterState) []MonsterState {
	w := v.w
	w.buf2 = w.monsterHash.QueryCircle(point(center), float32(radius), w.buf2[:0])
	for _, i := range w.buf2 {
		m := &w.monsters[i]
		rr := radius + m.Radius
		if m.alive && center.DistSq(m.Pos) <= rr*rr {
			dst = append(dst, m.MonsterState)
		}
	}
	return dst
}

// PlayersNear appends the alive players whose bodies reach within radius of center to dst.
func (v View) PlayersNear(center Vec, radius float64, dst []PlayerState) []PlayerState {
	w := v.w
	w.buf2 = w.playerHash.QueryCircle(point(center), float32(radius), w.buf2[:0])
	for _, i := range w.buf2 {
		p := &w.players[i]
		rr := radius + p.Radius
		if p.Alive && center.DistSq(p.Pos) <= rr*rr {
			dst = append(dst, p.PlayerState)
		}
	}
	return dst
}

// PickupsNear appends the pickups within radius of center to dst.
func (v View) PickupsNear(center Vec, radius float64, dst []PickupState) []PickupState {
	w := v.w
	w.buf2 = w.pickupHash.QueryCircle(point(center), float32(radius), w.buf2[:0])
	for _, i := range w.buf2 {
		pk := &w.pickups[i]
		rr := radius + pk.Radius
		if !pk.gone && center.DistSq(pk.Pos) <= rr*rr {
			dst = append(dst, pk.PickupState)
		}
	}
	return dst
}

// ItemsNear appends the weapon items within radius of center to dst.
func (v View) ItemsNear(center Vec, radius float64, dst []ItemState) []ItemState {
	w := v.w
	w.buf2 = w.itemHash.QueryCircle(point(center), float32(radius), w.buf2[:0])
	for _, i := range w.buf2 {
		it := &w.items[i]
		rr := radius + it.Radius
		if center.DistSq(it.Pos) <= rr*rr {
			dst = append(dst, it.ItemState)
		}
	}
	return dst
}

// LandmarkCount returns the number of landmarks in loaded chunks.
func (v View) LandmarkCount() int { return len(v.w.landmarks) }

// LandmarkAt returns the i-th landmark of the loaded chunks, as it stands now.
func (v View) LandmarkAt(i int) LandmarkState { return v.w.landmarks[i].LandmarkState }

// LandmarksNear appends to dst every landmark within radius of center, those of chunks not loaded yet included (as generated, or done if they were): the landmarks are known from the seed alone.
func (v View) LandmarksNear(center Vec, radius float64, dst []LandmarkState) []LandmarkState {
	return v.w.landmarksNear(center, radius, dst)
}

// Objective returns the human's current objective and where to go for it (World.Objective).
func (v View) Objective() ObjectiveState { return v.w.Objective() }

// AltarTicks returns how many steps a star altar must be held to be lit by the player with id holder: its character may light altars faster.
func (v View) AltarTicks(holder PlayerID) int { return v.w.altarTicks(holder) }
