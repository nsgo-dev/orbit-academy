package sim

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// CharacterData is one playable student, keyed by its skin: the weapon it starts every run with, the trait it plays with and the starlight it costs to unlock (0 for the free first one). The human's chosen character and the bots wearing the same skin play by the same entry (DESIGN.md, Characters).
type CharacterData struct {
	Skin   string    `yaml:"skin"`
	Weapon string    `yaml:"weapon"`
	Trait  TraitData `yaml:"trait"`
	Cost   int       `yaml:"cost"`
}

// TraitData is what a character's trait changes, each set number at the place the sim reads the matching value: AltarScale multiplies the steps a star altar must be held, DashScale the dash's cooldown and ShardScale the rune shards a level-up costs (rounded down, at least 1); Speed adds a fraction of player.speed and MaxHP adds base health, before the vigor passive multiplies it. A scale left out is 1, a number left out 0.
type TraitData struct {
	AltarScale float64 `yaml:"altarScale,omitempty"`
	DashScale  float64 `yaml:"dashScale,omitempty"`
	ShardScale float64 `yaml:"shardScale,omitempty"`
	Speed      float64 `yaml:"speed,omitempty"`
	MaxHP      float64 `yaml:"maxHP,omitempty"`
}

// scale returns a trait's scale, 1 when it is left out.
func scale(s float64) float64 {
	if s == 0 {
		return 1
	}
	return s
}

// MetaData tunes the meta progression that carries over between runs: what a run earns in starlight and the upgrades the shop sells for it (DESIGN.md, Meta progression).
type MetaData struct {
	Earn     EarnData      `yaml:"earn"`
	Upgrades []UpgradeData `yaml:"upgrades"`
}

// EarnData is what a finished run earns (Data.Starlight): Survival starlight for every SurvivalSeconds survived, up to the run's length; Altar for each star altar the human lit; Boss for each timeline boss and Elite for each elite the human defeated; a cleared chapter its ChapterData.ClearStarlight, and FirstClear more the first time it is cleared.
type EarnData struct {
	SurvivalSeconds float64 `yaml:"survivalSeconds"`
	Survival        int     `yaml:"survival"`
	Altar           int     `yaml:"altar"`
	Boss            int     `yaml:"boss"`
	Elite           int     `yaml:"elite"`
	FirstClear      int     `yaml:"firstClear"`
}

// Upgrade kinds: what one rank of an upgrade raises.
const (
	// UpgradeMaxHP adds Step to the base max health, before the vigor passive multiplies it.
	UpgradeMaxHP = "maxHP"
	// UpgradeSpeed adds Step, a fraction of player.speed, beside the swift passive.
	UpgradeSpeed = "speed"
	// UpgradeDamage multiplies every weapon's damage by 1 + Step a rank, a factor of its own beside the damage boost.
	UpgradeDamage = "damage"
	// UpgradePickup adds Step to the radius pickups are collected within.
	UpgradePickup = "pickupRadius"
	// UpgradeHeadStart gives, at rank 1, a second starting weapon at level 1 the player chooses (Loadout.Extra) and, at rank 2, the character's own weapon at level 2. It is the human's alone: the bots get the stat upgrades (MetaBonus), not a head start.
	UpgradeHeadStart = "headStart"
)

var upgradeKinds = []string{UpgradeMaxHP, UpgradeSpeed, UpgradeDamage, UpgradePickup, UpgradeHeadStart}

// UpgradeData is one permanent upgrade the shop sells: its kind, what each rank adds (unused by a head start) and the cost of each rank in order, which sets how many ranks it has.
type UpgradeData struct {
	ID    string  `yaml:"id"`
	Kind  string  `yaml:"kind"`
	Step  float64 `yaml:"step,omitempty"`
	Costs []int   `yaml:"costs,flow"`
}

// Ranks returns how many ranks the upgrade has.
func (u *UpgradeData) Ranks() int { return len(u.Costs) }

// MetaBonus is what a player's permanent upgrades add to it (Data.MetaBonus): base max health, a fraction of move speed, a fraction of weapon damage and pickup radius. The world gives every bot the human's, so the upgrades raise the whole field rather than only the human.
type MetaBonus struct {
	MaxHP, Speed, Damage, PickupRadius float64
}

// Loadout is what the human brings to a run beside the chapter: the character (by skin, "" for the first), the second weapon a head start gives (by weapon id, "" for none) and the ranks of the upgrades bought, by upgrade id.
type Loadout struct {
	Hero     string
	Extra    string
	Upgrades map[string]int
}

// Character returns the character wearing skin, and false when no character does.
func (d *Data) Character(skin string) (*CharacterData, bool) {
	i, ok := d.c.characters[skin]
	if !ok {
		return nil, false
	}
	return &d.Characters[i], true
}

// Signature returns the weapon character skin starts with, and false when skin is no character.
func (d *Data) Signature(skin string) (WeaponKind, bool) {
	c, ok := d.Character(skin)
	if !ok {
		return 0, false
	}
	k, _ := WeaponKindByID(c.Weapon)
	return k, true
}

// Upgrade returns the upgrade with id, and false when there is none.
func (d *Data) Upgrade(id string) (*UpgradeData, bool) {
	for i := range d.Meta.Upgrades {
		if d.Meta.Upgrades[i].ID == id {
			return &d.Meta.Upgrades[i], true
		}
	}
	return nil, false
}

// rankOf returns the rank of the upgrade of kind in ranks, kept to its ranks; 0 when the data has no such upgrade.
func (d *Data) rankOf(kind string, ranks map[string]int) (int, *UpgradeData) {
	for i := range d.Meta.Upgrades {
		u := &d.Meta.Upgrades[i]
		if u.Kind == kind {
			return min(max(ranks[u.ID], 0), u.Ranks()), u
		}
	}
	return 0, nil
}

// MetaBonus returns what upgrades at ranks (by upgrade id) add to a player; unknown ids are ignored and ranks kept to each upgrade's.
func (d *Data) MetaBonus(ranks map[string]int) MetaBonus {
	var m MetaBonus
	for i := range d.Meta.Upgrades {
		u := &d.Meta.Upgrades[i]
		v := float64(float64(min(max(ranks[u.ID], 0), u.Ranks())) * u.Step)
		switch u.Kind {
		case UpgradeMaxHP:
			m.MaxHP += v
		case UpgradeSpeed:
			m.Speed += v
		case UpgradeDamage:
			m.Damage += v
		case UpgradePickup:
			m.PickupRadius += v
		}
	}
	return m
}

// UpgradePower returns the sum of the ranks in ranks, each kept to its upgrade's: how far the shop has raised a player, which a run sent to the boards carries.
func (d *Data) UpgradePower(ranks map[string]int) int {
	n := 0
	for i := range d.Meta.Upgrades {
		u := &d.Meta.Upgrades[i]
		n += min(max(ranks[u.ID], 0), u.Ranks())
	}
	return n
}

// LoadoutSpec returns the spec of the human named name playing loadout l: its character's skin, the character's weapon at player.startLevel (one more with a head start's second rank) and, with a head start, the second weapon l.Extra at level 1, and the MetaBonus of its upgrades. An unknown character plays the first; an unknown second weapon, or the character's own, is left out.
func (d *Data) LoadoutSpec(name string, l Loadout) PlayerSpec {
	c, ok := d.Character(l.Hero)
	if !ok {
		c = &d.Characters[0]
	}
	sig, _ := WeaponKindByID(c.Weapon)
	head, _ := d.rankOf(UpgradeHeadStart, l.Upgrades)
	level := d.Player.StartLevel
	if head >= 2 {
		level++
	}
	spec := PlayerSpec{Name: name, Skin: c.Skin, Personality: -1, Meta: d.MetaBonus(l.Upgrades)}
	spec.Weapons = []WeaponState{{Kind: sig, Level: min(level, MaxLevel)}}
	if extra, ok := WeaponKindByID(l.Extra); ok && head >= 1 && extra != sig && d.Player.MaxWeapons > 1 {
		spec.Weapons = append(spec.Weapons, WeaponState{Kind: extra, Level: 1})
	}
	return spec
}

// RunSummary is what a finished run earns starlight for (Data.Starlight): its chapter, how long the human survived, the altars it lit, the timeline bosses and the elites it defeated, and whether it cleared the chapter, for the first time.
type RunSummary struct {
	Chapter        int
	Ticks          int64
	Altars         int
	Bosses, Elites int
	Cleared        bool
	FirstClear     bool
}

// Summary returns the run summary of player p of the world as it stands, survived up to now (a clear's time is when the final boss fell); firstClear is whether its clear, if it cleared the chapter, is the first.
func (w *World) Summary(p PlayerState, now int64, firstClear bool) RunSummary {
	won := w.won && !p.Bot
	return RunSummary{Chapter: w.chapter, Ticks: p.SurvivalTicks(now), Altars: p.Starlight, Bosses: p.BossKills, Elites: p.EliteKills, Cleared: won, FirstClear: won && firstClear}
}

// Starlight returns the starlight a finished run earns, as meta.earn and the chapter's clearStarlight set: survival (one share for every whole SurvivalSeconds, up to the run's length), the altars lit, the bosses and elites defeated, and a clear with its first-clear bonus.
func (d *Data) Starlight(r RunSummary) int {
	e := &d.Meta.Earn
	runTicks := int64(math.Round(d.Run.LengthSeconds * float64(d.World.TickRate)))
	per := int64(math.Round(e.SurvivalSeconds * float64(d.World.TickRate)))
	n := int(min(max(r.Ticks, 0), runTicks)/per) * e.Survival
	n += max(r.Altars, 0)*e.Altar + max(r.Bosses, 0)*e.Boss + max(r.Elites, 0)*e.Elite
	if r.Cleared {
		n += d.Chapters[min(max(r.Chapter, 0), len(d.Chapters)-1)].ClearStarlight
		if r.FirstClear {
			n += e.FirstClear
		}
	}
	return n
}

// mods are what a player's character and permanent upgrades change in its rules, worked out as it joins: base max health, the factor on its speed beside the swift passive's share, the factor on its weapons' damage, its collect radius, the steps an altar takes it to light and its dash's cooldown in steps. The rune shards' cost is read from the character as the cost is paid (Data.ShardCostFor), since the view shows it too.
type mods struct {
	baseHP, speed, damage, collect float64
	altar, dashCooldown            int
}

// playerMods works out the mods of a player wearing skin with meta bonus m.
func (w *World) playerMods(skin string, m MetaBonus) mods {
	d := w.data
	var t TraitData
	if c, ok := d.Character(skin); ok {
		t = c.Trait
	}
	return mods{
		baseHP:       d.BaseHP(skin, m),
		speed:        m.Speed + t.Speed,
		damage:       1 + m.Damage,
		collect:      d.Player.PickupRadius + m.PickupRadius + d.Pickups.Radius,
		altar:        max(1, int(math.Round(float64(d.Landmarks.Altar.HoldSeconds*scale(t.AltarScale))*w.t.rate))),
		dashCooldown: d.DashCooldown(skin),
	}
}

// BaseHP returns the base max health of a player wearing skin with meta bonus m, before the vigor passive multiplies it: player.maxHP with its Vitality and its character's trait.
func (d *Data) BaseHP(skin string, m MetaBonus) float64 {
	var t TraitData
	if c, ok := d.Character(skin); ok {
		t = c.Trait
	}
	return d.Player.MaxHP + m.MaxHP + t.MaxHP
}

// DashCooldown returns the steps a player wearing skin waits after a dash ends before the next, its character's trait applied.
func (d *Data) DashCooldown(skin string) int {
	if c, ok := d.Character(skin); ok && c.Trait.DashScale != 0 {
		return int(math.Round(float64(d.Player.Dash.Cooldown*c.Trait.DashScale) * float64(d.World.TickRate)))
	}
	return d.c.dashCooldown
}

// PlayerStats returns what weapon ws does for player p: Stats with p's boosts, its damage (orbit and zap) multiplied by p's Might (MetaBonus.Damage) as a factor of its own, as the world deals it (World.stats).
func (d *Data) PlayerStats(p *PlayerState, ws WeaponState) WeaponLevel {
	return withMight(d.Stats(ws, p.Boosts), 1+p.Meta.Damage)
}

// withMight returns lv with its damage (orbit and zap) multiplied by might, a player's Might factor.
func withMight(lv WeaponLevel, might float64) WeaponLevel {
	lv.Damage *= might
	lv.ZapDamage *= might
	return lv
}

// compileMeta checks the characters and the meta progression and indexes the characters by skin: the first character is free and every other costs something, every bot skin is a character's, every character's weapon exists and is its own, the traits' numbers are sane and every upgrade has a known kind, at most one upgrade each, and positive costs.
func (c *compiled) compileMeta(d *Data) error {
	if len(d.Characters) == 0 {
		return errors.New("characters: list at least one")
	}
	c.characters = map[string]int{}
	weapons := map[string]bool{}
	for i, ch := range d.Characters {
		if ch.Skin == "" {
			return fmt.Errorf("characters[%d] needs a skin", i)
		}
		if _, dup := c.characters[ch.Skin]; dup {
			return fmt.Errorf("characters: %s is listed twice", ch.Skin)
		}
		c.characters[ch.Skin] = i
		if _, ok := WeaponKindByID(ch.Weapon); !ok || weapons[ch.Weapon] {
			return fmt.Errorf("characters: %s's weapon %q is not a weapon, or another character's", ch.Skin, ch.Weapon)
		}
		weapons[ch.Weapon] = true
		if i == 0 && ch.Cost != 0 || i > 0 && ch.Cost <= 0 {
			return fmt.Errorf("characters: the first character must be free and every other cost something (%s costs %d)", ch.Skin, ch.Cost)
		}
		t := ch.Trait
		if !nonNegative(t.AltarScale, t.DashScale, t.ShardScale) || t.AltarScale > 2 || t.DashScale > 2 || t.ShardScale > 2 || t.Speed <= -0.5 || t.Speed > 1 || t.MaxHP <= -d.Player.MaxHP/2 || math.IsNaN(t.Speed) || math.IsNaN(t.MaxHP) {
			return fmt.Errorf("characters: %s's trait is out of range (scales in [0, 2], speed in (-0.5, 1], maxHP above half of player.maxHP below zero)", ch.Skin)
		}
		if cooldown := int(math.Round(float64(d.Player.Dash.Cooldown*scale(t.DashScale)) * float64(d.World.TickRate))); c.dashBreak > len(c.dashSpeeds)+cooldown {
			return fmt.Errorf("characters: %s's dash cooldown lets a dash start before player.dash.guardBreak ends", ch.Skin)
		}
	}
	for _, skin := range d.Bots.Skins {
		if _, ok := c.characters[skin]; !ok {
			return fmt.Errorf("bots: skin %q is no character's", skin)
		}
	}
	e := d.Meta.Earn
	if !positive(e.SurvivalSeconds) || e.Survival < 0 || e.Altar < 0 || e.Boss < 0 || e.Elite < 0 || e.FirstClear < 0 {
		return errors.New("meta.earn: survivalSeconds must be positive and the rest not negative")
	}
	seen := map[string]bool{}
	kinds := map[string]bool{}
	for _, u := range d.Meta.Upgrades {
		if u.ID == "" || seen[u.ID] {
			return fmt.Errorf("meta.upgrades: %q needs an id of its own", u.ID)
		}
		seen[u.ID] = true
		if !slices.Contains(upgradeKinds, u.Kind) || kinds[u.Kind] {
			return fmt.Errorf("meta.upgrades: %s's kind %q is unknown or another upgrade's", u.ID, u.Kind)
		}
		kinds[u.Kind] = true
		if len(u.Costs) == 0 || slices.ContainsFunc(u.Costs, func(n int) bool { return n <= 0 }) {
			return fmt.Errorf("meta.upgrades: %s needs at least one rank, each with a positive cost", u.ID)
		}
		if u.Kind == UpgradeHeadStart && len(u.Costs) > 2 || u.Kind != UpgradeHeadStart && !positive(u.Step) {
			return fmt.Errorf("meta.upgrades: %s needs a positive step, or as a head start at most 2 ranks", u.ID)
		}
	}
	for _, ch := range d.Chapters {
		if ch.ClearStarlight < 0 {
			return fmt.Errorf("chapter %s: clearStarlight must not be negative", ch.ID)
		}
	}
	return nil
}
