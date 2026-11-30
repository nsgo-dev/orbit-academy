package sim

import "math"

// hasher is FNV-1a over 64-bit words.
type hasher uint64

func (h *hasher) u(v uint64) {
	x := uint64(*h)
	for i := 0; i < 8; i++ {
		x ^= v & 0xff
		x *= 1099511628211
		v >>= 8
	}
	*h = hasher(x)
}

func (h *hasher) f(v float64) { h.u(math.Float64bits(v)) }

func (h *hasher) v(v Vec) {
	h.f(v.X)
	h.f(v.Y)
}

func (h *hasher) b(v bool) {
	if v {
		h.u(1)
	} else {
		h.u(0)
	}
}

// Checksum hashes the whole gameplay state, bit for bit: two worlds with equal checksums after the same steps have not diverged. Netplay can compare it across peers.
func (w *World) Checksum() uint64 {
	h := hasher(14695981039346656037)
	h.u(uint64(w.tick))
	h.u(uint64(w.nextPlayer))
	h.u(uint64(w.nextMonster))
	h.u(w.nextPickup)
	h.u(uint64(w.bossNext))
	h.u(uint64(len(w.botQueue)))
	for _, t := range w.botQueue {
		h.u(uint64(t))
	}
	for i := range w.players {
		p := &w.players[i]
		h.u(uint64(p.ID))
		h.v(p.Pos)
		h.v(p.Vel)
		h.f(p.HP)
		h.b(p.Alive)
		h.u(uint64(p.InvulnTicks))
		h.u(uint64(p.MagnetTicks))
		h.u(uint64(p.Kills))
		for s := 0; s < p.NumWeapons; s++ {
			ws := p.Weapons[s]
			h.u(uint64(ws.Kind)<<16 | uint64(ws.Level)<<8 | uint64(ws.ReverseTicks))
			h.f(p.rt[s].phase)
			h.f(p.rt[s].pulse)
			h.u(uint64(p.rt[s].zapTicks))
		}
	}
	for i := range w.monsters {
		m := &w.monsters[i]
		h.u(uint64(m.ID))
		h.u(uint64(m.Kind))
		h.v(m.Pos)
		h.v(m.Vel)
		h.f(m.HP)
		h.u(uint64(m.Mode))
		h.u(uint64(m.contactTicks))
	}
	for i := range w.pickups {
		pk := &w.pickups[i]
		h.u(uint64(pk.ID))
		h.u(uint64(pk.Kind))
		h.v(pk.Pos)
		h.u(uint64(pk.Attractor))
	}
	h.u(uint64(len(w.chunks)))
	for _, s := range []uint64{w.aiRand.State().S[0], w.pickupRand.State().S[0], w.dropRand.State().S[0], w.botRand.State().S[0], w.roller.Stream().State().S[0]} {
		h.u(s)
	}
	return uint64(h)
}
