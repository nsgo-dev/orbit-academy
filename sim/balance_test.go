package sim

import (
	"fmt"
	"testing"
)

// balanceRun plays the human walking slow circles near the origin with idle bots for the given number of seconds and reports what happened to it.
type balanceStats struct {
	alive      bool
	hp         float64
	minHP      float64
	power      int
	weapons    int
	pickups    int
	kills      int
	nearby     float64
	spawned    int
	maxPickGap float64
	pvpDamage  float64
	kinds      [NumPickupKinds]int
	levelUps   int
	mobDamage  float64
	// at holds the human's running totals at the end of minutes 1, 3 and 5, for the runs that last that long.
	at [3]progress
	// won is whether the human defeated the final boss; seconds is how long the run lasted, to the fall, the victory or the end of the time given.
	won     bool
	seconds float64
	// tier is the danger tier the human stood in at the end.
	tier int
	// powerAt is the human's power at the end of each of powerMinutes, for the runs that last that long; passives is what it held at the end.
	powerAt  [len(powerMinutes)]int
	passives Passives
	// drops counts the pickups the defeated dropped anywhere; maxDrops is the most dropped pickups lying in the world at once, and maxDropsNear the most within 600 units of the human, about a screen.
	drops, maxDrops, maxDropsNear int
	// tierAt12 is the danger tier the human stood in at minute 12 (-1 when it fell before), furthest the furthest it reached; objectives counts the objectives it completed and objectiveAt the second each was; altars and vaults count the altars it lit and the vaults it opened.
	tierAt12, furthest int
	objectives         int
	objectiveAt        []float64
	altars, vaults     int
	boosts             Boosts
	starlight          int
}

// progress is how far the human got by some minute.
type progress struct {
	pickups, kills, levelUps int
}

// progressMinutes are the minutes balanceStats.at reports.
var progressMinutes = [3]int{1, 3, 5}

// powerMinutes are the minutes balanceStats.powerAt reports.
var powerMinutes = [...]int{5, 8, 10, 15}

// maxPower is the most power a player can reach: every weapon kind at MaxLevel.
const maxPower = int(NumWeaponKinds) * MaxLevel

// fighter plays like a casual human: grab a nearby pickup, otherwise walk into the nearest monster so the orbit sweeps it, keep away from crowds, back away from the monsters at its side when hurt, otherwise roam in a slow circle.
type fighter struct {
	mons []MonsterState
	pks  []PickupState
}

// Below fighterDanger of its health the fighter is hurt and backs away from the monsters within fighterBackOff units.
const (
	fighterDanger  = 0.5
	fighterBackOff = 100
)

func (f *fighter) input(w *World, id PlayerID) PlayerInput {
	return f.steer(w, id, Vec{}, false)
}

// follow plays as input does but follows the objective's arrow, as a player reading the HUD would: with nothing to pick up close by and no danger, it walks to the objective's target (World.Objective) rather than to the nearest monster or round in a circle, sweeping what it meets on the way; holding a star altar, it stands in the middle of the circle and lets its orbit take the wave, unless it is hurt.
func (f *fighter) follow(w *World, id PlayerID) PlayerInput {
	v := w.View()
	p, ok := v.Player(id)
	if !ok || !p.Alive {
		return PlayerInput{Player: id}
	}
	// Once the final boss is out it fights as the fighter does, so the two meet it alike and only what they bring to it differs.
	if v.Tick() >= v.RunTicks() {
		return f.input(w, id)
	}
	for i := range v.LandmarkCount() {
		l := v.LandmarkAt(i)
		if l.Kind != LandmarkAltar || l.Phase != LandmarkActive || l.Holder != id {
			continue
		}
		// Hurt, it fights as it always does, backing away from the monsters at its side, and comes back to the circle when it can.
		if p.HP < fighterDanger*p.MaxHP {
			return f.steer(w, id, l.Pos, true)
		}
		if d := l.Pos.Sub(p.Pos); d.Len() > v.Data().Landmarks.Altar.Radius*0.4 {
			dir := d.Normalize()
			return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
		}
		return PlayerInput{Player: id}
	}
	o := v.Objective()
	return f.steer(w, id, o.Target, o.HasTarget)
}

// steer is the fighter's play, walking to goal when hasGoal instead of chasing the nearest monster or circling once nothing is close enough to pick up.
func (f *fighter) steer(w *World, id PlayerID, goal Vec, hasGoal bool) PlayerInput {
	v := w.View()
	p, ok := v.Player(id)
	if !ok || !p.Alive {
		return PlayerInput{Player: id}
	}
	// Test bots keep out of the human's way; hunting is the bot package's decision.
	if hid, ok := v.Human(); ok && p.Bot {
		if h, ok := v.Player(hid); ok && h.Alive && p.Pos.DistSq(h.Pos) < 350*350 {
			dir := p.Pos.Sub(h.Pos).Normalize()
			return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
		}
	}
	f.pks = v.PickupsNear(p.Pos, 260, f.pks[:0])
	best, target := 1e18, Vec{}
	for _, pk := range f.pks {
		if d := p.Pos.DistSq(pk.Pos); pk.Ready && d < best {
			best, target = d, pk.Pos
		}
	}
	f.mons = v.MonstersNear(p.Pos, 420, f.mons[:0])
	crowd, close := 0, 0
	var away, awayClose Vec
	for _, m := range f.mons {
		d := p.Pos.DistSq(m.Pos)
		if d < 70*70 {
			crowd++
		}
		dir := p.Pos.Sub(m.Pos).Normalize()
		away = away.Add(dir)
		if d < fighterBackOff*fighterBackOff {
			close++
			awayClose = awayClose.Add(dir)
		}
	}
	// Hurt, it steps back only from the monsters at its side and otherwise keeps fighting, as a player does: running from every monster in sight outruns the swarm, so it kills nothing, picks up nothing and never heals, and drifts out into the deadlier tiers.
	danger := p.HP < fighterDanger*p.MaxHP && close > 0
	if danger && crowd < 3 {
		away = awayClose
	}
	if (danger || crowd >= 3) && len(f.mons) > 0 {
		if best < 1e18 && best < 120*120 {
			away = away.Add(target.Sub(p.Pos).Normalize())
		}
		dir := away.Normalize()
		return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
	}
	if best == 1e18 && hasGoal && p.Pos.DistSq(goal) > 24*24 {
		dir := goal.Sub(p.Pos).Normalize()
		return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
	}
	if best == 1e18 {
		for _, m := range f.mons {
			if d := p.Pos.DistSq(m.Pos); d < best {
				best, target = d, m.Pos
			}
		}
		if best < 1e18 && best < 30*30 {
			return PlayerInput{Player: id}
		}
	}
	if best == 1e18 {
		return circleInput(id, w.Tick(), 1500)
	}
	dir := target.Sub(p.Pos).Normalize()
	return PlayerInput{Player: id, Input: Input{MoveX: dir.X, MoveY: dir.Y}}
}

// fighterPicks is how the fighter rates the cards of an offer: a new weapon kind first, then a boost for every weapon, then a level, then a passive item; the heal card only when it is low.
var fighterPicks = [...]float64{OfferWeapon: 4, OfferBoost: 3, OfferLevel: 2, OfferPassive: 1, OfferHeal: 0}

// fighterChoice is the card the fighter takes from player p's first offer waiting, 0 without one: the best by fighterPicks, the heal card first below fighterDanger of its health, the first card on a tie.
func fighterChoice(p PlayerState) int {
	if p.NumOffers == 0 {
		return 0
	}
	best, choice := -1.0, 0
	for i, c := range p.Offers[0].CardList() {
		v := fighterPicks[c.Kind]
		if c.Kind == OfferHeal && p.HP < fighterDanger*p.MaxHP {
			v = 5
		}
		if v > best {
			best, choice = v, i+1
		}
	}
	return choice
}

func balanceRun(t *testing.T, seed uint64, seconds int, hp float64) balanceStats {
	d := DefaultData()
	if hp > 0 {
		d.Player.MaxHP = hp
	}
	return balanceRunData(t, d, seed, seconds, playFight)
}

// play is how the human of a balance run plays.
type play uint8

const (
	// playFight is the fighter, which stays about where it is: near the academy, in the first area.
	playFight play = iota
	// playStill stands where it starts, as a new player still finding the controls might.
	playStill
	// playFollow is the fighter following the objectives' arrow.
	playFollow
	// playHome is the fighter kept to the first area, the academy courtyard: past homeRadius from the origin it walks back.
	playHome
)

// homeRadius is how far from the origin the fighter of playHome roams: well inside the courtyard's tiers.
const homeRadius = 2400

// balanceRunData is balanceRun on data d with the human playing as how says, while the bots play as the fighter.
func balanceRunData(t *testing.T, d *Data, seed uint64, seconds int, how play) balanceStats {
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, seed, true)
	h := w.AddPlayer(HumanSpec("me"))
	st := balanceStats{minHP: d.Player.MaxHP, tierAt12: -1}
	last := int64(0)
	var lastDrop PickupID
	var f fighter
	var in []PlayerInput
	for n := 0; n < seconds*d.World.TickRate; n++ {
		// Bots play like the human here; the real bot brain lives in package bot.
		in = in[:0]
		for i := 0; i < w.View().PlayerCount(); i++ {
			p := w.View().PlayerAt(i)
			pi := PlayerInput{Player: p.ID}
			switch {
			case p.ID == h && how == playFollow:
				pi = f.follow(w, p.ID)
			case p.ID == h && how == playHome:
				pi = f.steer(w, p.ID, Vec{}, p.Pos.LenSq() > homeRadius*homeRadius)
			case p.ID != h || how == playFight:
				pi = f.input(w, p.ID)
			}
			pi.Input.Choice = fighterChoice(p)
			in = append(in, pi)
		}
		w.Step(in)
		for _, e := range w.Events() {
			switch {
			case e.Kind == EventPickup && e.Source == h:
				st.pickups++
				st.kinds[e.Pickup]++
				st.maxPickGap = max(st.maxPickGap, float64(w.Tick()-last)/float64(d.World.TickRate))
				last = w.Tick()
			case (e.Kind == EventLevelUp || e.Kind == EventNewWeapon) && e.Source == h:
				st.levelUps++
			case e.Kind == EventSpawn && e.Target.Kind == RefMonster:
				st.spawned++
			case e.Kind == EventHit && e.Target == PlayerRef(h) && e.Source != 0:
				st.pvpDamage += e.Amount
			case e.Kind == EventHit && e.Target == PlayerRef(h):
				st.mobDamage += e.Amount
			case e.Kind == EventObjective:
				st.objectives++
				st.objectiveAt = append(st.objectiveAt, w.Seconds())
			case e.Kind == EventLandmark && e.Source == h && e.Phase == LandmarkDone && e.Landmark == LandmarkAltar:
				st.altars++
			case e.Kind == EventLandmark && e.Source == h && e.Phase == LandmarkDone && e.Landmark == LandmarkVault:
				st.vaults++
			}
		}
		p, _ := w.View().Player(h)
		st.minHP = min(st.minHP, p.HP)
		lying, near := 0, 0
		for i := range w.View().PickupCount() {
			pk := w.View().PickupAt(i)
			if !pk.Dropped {
				continue
			}
			if pk.ID > lastDrop {
				st.drops++
				lastDrop = pk.ID
			}
			lying++
			if pk.Pos.DistSq(p.Pos) < 600*600 {
				near++
			}
		}
		st.maxDrops, st.maxDropsNear = max(st.maxDrops, lying), max(st.maxDropsNear, near)
		for i, m := range progressMinutes {
			if n+1 == m*60*d.World.TickRate {
				st.at[i] = progress{pickups: st.pickups, kills: p.Kills, levelUps: st.levelUps}
			}
		}
		if n+1 == 12*60*d.World.TickRate {
			st.tierAt12 = p.Tier
		}
		for i, m := range powerMinutes {
			if n+1 == m*60*d.World.TickRate {
				st.powerAt[i] = p.Power
			}
		}
		if last := seconds * d.World.TickRate; n >= last-60*d.World.TickRate && n%30 == 0 {
			st.nearby += float64(len(w.View().MonstersNear(p.Pos, 600, nil))) / float64(2*min(60, seconds))
		}
		if w.Over() || w.Won() {
			break
		}
	}
	st.won, st.seconds = w.Won(), w.Seconds()
	p, _ := w.View().Player(h)
	st.tier, st.furthest = p.Tier, p.FurthestTier
	st.alive, st.hp, st.power, st.weapons, st.kills, st.passives, st.boosts, st.starlight = p.Alive, p.HP, p.Power, p.NumWeapons, p.Kills, p.Passives, p.Boosts, p.Starlight
	return st
}

// TestBalanceFirstMinuteIsEasy checks that a run starts gently: monster contact damage is softened for the first minute and ramps to full in the second (combat.earlyContact), so a new player ends the first minute with most of their health, whether they fight or stand still finding the controls. Before the ramp the fighter below ended the minute at about 48 HP of 100 (it backs off at half health, so it sat there) and a hero standing still took about 40 damage.
func TestBalanceFirstMinuteIsEasy(t *testing.T) {
	const seeds = 6
	var monster, hp, stillDamage, pickups, power float64
	for seed := uint64(1); seed <= seeds; seed++ {
		st := balanceRun(t, seed, 60, 0)
		t.Logf("seed %d after 1 min: %+v", seed, st)
		if !st.alive || st.minHP < 30 {
			t.Fatalf("seed %d: the first minute is too hard: %+v", seed, st)
		}
		monster += st.mobDamage / seeds
		hp += st.hp / seeds
		pickups += float64(st.pickups) / seeds
		power += float64(st.power) / seeds
		still := balanceRunData(t, DefaultData(), seed, 60, playStill)
		t.Logf("seed %d standing still: %.1f HP left, %.1f monster damage", seed, still.hp, still.mobDamage)
		stillDamage += still.mobDamage / seeds
	}
	t.Logf("first minute on average: %.1f HP left, %.1f monster damage, %.1f pickups, power %.1f; standing still, %.1f monster damage", hp, monster, pickups, power, stillDamage)
	// This fighter walks into monsters on purpose, so it takes some contact damage; an easy start keeps that well below one life.
	if monster > 75 {
		t.Fatalf("monsters deal %.1f damage in the first minute on average, want an easy start", monster)
	}
	// A new player is not at half health after a minute.
	if hp < 60 {
		t.Fatalf("the hero ends the first minute with %.1f HP on average, want at least 60", hp)
	}
	if stillDamage > 20 {
		t.Fatalf("a hero standing still takes %.1f damage in the first minute on average, want at most 20", stillDamage)
	}
	// Weapons grow from the first minute, but slowly enough that there is still room to grow at minute ten (maximum power is five kinds at level 8).
	if pickups < 4 || power < 3 {
		t.Fatalf("weapons grow too slowly: %.1f pickups and power %.1f after a minute", pickups, power)
	}
	if power > 8 {
		t.Fatalf("weapons grow too fast: power %.1f after a minute", power)
	}
}

func TestBalanceBusyByMinuteFive(t *testing.T) {
	if testing.Short() {
		t.Skip("five minutes")
	}
	// One run is chaotic: a last-bit change anywhere (such as a game-layer update) sends it down another path, so judge the crowd over several seeds. Monsters spawned outside the camera all chase now, so a strong human kills most of them on arrival; about two dozen within 600 units is a crowd on a 420-unit-high screen.
	const seeds = 4
	total := 0.0
	for seed := uint64(1); seed <= seeds; seed++ {
		st := balanceRun(t, seed, 5*60, 1e6)
		t.Logf("seed %d after 5 min: %+v", seed, st)
		if st.nearby < 15 {
			t.Fatalf("seed %d: only %.1f monsters around the human on average in minute 5", seed, st.nearby)
		}
		if st.spawned < 400 || st.kills < 150 {
			t.Fatalf("seed %d: not busy: %+v", seed, st)
		}
		total += st.nearby
	}
	if mean := total / seeds; mean < 20 {
		t.Fatalf("only %.1f monsters around the human on average in minute 5 over %d seeds", mean, seeds)
	}
}

// TestBalanceDropsReward checks that killing pays: over five minutes the human picks up something every few seconds and levels up steadily, without the dropped pickups piling up on the screen. It logs the human's pickups, kills and level-ups at minutes 1, 3 and 5.
func TestBalanceDropsReward(t *testing.T) {
	if testing.Short() {
		t.Skip("five minutes")
	}
	const seeds = 4
	var sum [3]progress
	var drops, maxNear float64
	var kinds [NumPickupKinds]int
	for seed := uint64(1); seed <= seeds; seed++ {
		st := balanceRun(t, seed, 5*60, 1e6)
		t.Logf("seed %d: at minutes 1/3/5 %+v; %d drops, at most %d lying, %d near the human", seed, st.at, st.drops, st.maxDrops, st.maxDropsNear)
		for i := range sum {
			sum[i].pickups += st.at[i].pickups
			sum[i].kills += st.at[i].kills
			sum[i].levelUps += st.at[i].levelUps
		}
		drops += float64(st.drops) / seeds
		maxNear = max(maxNear, float64(st.maxDropsNear))
		for k, n := range st.kinds {
			kinds[k] += n
		}
	}
	for i, m := range progressMinutes {
		t.Logf("minute %d on average: %.1f pickups (%.1f a minute), %.1f kills, %.1f level-ups", m, float64(sum[i].pickups)/seeds, float64(sum[i].pickups)/seeds/float64(m), float64(sum[i].kills)/seeds, float64(sum[i].levelUps)/seeds)
	}
	t.Logf("%.1f drops a run on average, at most %.0f dropped pickups near the human; pickups by kind %v", drops, maxNear, kinds)
	// Monsters drop something about one kill in six (one in three for the tough ones), so after the quiet first minute the human picks up something every few seconds: before the richer drop tables it was about 21 by minute 3 and 54 by minute 5.
	if got := float64(sum[1].pickups) / seeds; got < 24 {
		t.Errorf("%.1f pickups by minute 3 on average, want at least 24", got)
	}
	if got := float64(sum[2].pickups) / seeds / 5; got < 14 {
		t.Errorf("%.1f pickups a minute over five minutes on average, want at least 14", got)
	}
	// Most drops are potions and charms, so the weapons still have room to grow after minute 3 (all five kinds at level 8 take 39 level-ups).
	if got := float64(sum[1].levelUps) / seeds; got > 25 {
		t.Errorf("%.1f level-ups by minute 3 on average, want at most 25", got)
	}
	// Rune-shard level-ups grow dearer with power, so the weapons are far from full at minute 5 even for this fighter, which cannot die: about 15 to 18 level-ups before the chests' offers and 14 to 16 since (offer levels count, rune shards cost more), where it had been 35 to 38 of the 39 before the dearer shards.
	if got := float64(sum[2].levelUps) / seeds; got > 26 {
		t.Errorf("%.1f level-ups by minute 5 on average, want at most 26", got)
	}
	// Drops expire after dropLifetime seconds, so the ground around the human stays readable.
	if maxNear > 30 {
		t.Errorf("up to %.0f dropped pickups lay within 600 units of the human", maxNear)
	}
}

// TestBalanceRunGoal plays whole runs with the human's real health and checks the run's goal for the fighter, which goes wherever the fight takes it: a typical run lasts past minute 10, and the weapons keep growing through the middle of the run. How it fares against the final boss is logged; the boss is tuned against a run that follows the objectives (TestBalanceObjectives).
func TestBalanceRunGoal(t *testing.T) {
	if testing.Short() {
		t.Skip("whole runs")
	}
	const seeds = 24
	length := DefaultData().Run.LengthSeconds
	var runs [seeds]balanceStats
	t.Run("runs", func(t *testing.T) {
		for i := range runs {
			t.Run(fmt.Sprint(i+1), func(t *testing.T) {
				t.Parallel()
				runs[i] = balanceRun(t, uint64(i+1), int(length)+120, 0)
			})
		}
	})
	past10, met, won := 0, 0, 0
	for i, st := range runs {
		t.Logf("seed %d: lasted %.0f s, won %v, power at minutes %v %v, boosts %v, passives %v, %d kills, %d altars, %d vaults, furthest tier %d", i+1, st.seconds, st.won, powerMinutes, st.powerAt, st.boosts, st.passives, st.kills, st.altars, st.vaults, st.furthest)
		if st.seconds >= 600 {
			past10++
		}
		if st.seconds >= length {
			met++
		}
		if st.won {
			won++
		}
	}
	t.Logf("%d of %d runs last past minute 10, %d meet the final boss, %d beat it", past10, seeds, met, won)
	// A typical run lasts past minute 10: more than half of them must. When this was written 21 of 24 did on amd64 and 18 on arm64 (20 of 24 on both before the landmarks, and 22 before the chests' offers), which plays the chaotic runs down other paths.
	if past10 <= seeds/2 {
		t.Errorf("only %d of %d runs last past minute 10, want more than half", past10, seeds)
	}
	// The final boss's win-rate band applies to the fighter that follows the objectives (TestBalanceObjectives), as the objectives are the run's way to prepare for it; this fighter, which goes wherever the fight takes it, is logged only. Before the landmarks, with a final boss of 1900 health that grew with the danger tier it came in, about half of the runs that met it beat it (11 of 20 on amd64, 12 of 19 on arm64); this fighter wanders into the outer tiers, so now that the boss is the same everywhere and much tougher it seldom does (6 of 20 and 7 of 18 when this was written).
	// The weapons keep growing through the middle of the run instead of filling up by minute 5 (before the dearer rune-shard level-ups every run that lived was at full power by minute 8 to 10, most by minute 5): rune-shard level-ups grow dearer with power (pickups.shardStart and shardStep) and passive items share the drops. Each offer's level is a whole level the player chooses, so since the chests' offers a level-up from the gauge costs one more shard for every level of power past shardStart rather than every two (before it, with shardStep 2, the offers took the mean to 32 to 34 at minute 8 with up to two runs maxed). When this was written the mean power was 17.0, 29.4 and 35.0 of 40 at minutes 5, 8 and 10 on amd64 and 15.8, 25.8 and 33.0 on arm64, with no run at full power by minute 8 (19.2, 29.2 and 34.0 and 18.1, 27.7 and 32.5 before the offers).
	var lived, maxed [len(powerMinutes)]int
	var mean [len(powerMinutes)]float64
	for _, st := range runs {
		for i, m := range powerMinutes {
			if st.seconds >= float64(m*60) {
				lived[i]++
				mean[i] += float64(st.powerAt[i])
				if st.powerAt[i] >= maxPower {
					maxed[i]++
				}
			}
		}
	}
	for i, m := range powerMinutes {
		mean[i] /= float64(max(lived[i], 1))
		t.Logf("minute %d: %d runs alive, mean power %.1f of %d, %d maxed", m, lived[i], mean[i], maxPower, maxed[i])
	}
	if maxed[0] > 0 || mean[0] > 0.6*float64(maxPower) {
		t.Errorf("power at minute 5: mean %.1f of %d, %d runs maxed; want at most 60%% and none maxed", mean[0], maxPower, maxed[0])
	}
	if maxed[1] > lived[1]/8 || mean[1] > 0.8*float64(maxPower) {
		t.Errorf("power at minute 8: mean %.1f of %d, %d of %d runs maxed; want at most 80%% and at most an eighth maxed", mean[1], maxPower, maxed[1], lived[1])
	}
	if mean[2] < mean[1]+2 {
		t.Errorf("power stops growing after minute 8: mean %.1f at minute 8, %.1f at minute 10; want at least 2 more", mean[1], mean[2])
	}
}

// TestBalanceObjectives plays whole runs with a fighter that follows the objectives' arrow and checks that the objectives lead a run outward and prepare it for the final boss: the follower reaches the crystal ruins, the third area, by minute 12 and beats the final boss in most runs, but not in every one, so the boss's win-rate band applies to it; the fighter that stays near the academy loses to it in most runs (TestBalanceRunGoal).
func TestBalanceObjectives(t *testing.T) {
	if testing.Short() {
		t.Skip("whole runs")
	}
	// 32 runs rather than the 24 of TestBalanceRunGoal: the band between "most" and four in five is narrow, and one chaotic run more or less on another architecture must not cross it. When this was written the follower stood in the ruins at minute 12 in 32 and 31 of 32 runs, met the final boss in 32 and 30 and beat it in 23 on amd64 and 19 on arm64; kept in the courtyard it beat it in 4 and 5 of 32. The boss's 25000 health with spawning.capMax 140 is what centres the follower's clears in the band. Once the live cap counted only the human's own monsters (#40), the follower's swarm in the outer areas was no longer thinned by the far bots' local spawns: with capMax 160 the follower beat a boss of 26000 health in 19 of 31 on amd64 but 15 of 31 on arm64, and lowering its health alone could not centre both (at 24500, 24 and 17 of 31). Before that, at 24000 they were 23 and 22 of 31, at 27500 15 of 31 on amd64.
	const seeds = 32
	d := DefaultData()
	length := d.Run.LengthSeconds
	ruins := 2 * (d.World.MaxTier + 1) / 3
	var runs, home [seeds]balanceStats
	t.Run("runs", func(t *testing.T) {
		for i := range runs {
			t.Run(fmt.Sprint(i+1), func(t *testing.T) {
				t.Parallel()
				runs[i] = balanceRunData(t, DefaultData(), uint64(i+1), int(length)+120, playFollow)
			})
			t.Run(fmt.Sprint("home-", i+1), func(t *testing.T) {
				t.Parallel()
				home[i] = balanceRunData(t, DefaultData(), uint64(i+1), int(length)+120, playHome)
			})
		}
	})
	homeMet, homeWon := 0, 0
	for i, st := range home {
		t.Logf("home seed %d: lasted %.0f s, won %v, furthest tier %d, %d objectives, %d altars, %d vaults, power at minutes %v %v, boosts %v, passives %v, %d kills", i+1, st.seconds, st.won, st.furthest, st.objectives, st.altars, st.vaults, powerMinutes, st.powerAt, st.boosts, st.passives, st.kills)
		if st.seconds >= length {
			homeMet++
		}
		if st.won {
			homeWon++
		}
	}
	t.Logf("staying in the first area: %d of %d runs meet the final boss, %d beat it", homeMet, seeds, homeWon)
	if homeWon*2 >= seeds {
		t.Errorf("%d of %d runs that stay in the first area beat the final boss, want fewer than half", homeWon, seeds)
	}
	reached, met, won := 0, 0, 0
	for i, st := range runs {
		t.Logf("seed %d: lasted %.0f s, won %v, tier at minute 12 %d (furthest %d), %d objectives at %.0f s, %d altars (starlight %d), %d vaults, power at minutes %v %v, boosts %v, passives %v, %d kills", i+1, st.seconds, st.won, st.tierAt12, st.furthest, st.objectives, st.objectiveAt, st.altars, st.starlight, st.vaults, powerMinutes, st.powerAt, st.boosts, st.passives, st.kills)
		if st.tierAt12 >= ruins {
			reached++
		}
		if st.seconds >= length {
			met++
		}
		if st.won {
			won++
		}
	}
	t.Logf("%d of %d runs stand in the ruins at minute 12, %d meet the final boss, %d beat it", reached, seeds, met, won)
	if reached <= seeds/2 {
		t.Errorf("only %d of %d runs following the objectives stand in the ruins (tier %d or further) at minute 12, want most", reached, seeds, ruins)
	}
	if won <= seeds/2 {
		t.Errorf("only %d of %d runs following the objectives beat the final boss, want most", won, seeds)
	}
	if won > met*4/5 {
		t.Errorf("%d of the %d runs following the objectives that met the final boss beat it, want at most four in five", won, met)
	}
}
