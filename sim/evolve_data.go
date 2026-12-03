package sim

import (
	"fmt"
	"math"
)

// evolution is a weapon kind's evolution as the world uses it, with its times in ticks.
type evolution struct {
	ok bool
	// index indexes Data.Evolutions.
	index    int
	pattern  PatternKind
	catalyst PickupKind
	need     int
	// The pattern's times in ticks (at least 1 where the pattern uses them).
	interval, ret, expand, hold, every, telegraph, field int
}

// compileEvolutions checks Data.Evolutions and fills c.evolutions: at most one evolution per weapon kind and per pattern, a known weapon and catalyst, ids that are unique and no weapon's, a base row as valid as a level row and the fields its pattern reads.
func (c *compiled) compileEvolutions(d *Data, rate float64) error {
	ticks := func(s float64) int { return max(1, int(math.Round(s*rate))) }
	ids := map[string]bool{}
	for _, id := range weaponIDs {
		ids[id] = true
	}
	var patterns [NumPatternKinds]bool
	for i := range d.Evolutions {
		e := &d.Evolutions[i]
		if e.ID == "" || ids[e.ID] {
			return fmt.Errorf("evolutions[%d]: id %q is empty, listed twice or a weapon's", i, e.ID)
		}
		ids[e.ID] = true
		k, ok := WeaponKindByID(e.From)
		if !ok {
			return fmt.Errorf("evolution %s: from %q is not a weapon", e.ID, e.From)
		}
		if c.evolutions[k].ok {
			return fmt.Errorf("evolution %s: weapon %s already evolves", e.ID, e.From)
		}
		cat, ok := catalystKind(e.Catalyst)
		if !ok {
			return fmt.Errorf("evolution %s: catalyst %q is neither a passive (vigor, swift, guard, regen) nor a boost (damage, speed, reach, count)", e.ID, e.Catalyst)
		}
		if e.Need < 1 || e.Need > d.stackMax(cat) {
			return fmt.Errorf("evolution %s: need must be in [1, %d], the most stacks of %s", e.ID, d.stackMax(cat), e.Catalyst)
		}
		if err := validLevel(e.Base); err != nil {
			return fmt.Errorf("evolution %s: base: %w", e.ID, err)
		}
		pk := -1
		for j, name := range patternKinds {
			if name == e.Pattern.Kind {
				pk = j
			}
		}
		if pk < 0 {
			return fmt.Errorf("evolution %s: unknown pattern kind %q", e.ID, e.Pattern.Kind)
		}
		if patterns[pk] {
			return fmt.Errorf("evolution %s: pattern %s is used twice", e.ID, e.Pattern.Kind)
		}
		patterns[pk] = true
		pt := &e.Pattern
		bad := func(need string) error {
			return fmt.Errorf("evolution %s: pattern %s needs %s", e.ID, pt.Kind, need)
		}
		if !nonNegative(pt.Interval, pt.MinRange, pt.Range, pt.Speed, pt.DamageScale, pt.ReturnSeconds, pt.Radius, pt.ExpandSeconds, pt.Damage, pt.Knockback, pt.MassCap, pt.HoldSeconds, pt.Pull, pt.GrindRadius, pt.Every, pt.TelegraphSeconds, pt.FieldSeconds) || pt.Pierce < 0 {
			return fmt.Errorf("evolution %s: pattern values must not be negative", e.ID)
		}
		switch PatternKind(pk) {
		case KindComet:
			if !positive(pt.Interval, pt.Range, pt.Speed, pt.DamageScale, pt.ReturnSeconds) || pt.Pierce < 1 || pt.Pierce > MaxPierce || pt.MinRange >= pt.Range {
				return bad(fmt.Sprintf("a positive interval, range, speed, damageScale and returnSeconds, minRange below range and pierce in [1, %d]", MaxPierce))
			}
		case KindTide:
			if !positive(pt.Interval, pt.Radius, pt.ExpandSeconds, pt.Damage, pt.MassCap) {
				return bad("a positive interval, radius, expandSeconds, damage and massCap")
			}
		case KindVortex:
			if !positive(pt.HoldSeconds, pt.Radius, pt.Pull, pt.GrindRadius, pt.Every) || !positive(e.Base.Pulse, e.Base.PulseSpeed) {
				return bad("a positive holdSeconds, radius, pull, grindRadius and every, and a base that pulses")
			}
		case KindMeteor:
			if !positive(pt.Interval, pt.Range, pt.TelegraphSeconds, pt.Radius, pt.Damage) {
				return bad("a positive interval, range, telegraphSeconds, radius and damage")
			}
		case KindTempest:
			if !positive(pt.FieldSeconds, pt.Radius, pt.Damage, pt.Every) || !(e.Base.ZapInterval > 0) {
				return bad("a positive fieldSeconds, radius, damage and every, and a base that zaps")
			}
		}
		c.evolutions[k] = evolution{
			ok: true, index: i, pattern: PatternKind(pk), catalyst: cat, need: e.Need,
			interval: ticks(pt.Interval), ret: ticks(pt.ReturnSeconds), expand: ticks(pt.ExpandSeconds), hold: ticks(pt.HoldSeconds),
			every: ticks(pt.Every), telegraph: ticks(pt.TelegraphSeconds), field: ticks(pt.FieldSeconds),
		}
	}
	return nil
}

// validLevel checks one weapon stats row, a level's or an evolution's base.
func validLevel(l WeaponLevel) error {
	if l.Count < 1 || l.Count > MaxItems {
		return fmt.Errorf("count must be in [1, %d]", MaxItems)
	}
	if !positive(l.Damage, l.Radius, l.Speed, l.Size) || !nonNegative(l.Knockback, l.Pulse, l.PulseSpeed, l.ZapInterval, l.ZapRange, l.ZapDamage, l.ChainRange) {
		return fmt.Errorf("values must be positive")
	}
	if l.ZapChain < 0 || l.ZapChain >= MaxZapTargets {
		return fmt.Errorf("zapChain must be in [0, %d]", MaxZapTargets-1)
	}
	if l.ZapInterval > 0 && !positive(l.ZapRange, l.ZapDamage) {
		return fmt.Errorf("a zapping weapon needs zapRange and zapDamage")
	}
	return nil
}

// catalystKind returns the pickup kind of a catalyst id: a passive's, or a boost's key under pickups.boosts.
func catalystKind(id string) (PickupKind, bool) {
	for k, s := range passiveIDs {
		if s == id {
			return PickupVigor + PickupKind(k), true
		}
	}
	for k, s := range boostIDs {
		if s == id {
			return PickupMight + PickupKind(k), true
		}
	}
	return 0, false
}

// stackMax returns the most stacks a player can hold of boost or passive pickup k.
func (d *Data) stackMax(k PickupKind) int {
	if b, ok := k.Boost(); ok {
		return d.Pickups.Boosts.Boost(b).Max
	}
	if pk, ok := k.Passive(); ok {
		return d.Pickups.Passives.Passive(pk).Max
	}
	return 0
}

// maxPower is the most power a player can hold: every weapon kind at MaxLevel, and each that evolves counting as EvolvedLevel.
func (d *Data) maxPower() int {
	return int(NumWeaponKinds)*MaxLevel + len(d.Evolutions)*(EvolvedLevel-MaxLevel)
}

// MaxPower is the most power a player can hold: every weapon kind at MaxLevel, and each that evolves counting as EvolvedLevel.
func (d *Data) MaxPower() int { return d.maxPower() }

// Stacks returns how many stacks of boost or passive pickup k the player holds, 0 for the other kinds.
func (p *PlayerState) Stacks(k PickupKind) int {
	if b, ok := k.Boost(); ok {
		return p.Boosts[b]
	}
	if pk, ok := k.Passive(); ok {
		return p.Passives[pk]
	}
	return 0
}

// Evolution returns the evolution of weapon kind k, and false when it has none.
func (d *Data) Evolution(k WeaponKind) (*EvolutionData, bool) {
	if k >= NumWeaponKinds || !d.c.evolutions[k].ok {
		return nil, false
	}
	return &d.Evolutions[d.c.evolutions[k].index], true
}

// Pattern returns the pattern of weapon kind k's evolution, and false when it has none.
func (d *Data) Pattern(k WeaponKind) (PatternKind, bool) {
	if k >= NumWeaponKinds || !d.c.evolutions[k].ok {
		return 0, false
	}
	return d.c.evolutions[k].pattern, true
}

// Catalyst returns the pickup kind of weapon kind k's catalyst and the stacks its evolution needs, and false when k does not evolve.
func (d *Data) Catalyst(k WeaponKind) (PickupKind, int, bool) {
	if k >= NumWeaponKinds || !d.c.evolutions[k].ok {
		return 0, 0, false
	}
	e := &d.c.evolutions[k]
	return e.catalyst, e.need, true
}

// CanEvolve reports whether player p's weapon ws may evolve: it is not evolved yet, stands at MaxLevel and p holds the stacks of its catalyst the evolution needs.
func (d *Data) CanEvolve(p *PlayerState, ws WeaponState) bool {
	cat, need, ok := d.Catalyst(ws.Kind)
	return ok && !ws.Evolved && ws.Level >= MaxLevel && p.Stacks(cat) >= need
}

// EvolvedWeapons counts p's evolved weapons.
func (p *PlayerState) EvolvedWeapons() int {
	n := 0
	for _, ws := range p.WeaponList() {
		if ws.Evolved {
			n++
		}
	}
	return n
}

// Evolvable returns the lowest slot of p's weapons that may evolve (CanEvolve), or -1.
func (d *Data) Evolvable(p *PlayerState) int {
	for s, ws := range p.WeaponList() {
		if d.CanEvolve(p, ws) {
			return s
		}
	}
	return -1
}

// CatalystFor returns the weapon of p that card c brings closer to evolving: for a boost or passive card, the weapon not evolved yet whose catalyst it is while p holds fewer stacks than the evolution needs, at minLevel or above (the highest such); for a level card, its weapon when the level is its MaxLevel and p already holds the catalyst. It returns false for every other card.
func (d *Data) CatalystFor(p *PlayerState, c OfferCard, minLevel int) (WeaponKind, bool) {
	switch c.Kind {
	case OfferBoost, OfferPassive:
		best, found := WeaponKind(0), false
		top := 0
		for _, ws := range p.WeaponList() {
			cat, need, ok := d.Catalyst(ws.Kind)
			if !ok || ws.Evolved || cat != c.Pickup || ws.Level < minLevel || p.Stacks(cat) >= need {
				continue
			}
			if ws.Level > top {
				best, found, top = ws.Kind, true, ws.Level
			}
		}
		return best, found
	case OfferLevel:
		cat, need, ok := d.Catalyst(c.Weapon)
		if ok && p.Level(c.Weapon) == MaxLevel-1 && p.Stacks(cat) >= need {
			return c.Weapon, true
		}
	}
	return 0, false
}

// WeaponID returns the id the view names weapon ws by: its evolution's once it evolved, else its kind's.
func (d *Data) WeaponID(ws WeaponState) string {
	if ws.Evolved {
		if e, ok := d.Evolution(ws.Kind); ok {
			return e.ID
		}
	}
	return ws.Kind.String()
}

// EvolvedDPS estimates the damage a second weapon kind k's evolved pattern adds against one target in its reach, for a player holding boosts b, on top of what its orbit deals: the bots weigh students with it (package bot). It is 0 for a kind that does not evolve.
func (d *Data) EvolvedDPS(k WeaponKind, b Boosts) float64 {
	e, ok := d.Evolution(k)
	if !ok {
		return 0
	}
	lv := d.Stats(WeaponState{Kind: k, Level: MaxLevel, Evolved: true}, b)
	pt := &e.Pattern
	switch d.c.evolutions[k].pattern {
	case KindComet:
		return float64(lv.Damage*pt.DamageScale) / pt.Interval
	case KindTide:
		return float64(float64(lv.Count)*pt.Damage) / pt.Interval
	case KindVortex:
		// The hold comes once a pulse; for its length the wheel grinds every Every seconds.
		cycle := twoPi/lv.PulseSpeed + pt.HoldSeconds
		return float64(float64(lv.Damage*math.Floor(pt.HoldSeconds/pt.Every)) / cycle)
	case KindMeteor:
		return pt.Damage / pt.Interval
	case KindTempest:
		return float64(pt.Damage*math.Floor(pt.FieldSeconds/pt.Every)) / lv.ZapInterval
	}
	return 0
}

// Power returns what weapon ws adds to its player's power: its level, or EvolvedLevel once evolved.
func (ws WeaponState) Power() int {
	if ws.Evolved {
		return EvolvedLevel
	}
	return ws.Level
}
