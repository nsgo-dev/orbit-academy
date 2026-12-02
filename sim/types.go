package sim

import "math"

// PlayerID identifies a player for the lifetime of a world. Zero means no player.
type PlayerID uint32

// MonsterID identifies a monster for the lifetime of a world. Zero means no monster.
type MonsterID uint32

// PickupID identifies a pickup. Chunk pickups have the high bit set and an id derived from their chunk and index, so a regenerated chunk gives its pickups the same ids.
type PickupID uint64

// MonsterKind indexes Data.Monsters.
type MonsterKind uint8

// WeaponKind is one of the five weapon kinds, in the order of Data.Weapons.
type WeaponKind uint8

// Weapon kinds.
const (
	WeaponStar WeaponKind = iota
	WeaponBubble
	WeaponYoyo
	WeaponLolly
	WeaponZap
	NumWeaponKinds
)

var weaponIDs = [NumWeaponKinds]string{"star", "bubble", "yoyo", "lolly", "zap"}

// String returns the weapon's data id.
func (k WeaponKind) String() string {
	if k < NumWeaponKinds {
		return weaponIDs[k]
	}
	return "unknown"
}

// WeaponKindByID returns the weapon kind with the given data id.
func WeaponKindByID(id string) (WeaponKind, bool) {
	for i, s := range weaponIDs {
		if s == id {
			return WeaponKind(i), true
		}
	}
	return 0, false
}

// PickupKind is what a pickup does when collected.
type PickupKind uint8

// Pickup kinds.
const (
	PickupCandy PickupKind = iota
	PickupBox
	PickupWeapon
	PickupHeart
	PickupMagnet
	PickupMight
	PickupHaste
	PickupReach
	PickupMulti
	PickupVigor
	PickupSwift
	PickupGuard
	PickupRegen
	NumPickupKinds
)

var pickupIDs = [NumPickupKinds]string{"candy", "box", "weapon", "heart", "magnet", "might", "haste", "reach", "multi", "vigor", "swift", "guard", "regen"}

// Boost returns the stat a boost pickup raises, and false for the other kinds.
func (k PickupKind) Boost() (BoostKind, bool) {
	if k >= PickupMight && k <= PickupMulti {
		return BoostKind(k - PickupMight), true
	}
	return 0, false
}

// BoostKind is a stat that boost pickups raise for every weapon a player owns.
type BoostKind uint8

// Boost kinds, in the order of their pickups (PickupMight..PickupMulti).
const (
	BoostDamage BoostKind = iota
	BoostSpeed
	BoostReach
	BoostCount
	NumBoostKinds
)

var boostIDs = [NumBoostKinds]string{"damage", "speed", "reach", "count"}

// String returns the boost kind's id, the key it has under pickups.boosts in data.yaml.
func (k BoostKind) String() string {
	if k < NumBoostKinds {
		return boostIDs[k]
	}
	return "unknown"
}

// Boosts counts the stacks of each boost a player holds.
type Boosts [NumBoostKinds]int

// Passive returns the passive a passive item pickup raises, and false for the other kinds.
func (k PickupKind) Passive() (PassiveKind, bool) {
	if k >= PickupVigor && k <= PickupRegen {
		return PassiveKind(k - PickupVigor), true
	}
	return 0, false
}

// PassiveKind is a stat of the player itself that passive item pickups raise: the second growth axis beside the weapons and their boosts.
type PassiveKind uint8

// Passive kinds, in the order of their pickups (PickupVigor..PickupRegen).
const (
	PassiveVigor PassiveKind = iota
	PassiveSwift
	PassiveGuard
	PassiveRegen
	NumPassiveKinds
)

var passiveIDs = [NumPassiveKinds]string{"vigor", "swift", "guard", "regen"}

// String returns the passive kind's id, the key it has under pickups.passives in data.yaml.
func (k PassiveKind) String() string {
	if k < NumPassiveKinds {
		return passiveIDs[k]
	}
	return "unknown"
}

// Passives counts the stacks of each passive item a player holds.
type Passives [NumPassiveKinds]int

// String returns the pickup kind's id.
func (k PickupKind) String() string {
	if k < NumPickupKinds {
		return pickupIDs[k]
	}
	return "unknown"
}

// PickupKindByID returns the pickup kind with the given id.
func PickupKindByID(id string) (PickupKind, bool) {
	for i, s := range pickupIDs {
		if s == id {
			return PickupKind(i), true
		}
	}
	return 0, false
}

// RefKind says what a Ref points at.
type RefKind uint8

// Ref kinds.
const (
	RefNone RefKind = iota
	RefPlayer
	RefMonster
	// RefSigil is a sigil (Data.Hazards.Sigils). Sigils have no id: it only names what felled a player (Killer), never a Ref's target.
	RefSigil
)

// Ref names a player or a monster by id.
type Ref struct {
	Kind RefKind
	ID   uint32
}

// PlayerRef returns a Ref to a player.
func PlayerRef(id PlayerID) Ref { return Ref{Kind: RefPlayer, ID: uint32(id)} }

// MonsterRef returns a Ref to a monster.
func MonsterRef(id MonsterID) Ref { return Ref{Kind: RefMonster, ID: uint32(id)} }

// Input is one player's intent for one tick. Move is clamped to length 1; NaN and infinite values count as zero.
type Input struct {
	MoveX, MoveY float64
	// Dash asks for a dash this tick, in the direction of Move, or the way the player faces when Move is zero. It is ignored while the player is dashing or its dash is cooling down (PlayerState.DashCooldown), so a caller may send it as a press or keep sending it while the press waits.
	Dash bool
	// Choice takes a card of the first offer waiting for the player (PlayerState.Offers[0]): 1 for its first card up to its NumCards, 0 for none. A choice with no offer waiting, or past the offer's cards, does nothing. The card applies before the player moves.
	Choice int
}

// PlayerInput pairs an input with the player it belongs to.
type PlayerInput struct {
	Player PlayerID
	Input  Input
}

// Vec is a 2D vector in world units, Y pointing down. Its helpers round every product explicitly so the compiler cannot fuse a multiply and an add, which keeps results identical on amd64 and arm64.
type Vec struct {
	X, Y float64
}

// Add returns a+b.
func (a Vec) Add(b Vec) Vec { return Vec{a.X + b.X, a.Y + b.Y} }

// Sub returns a-b.
func (a Vec) Sub(b Vec) Vec { return Vec{a.X - b.X, a.Y - b.Y} }

// Scale returns a*s.
func (a Vec) Scale(s float64) Vec { return Vec{float64(a.X * s), float64(a.Y * s)} }

// AddScaled returns a + b*s.
func (a Vec) AddScaled(b Vec, s float64) Vec {
	return Vec{a.X + float64(b.X*s), a.Y + float64(b.Y*s)}
}

// Dot returns the dot product.
func (a Vec) Dot(b Vec) float64 { return float64(a.X*b.X) + float64(a.Y*b.Y) }

// LenSq returns the squared length.
func (a Vec) LenSq() float64 { return a.Dot(a) }

// Len returns the length.
func (a Vec) Len() float64 { return math.Sqrt(a.LenSq()) }

// DistSq returns the squared distance to b.
func (a Vec) DistSq(b Vec) float64 { return b.Sub(a).LenSq() }

// Dist returns the distance to b.
func (a Vec) Dist(b Vec) float64 { return math.Sqrt(a.DistSq(b)) }

// Normalize returns a unit vector in a's direction, or zero for a zero vector.
func (a Vec) Normalize() Vec {
	l := a.Len()
	if l == 0 {
		return Vec{}
	}
	return Vec{a.X / l, a.Y / l}
}

// Perp returns a rotated a quarter turn.
func (a Vec) Perp() Vec { return Vec{-a.Y, a.X} }

// MoveTowards moves a towards b by at most maxDelta.
func (a Vec) MoveTowards(b Vec, maxDelta float64) Vec {
	d := b.Sub(a)
	l := d.Len()
	if l <= maxDelta || l == 0 {
		return b
	}
	return a.AddScaled(d, maxDelta/l)
}

// Lerp interpolates from a to b; the view uses it with Prev and Pos.
func (a Vec) Lerp(b Vec, t float64) Vec { return a.AddScaled(b.Sub(a), t) }

const (
	twoPi     = 2 * math.Pi
	invTwoPi  = 1 / (2 * math.Pi)
	halfPi    = math.Pi / 2
	invHalfPi = 2 / math.Pi
)

// sincos returns the sine and cosine of x from a fixed polynomial with explicit rounding, so orbit positions match bit for bit on every architecture (math.Sin may use fused multiply-adds on arm64).
func sincos(x float64) (s, c float64) {
	k := math.Floor(float64(x*invTwoPi) + 0.5)
	r := x - float64(k*twoPi)
	q := math.Floor(float64(r*invHalfPi) + 0.5)
	y := r - float64(q*halfPi)
	y2 := float64(y * y)
	ps := -1.0 / 39916800
	ps = float64(ps*y2) + 1.0/362880
	ps = float64(ps*y2) - 1.0/5040
	ps = float64(ps*y2) + 1.0/120
	ps = float64(ps*y2) - 1.0/6
	sy := y + float64(float64(y*y2)*ps)
	pc := 1.0 / 479001600
	pc = float64(pc*y2) - 1.0/3628800
	pc = float64(pc*y2) + 1.0/40320
	pc = float64(pc*y2) - 1.0/720
	pc = float64(pc*y2) + 1.0/24
	pc = float64(pc*y2) - 0.5
	cy := 1 + float64(y2*pc)
	switch int(q) & 3 {
	case 0:
		return sy, cy
	case 1:
		return cy, -sy
	case 2:
		return -sy, -cy
	default:
		return -cy, sy
	}
}

// wrapAngle keeps an angle in [0, 2π).
func wrapAngle(a float64) float64 {
	for a >= twoPi {
		a -= twoPi
	}
	for a < 0 {
		a += twoPi
	}
	return a
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Rect is an axis-aligned rectangle in world units.
type Rect struct {
	Min, Max Vec
}

// Center returns the middle of r.
func (r Rect) Center() Vec {
	return Vec{float64(0.5 * (r.Min.X + r.Max.X)), float64(0.5 * (r.Min.Y + r.Max.Y))}
}
