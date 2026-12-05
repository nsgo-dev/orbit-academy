package sim

// PlayerState is the plain-data state of one player. Prev is the position before the last Step, for interpolation.
type PlayerState struct {
	ID          PlayerID
	Name        string
	Skin        string
	Tint        int
	Bot         bool
	Personality int // index into Data.Bots.Personalities, -1 for humans
	Pos         Vec
	Prev        Vec
	Vel         Vec
	Facing      Vec
	Radius      float64
	HP          float64
	MaxHP       float64
	Alive       bool
	// InvulnTicks counts down the spawn protection; the view draws the player blinking while it is positive.
	InvulnTicks   int
	HitFlashTicks int
	MagnetTicks   int
	// DashTicks counts down the steps left of a dash in progress, along DashDir; DashCooldown counts down the steps until the player can dash again, from the dash's start, so it also covers the dash itself (Data.DashTicks).
	DashTicks    int
	DashCooldown int
	DashDir      Vec
	// Boosts counts the boost pickups collected since spawning; they raise every weapon's stats (Data.Stats).
	Boosts Boosts
	// Passives counts the passive items collected since spawning; they raise the player's own max health, speed, armour and regeneration (Data.PassiveTotal).
	Passives Passives
	// Starlight counts the star altars the player lit since spawning; it raises the damage they deal to the final boss (Data.StarlightScale).
	Starlight int
	// Shards counts the rune shards gathered toward the next rune-shard level-up, which costs Data.ShardCost(Power).
	Shards int
	// Offers are the chests' offers waiting for the player's Input.Choice, the first one first; NumOffers counts them. A player with MaxOffers waiting leaves chests where they lie.
	Offers    [MaxOffers]Offer
	NumOffers int
	// Kills counts the monsters the player defeated; Knockouts the other students.
	Kills     int
	Knockouts int
	// BossKills and EliteKills count the timeline bosses (not the final boss) and the elites (not the linger's hunters) a human player defeated; a bot's stay 0. A run's starlight counts them (Data.Starlight).
	BossKills  int
	EliteKills int
	// Meta is what the player's permanent upgrades add to it (PlayerSpec.Meta); a bot has the human's.
	Meta         MetaBonus
	Power        int
	Weapons      [MaxWeapons]WeaponState
	NumWeapons   int
	SpawnTick    int64
	DeathTick    int64
	Tier         int
	FurthestTier int
	BestWeapon   WeaponState
	// KilledBy is what defeated the player, the zero Killer while it stands or when nothing in particular did.
	KilledBy Killer
	// Rank is the player's place in the standings (1 for the top) out of RankOf ranked players when its run ended: at its fall, or for the human at the victory too. Both are 0 before.
	Rank, RankOf int
}

// OfferKind is what a card of an offer gives.
type OfferKind uint8

// Offer card kinds.
const (
	// OfferWeapon is a weapon kind the player does not own, at level 1.
	OfferWeapon OfferKind = iota + 1
	// OfferLevel is +1 level for an owned weapon.
	OfferLevel
	// OfferBoost is a stack of the boost Pickup gives.
	OfferBoost
	// OfferPassive is a stack of the passive item Pickup gives.
	OfferPassive
	// OfferHeal heals Data.Pickups.Offers.Heal; it fills an offer only when nothing else is left to offer.
	OfferHeal
	// OfferEvolve evolves an owned weapon (Data.CanEvolve); an offer rolled while one may evolve holds it as its first card.
	OfferEvolve
)

// OfferCard is one card of an offer: its kind, the weapon of a weapon, level or evolve card, and the pickup kind of a boost or passive card.
type OfferCard struct {
	Kind   OfferKind
	Weapon WeaponKind
	Pickup PickupKind
}

// Offer is a choice of up to OfferCards cards a chest gives; a player takes one with Input.Choice.
type Offer struct {
	Cards    [OfferCards]OfferCard
	NumCards int
}

// CardList returns the offer's cards.
func (o *Offer) CardList() []OfferCard { return o.Cards[:o.NumCards] }

// Killer is what defeated a player: another player, by id with the name and skin it had then (a fallen bot leaves the world), a kind of monster, or a sigil (Kind RefSigil).
type Killer struct {
	Kind    RefKind
	Player  PlayerID
	Name    string
	Skin    string
	Monster MonsterKind
}

// WeaponState is one owned weapon. Evolved is set once it has evolved (Data.Evolutions), which it does at MaxLevel. ReverseTicks is positive while a clash makes the weapon spin backwards.
type WeaponState struct {
	Kind         WeaponKind
	Level        int
	Evolved      bool
	ReverseTicks int
}

// WeaponList returns the owned weapons.
func (p *PlayerState) WeaponList() []WeaponState { return p.Weapons[:p.NumWeapons] }

// Level returns the level of the given weapon kind, or 0 when the player does not own it.
func (p *PlayerState) Level(k WeaponKind) int {
	for _, w := range p.Weapons[:p.NumWeapons] {
		if w.Kind == k {
			return w.Level
		}
	}
	return 0
}

// SurvivalTicks returns how long the player has lived, up to its death.
func (p *PlayerState) SurvivalTicks(now int64) int64 {
	if !p.Alive {
		return p.DeathTick - p.SpawnTick
	}
	return now - p.SpawnTick
}

// MonsterMode is what a monster is doing, for the view's poses.
type MonsterMode uint8

// Monster modes.
const (
	ModeWalk MonsterMode = iota
	ModeWindup
	ModeCharge
)

// MonsterState is the plain-data state of one monster.
type MonsterState struct {
	ID   MonsterID
	Kind MonsterKind
	Tier int
	Boss bool
	// Elite marks an elite variant: tougher, larger and sure to drop a chest (Data.Events.Elite).
	Elite  bool
	Pos    Vec
	Prev   Vec
	Vel    Vec
	Radius float64
	HP     float64
	MaxHP  float64
	Damage float64
	Speed  float64
	Mode   MonsterMode
	// ModeTicks is how many ticks are left in the current mode: of a wind-up or a charge, or until a hopper's next hop.
	ModeTicks int
	// Aim is the direction a charging monster locked in as its wind-up began and charges along: the lane its wind-up telegraphs.
	Aim           Vec
	HitFlashTicks int
	SpawnTick     int64
	// Owner is the player the monster was spawned for: the human for the spawns around the camera and the boss, a bot for its local spawns, inherited by a boss's split. Zero for none.
	Owner PlayerID
	// Target is the player the monster is going for this tick, or zero while it wanders.
	Target PlayerID
}

// PickupState is the plain-data state of one pickup lying on the ground.
type PickupState struct {
	ID PickupID
	// Kind is what the pickup does; Weapon and Level are set for PickupWeapon.
	Kind   PickupKind
	Weapon WeaponKind
	Level  int
	Pos    Vec
	Prev   Vec
	Radius float64
	// Dropped is true for pickups dropped by the defeated, false for pickups generated with a chunk.
	Dropped bool
	// Ready is false during the short pop after a drop, while the pickup cannot be collected.
	Ready bool
	// Attractor is the player whose magnet pulls this pickup, or zero.
	Attractor PlayerID
	SpawnTick int64
}

// ItemState is one orbiting weapon item.
type ItemState struct {
	Owner PlayerID
	Slot  int
	Index int
	Kind  WeaponKind
	Level int
	// Evolved tells the items of an evolved weapon (WeaponState.Evolved).
	Evolved bool
	Pos     Vec
	Prev    Vec
	Radius  float64
	// Angle is the item's orbit angle in radians, for rotating its sprite.
	Angle float64
	// Regrow is how far a shattered item has grown back, from 0 as it shatters towards 1; View.RegrowingAt lists those. A whole item's is 0.
	Regrow float64
}

// ChunkKey is a chunk's grid coordinate.
type ChunkKey struct {
	X, Y int32
}

// Decoration is one visual-only decoration. Kind indexes Data.Chunks.Kinds.
type Decoration struct {
	Kind  int
	Pos   Vec
	Scale float64
	Flip  bool
}

// ChunkState is one loaded chunk: its tier (for the ground tint) and its decorations.
type ChunkState struct {
	Key            ChunkKey
	Tier           int
	NumDecorations int
	Decorations    [MaxDecorations]Decoration
}

// DecorationList returns the chunk's decorations.
func (c *ChunkState) DecorationList() []Decoration { return c.Decorations[:c.NumDecorations] }

// EventKind says what happened.
type EventKind uint8

// Event kinds.
const (
	// EventHit: Target took Amount damage at Pos from player Source's Weapon, or from monster Attacker when Source is zero.
	EventHit EventKind = iota + 1
	// EventKill: Source defeated Target at Pos.
	EventKill
	// EventDeath: player Target died at Pos; Source is the killer player or zero.
	EventDeath
	// EventPickup: player Source collected a pickup of kind Pickup (Weapon, Level for weapon pickups) at Pos.
	EventPickup
	// EventLevelUp: player Source's Weapon reached Level.
	EventLevelUp
	// EventNewWeapon: player Source gained Weapon at Level.
	EventNewWeapon
	// EventHeal: player Source healed Amount.
	EventHeal
	// EventMagnet: player Source's magnet turned on.
	EventMagnet
	// EventClash: weapons of Source and Other bounced off each other at Pos: their levels were equal, or the weaker one was its weapon's last whole item.
	EventClash
	// EventZap: Source's cloud at Pos zapped Chain[:ChainN] (positions) and ChainRefs[:ChainN] (targets).
	EventZap
	// EventSpawn: Target (a monster or a player) appeared at Pos; Boss marks the boss.
	EventSpawn
	// EventBoost: player Source's boost from Pickup rose to Level stacks; Amount is 0 when it was already at its most (Data.Pickups.Boosts).
	EventBoost
	// EventVictory: the final boss (Monster) fell at Pos while the human (Target) stood, which wins the run; Source is the player who struck the last blow, or zero. Every other monster is dispelled in the same step, each with an EventKill whose Source is zero.
	EventVictory
	// EventWarning: a boss (Monster) arrives at Pos in Data.Events.WarnSeconds; the world lists it in View.Warnings until then.
	EventWarning
	// EventDash: player Source started a dash from Pos along its DashDir.
	EventDash
	// EventPassive: player Source's passive from Pickup rose to Level stacks; Amount is 0 when it was already at its most (Data.Pickups.Passives).
	EventPassive
	// EventShard: player Source gathered a rune shard that did not yet buy a level-up: it holds Level of the Amount the next one costs.
	EventShard
	// EventOffer: player Source opened a chest at Pos and has an offer to choose from (PlayerState.Offers); Level is how many offers now wait.
	EventOffer
	// EventLandmark: the Landmark at Pos changed to Phase: an altar Source began to hold (LandmarkActive) or lit (LandmarkDone), or that went back to waiting (LandmarkIdle, Source zero); a vault whose guard (Target) Source woke (LandmarkActive), that Source opened by defeating it (LandmarkDone), or whose guard left (LandmarkIdle).
	EventLandmark
	// EventObjective: the human (Source) completed objective Level (counted from 0) at Pos; its reward drops at Pos.
	EventObjective
	// EventShatter: Source's Weapon at Level shattered an item of Other's OtherWeapon at the lower OtherLevel, at Pos; the item grows back after Data.Combat.ShatterRegrowSeconds.
	EventShatter
	// EventSigil: a sigil began to show at Pos, in a volley that fell for player Target (View.HazardAt lists it until it bursts).
	EventSigil
	// EventBurst: a sigil of player Target's volley burst at Pos; the players it caught took EventHit with no Source and no Attacker.
	EventBurst
	// EventClimaxBegin: the run's climax began (Data.Events' climax entry); Target is the human.
	EventClimaxBegin
	// EventEvolve: player Source's Weapon evolved (Data.Evolutions) at Pos.
	EventEvolve
	// EventMeteor: a meteor of player Source's Weapon landed at Pos with blast Amount (its radius); the targets it caught took EventHit.
	EventMeteor
)

// Event is one thing that happened during a Step, for the view's juice and sounds. It is plain data.
type Event struct {
	Kind EventKind
	Tick int64
	// Source is the acting player: the attacker, the collector, the one levelling up. Zero when a monster attacked.
	Source PlayerID
	// Attacker is the monster that dealt a hit, when Source is zero.
	Attacker MonsterID
	Target   Ref
	Other    PlayerID
	Pos      Vec
	Amount   float64
	Weapon   WeaponKind
	Level    int
	Pickup   PickupKind
	Monster  MonsterKind
	// OtherWeapon and OtherLevel are the shattered item's weapon and level in an EventShatter.
	OtherWeapon WeaponKind
	OtherLevel  int
	// Heavy marks hits that shake the screen.
	Heavy bool
	// Boss marks a boss's spawn, kill or warning; Elite an elite's spawn or kill.
	Boss  bool
	Elite bool
	// Landmark and Phase describe an EventLandmark.
	Landmark  LandmarkKind
	Phase     LandmarkPhase
	ChainN    int
	Chain     [MaxZapTargets]Vec
	ChainRefs [MaxZapTargets]Ref
}

// WarningState is a boss on its way: Monster arrives at Pos on tick Tick, which the view telegraphs with a rune on the ground there.
type WarningState struct {
	Monster MonsterKind
	Pos     Vec
	// Start is the tick the warning began on, Tick the one the boss arrives on.
	Start, Tick int64
	// hpScale is the timeline entry's HPScale for the boss.
	hpScale float64
}

// HazardState is a sigil on the ground (Data.Hazards.Sigils): it showed from tick Start and bursts at Pos on tick Tick, dealing Damage to every player whose body reaches within Radius of Pos. Target is the player whose volley it fell in.
type HazardState struct {
	Pos         Vec
	Radius      float64
	Start, Tick int64
	Target      PlayerID
	Damage      float64
}

// LandmarkKind is what a landmark is.
type LandmarkKind uint8

// Landmark kinds.
const (
	// LandmarkAltar is a star altar: hold its circle through a wave for an offer.
	LandmarkAltar LandmarkKind = iota + 1
	// LandmarkVault is a sealed vault: defeat its elite guard and it opens with a large reward.
	LandmarkVault
)

// LandmarkPhase is where a landmark stands.
type LandmarkPhase uint8

// Landmark phases.
const (
	// LandmarkIdle is an altar waiting for a player or a vault whose guard sleeps.
	LandmarkIdle LandmarkPhase = iota
	// LandmarkActive is an altar being held or a vault whose guard is awake.
	LandmarkActive
	// LandmarkDone is a lit altar or an opened vault; it stays so for the rest of the run.
	LandmarkDone
)

// LandmarkState is one landmark in a loaded chunk. Key, the chunk it stands in, identifies it: chunk generation places at most one landmark per chunk, the same every time the chunk loads, and one done stays done.
type LandmarkState struct {
	Key   ChunkKey
	Kind  LandmarkKind
	Pos   Vec
	Tier  int
	Phase LandmarkPhase
	// Holder is the player holding an active altar; Guard is an awake vault's guard.
	Holder PlayerID
	Guard  MonsterID
	// Held counts the steps an active altar has been held, of Data's HoldSeconds; Contested is set while another player stands in its circle, which stops the hold.
	Held      int
	Contested bool
}

// ObjectiveState is the human's current objective: Index of Count (Index equals Count once every one is done), its data, and where the HUD's arrow points to make progress on it, when HasTarget. While Waiting, the objective is not given yet (it is given At seconds into the run) and the arrow points, as it does once every objective is done, to the nearest landmark not done yet in the area the human stands in (Data.AreaTiers).
type ObjectiveState struct {
	Index, Count int
	Kind         string
	Tier         int
	Waiting      bool
	At           float64
	Target       Vec
	HasTarget    bool
	// Landmark is the kind of landmark the target is, or zero for a place or a monster.
	Landmark LandmarkKind
}

// Done reports whether every objective is done.
func (o ObjectiveState) Done() bool { return o.Index >= o.Count }
