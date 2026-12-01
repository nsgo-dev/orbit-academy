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

func balanceRun(t *testing.T, seed uint64, seconds int, hp float64) balanceStats {
	d := DefaultData()
	if hp > 0 {
		d.Player.MaxHP = hp
	}
	return balanceRunData(t, d, seed, seconds, false)
}

// balanceRunData is balanceRun on data d; with still set, the human stands where it starts, as a new player still finding the controls might, while the bots play as before.
func balanceRunData(t *testing.T, d *Data, seed uint64, seconds int, still bool) balanceStats {
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	w := newWorld(t, d, seed, true)
	h := w.AddPlayer(HumanSpec("me"))
	st := balanceStats{minHP: d.Player.MaxHP}
	last := int64(0)
	var lastDrop PickupID
	var f fighter
	var in []PlayerInput
	for n := 0; n < seconds*d.World.TickRate; n++ {
		// Bots play like the human here; the real bot brain lives in package bot.
		in = in[:0]
		for i := 0; i < w.View().PlayerCount(); i++ {
			if id := w.View().PlayerAt(i).ID; still && id == h {
				in = append(in, PlayerInput{Player: id})
			} else {
				in = append(in, f.input(w, id))
			}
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
	st.tier = p.Tier
	st.alive, st.hp, st.power, st.weapons, st.kills, st.passives = p.Alive, p.HP, p.Power, p.NumWeapons, p.Kills, p.Passives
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
		still := balanceRunData(t, DefaultData(), seed, 60, true)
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
	// Rune-shard level-ups grow dearer with power, so the weapons are far from full at minute 5 even for this fighter, which cannot die: about 15 to 18 level-ups when this was written, where it had been 35 to 38 of the 39 before.
	if got := float64(sum[2].levelUps) / seeds; got > 26 {
		t.Errorf("%.1f level-ups by minute 5 on average, want at most 26", got)
	}
	// Drops expire after dropLifetime seconds, so the ground around the human stays readable.
	if maxNear > 30 {
		t.Errorf("up to %.0f dropped pickups lay within 600 units of the human", maxNear)
	}
}

// TestBalanceRunGoal plays whole runs with the human's real health and checks the run's goal: a typical run lasts past minute 10, and the final boss can be beaten but is not beaten every time.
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
		t.Logf("seed %d: lasted %.0f s, won %v, power at minutes %v %v, passives %v, %d kills", i+1, st.seconds, st.won, powerMinutes, st.powerAt, st.passives, st.kills)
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
	// A typical run lasts past minute 10: more than half of them must. When this was written 22 of 24 did on amd64 and on arm64, which plays the chaotic runs down other paths.
	if past10 <= seeds/2 {
		t.Errorf("only %d of %d runs last past minute 10, want more than half", past10, seeds)
	}
	// About half the runs that meet the final boss beat it (14 of 22 on amd64 and 8 of 21 on arm64 when this was written; with the passive items the final boss has 2180 health rather than 2000, which over 48 seeds brought the clears from 57% to about half): a clear is possible, not automatic.
	if won < met/5 || won == 0 {
		t.Errorf("%d of the %d runs that met the final boss beat it, want at least a fifth", won, met)
	}
	if won > met*4/5 {
		t.Errorf("%d of the %d runs that met the final boss beat it, want at most four in five", won, met)
	}
	// The weapons keep growing through the middle of the run instead of filling up by minute 5 (before the dearer rune-shard level-ups every run that lived was at full power by minute 8 to 10, most by minute 5): rune-shard level-ups grow dearer with power (pickups.shardStart and shardStep) and passive items share the drops. When this was written the mean power was 19.2, 29.2 and 34.0 of 40 at minutes 5, 8 and 10 on amd64 and 18.1, 27.7 and 32.5 on arm64, with at most three runs at full power by minute 10.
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
