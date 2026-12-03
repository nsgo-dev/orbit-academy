package sim

import "math"

// ChunkAt returns the key of the chunk containing pos.
func (w *World) ChunkAt(pos Vec) ChunkKey {
	s := w.t.chunkSize
	return ChunkKey{X: int32(math.Floor(pos.X / s)), Y: int32(math.Floor(pos.Y / s))}
}

// chunkSeed mixes the world seed with a chunk coordinate. The world passes its seed salted with its chapter (chapterSalt), so each chapter lays its chunks out its own way.
func chunkSeed(seed uint64, k ChunkKey) uint64 {
	h := seed ^ 0x9e3779b97f4a7c15
	h ^= uint64(uint32(k.X)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 31)) * 0x94d049bb133111eb
	h ^= uint64(uint32(k.Y)) * 0xc2b2ae3d27d4eb4f
	h = (h ^ (h >> 29)) * 0xbf58476d1ce4e5b9
	return h ^ (h >> 32)
}

// chunkPickupID derives a chunk pickup's id from its chunk and index.
func chunkPickupIDOf(k ChunkKey, idx int) PickupID {
	return chunkPickupID | PickupID(uint32(k.X)&0xffffff)<<32 | PickupID(uint32(k.Y)&0xffffff)<<8 | PickupID(idx)
}

// updateChunks loads the chunks around every alive player and, every half second, unloads those far from all of them.
func (w *World) updateChunks() {
	lr := int32(w.data.World.LoadRadius)
	any := false
	for i := range w.players {
		p := &w.players[i]
		if !p.Alive {
			continue
		}
		any = true
		c := w.ChunkAt(p.Pos)
		for y := c.Y - lr; y <= c.Y+lr; y++ {
			for x := c.X - lr; x <= c.X+lr; x++ {
				w.ensureChunk(ChunkKey{x, y})
			}
		}
	}
	if !any || w.tick%30 != 0 {
		return
	}
	keep := int32(w.data.World.KeepRadius)
	for i := 0; i < len(w.chunks); {
		k := w.chunks[i].Key
		near := false
		for pi := range w.players {
			p := &w.players[pi]
			if !p.Alive {
				continue
			}
			c := w.ChunkAt(p.Pos)
			if abs32(c.X-k.X) <= keep && abs32(c.Y-k.Y) <= keep {
				near = true
				break
			}
		}
		if near {
			i++
			continue
		}
		w.unloadChunk(i)
	}
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// ensureChunk generates a chunk from hash(seed, x, y) if it is not loaded. Pickups already taken stay taken.
func (w *World) ensureChunk(k ChunkKey) {
	if _, ok := w.chunkIndex[k]; ok {
		return
	}
	cd := &w.data.Chunks
	s := w.t.chunkSize
	origin := Vec{float64(k.X) * s, float64(k.Y) * s}
	center := origin.Add(Vec{s / 2, s / 2})
	tier := w.TierAt(center)
	r := w.chunkRand
	r.SetSeed(chunkSeed(w.seed^chapterSalt(w.chapter), k))
	w.chunks = append(w.chunks, chunk{ChunkState: ChunkState{Key: k, Tier: tier}})
	c := &w.chunks[len(w.chunks)-1]
	w.chunkIndex[k] = int32(len(w.chunks) - 1)
	n := r.IntRange(cd.Decorations.Min, cd.Decorations.Max)
	inner := s - 2*cd.Margin
	for i := 0; i < n; i++ {
		kind := r.WeightedIndex(w.cc.decorWeights)
		x, y := r.InRect(origin.X+cd.Margin, origin.Y+cd.Margin, inner, inner)
		kd := &cd.Kinds[kind]
		c.Decorations[i] = Decoration{Kind: kind, Pos: Vec{x, y}, Scale: r.Range(kd.ScaleMin, kd.ScaleMax), Flip: r.Bool()}
	}
	c.NumDecorations = n
	w.loadLandmark(k)
	w.chunkRoller.ResetPity()
	w.dropBuf, _ = w.chunkRoller.AppendRoll(w.dropBuf[:0], w.ch.Tiers[tier].ChunkLoot)
	taken := w.taken[k]
	idx := 0
	pinner := s - 2*w.data.Chunks.PickupMargin
	pd := &w.data.Pickups
	for _, dr := range w.dropBuf {
		it := w.data.c.pickupItems[dr.Item]
		for j := 0; j < dr.Count && idx < MaxChunkPickups; j++ {
			x, y := r.InRect(origin.X+cd.PickupMargin, origin.Y+cd.PickupMargin, pinner, pinner)
			if taken&(1<<uint(idx)) == 0 {
				pos := Vec{x, y}
				pk := pickup{
					PickupState: PickupState{ID: chunkPickupIDOf(k, idx), Kind: it.kind, Pos: pos, Prev: pos, Radius: pd.Radius, Ready: true, SpawnTick: w.tick},
					chunk:       k,
					chunkIdx:    int8(idx),
				}
				if it.kind == PickupWeapon {
					pk.Weapon, pk.Level = it.weapon, 1
				}
				w.addPickup(pk)
			}
			idx++
		}
	}
}

// unloadChunk drops chunk i and its pickups that still lie on the ground.
func (w *World) unloadChunk(i int) {
	k := w.chunks[i].Key
	for pi := range w.pickups {
		pk := &w.pickups[pi]
		if pk.chunkIdx >= 0 && pk.chunk == k {
			pk.gone = true
		}
	}
	last := len(w.chunks) - 1
	if i != last {
		w.chunks[i] = w.chunks[last]
		w.chunkIndex[w.chunks[i].Key] = int32(i)
	}
	w.chunks = w.chunks[:last]
	delete(w.chunkIndex, k)
	w.unloadLandmark(k)
}

// TakenPickups returns the bit set of a chunk's pickups already collected.
func (w *World) TakenPickups(k ChunkKey) uint8 { return w.taken[k] }
