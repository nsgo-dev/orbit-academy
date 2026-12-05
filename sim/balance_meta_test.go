package sim

import (
	"slices"
	"testing"
)

// charSeeds is how many seeds TestBalanceMeta plays each character on in the courtyard.
const charSeeds = 48

// fullMeta returns the loadout of a player who has bought every rank of every upgrade, playing character skin with the first weapon that is not its own as the head start's second.
func fullMeta(d *Data, skin string) Loadout {
	l := Loadout{Hero: skin, Upgrades: map[string]int{}}
	for _, u := range d.Meta.Upgrades {
		l.Upgrades[u.ID] = u.Ranks()
	}
	sig, _ := d.Signature(skin)
	for k := range NumWeaponKinds {
		if k != sig {
			l.Extra = k.String()
			break
		}
	}
	return l
}

// TestBalanceMeta checks what the meta progression does to a run, with the objective-following fighter in the courtyard and the ruins: a new player (the hero, no upgrades) can clear the courtyard; a player with the whole shop bought (every upgrade at its last rank, the head start's second weapon included, against bots that share the same bonus) still loses some courtyard runs, clears the ruins only in a band that leaves room to lose, and still falls standing still from minute 5; every character clears the courtyard about as often as the hero; and a run earns about the starlight the shop was priced for.
func TestBalanceMeta(t *testing.T) {
	if testing.Short() {
		t.Skip("whole runs")
	}
	d := DefaultData()
	length := int(d.Run.LengthSeconds)
	const last = 2
	clears := func(runs []balanceStats) int {
		n := 0
		for _, st := range runs {
			if st.won {
				n++
			}
		}
		return n
	}

	// A new player clears the courtyard: arm64 15 of 24, amd64 13 (12 and 11 before the weapons were retuned for the characters, see below).
	fresh := followRuns(t, 0)
	won := clears(fresh)
	t.Logf("no meta, the hero: the courtyard cleared in %d of %d runs", won, chapterSeeds)
	if won < 6 {
		t.Errorf("a new player clears the courtyard in %d of %d runs, want at least 6", won, chapterSeeds)
	}

	// Earnings: a clear earns 69.7 on arm64 and 69.1 on amd64 on average without the first-clear bonus, about the 71 issue #59 priced the shop for, and a fall 40.7 and 36.6 (at 8:37 and 8:00 on average): a run earns 58.8 and 54.2, so the shop and every character take 38 and 41 runs (before the weapons were retuned, a clear earned 72.7 and 70.5 and the whole took 37 and 39 runs). The band is centred on the issue's 71, about 20% either side; at the first pass (1 for every 20 s survived, 3 for each altar) a clear earned 91 and 88.
	var clearSum, lossSum, lossSecs float64
	var parts [2][3]float64
	nLoss := 0
	for _, st := range fresh {
		k := 0
		if !st.won {
			k = 1
		}
		parts[k][0] += float64(st.summary.Altars)
		parts[k][1] += float64(st.summary.Bosses)
		parts[k][2] += float64(st.summary.Elites)
		if st.won {
			clearSum += float64(st.earned)
			continue
		}
		lossSum += float64(st.earned)
		lossSecs += st.seconds
		nLoss++
	}
	price := 0
	for _, u := range d.Meta.Upgrades {
		for _, c := range u.Costs {
			price += c
		}
	}
	for _, c := range d.Characters {
		price += c.Cost
	}
	perRun := (clearSum + lossSum) / float64(len(fresh))
	t.Logf("a courtyard run earns %.1f starlight on average, so the shop and every character (%d) take %.0f runs", perRun, price, float64(price)/perRun)
	if won > 0 {
		mean := clearSum / float64(won)
		c, l := float64(won), float64(max(nLoss, 1))
		t.Logf("a courtyard clear earns %.1f starlight on average (%.1f altars, %.1f bosses, %.1f elites); %d falls earn %.1f at %.0f s on average (%.1f altars, %.1f bosses, %.1f elites)", mean, parts[0][0]/c, parts[0][1]/c, parts[0][2]/c, nLoss, lossSum/l, lossSecs/l, parts[1][0]/l, parts[1][1]/l, parts[1][2]/l)
		if mean < 55 || mean > 90 {
			t.Errorf("a courtyard clear earns %.1f starlight on average, want 55 to 90", mean)
		}
	}

	// Every character clears the courtyard about as often as the hero, within the issue's 4 runs in 24, on charSeeds seeds, so the band is the same share of 48 runs (on 24 seeds one character's count swings by about 4 between versions of the sim, as much as the band). arm64: frog 31, cat 25, bear 34 and bunny 30 of 48, the hero 31; amd64: frog 29, cat 23, bear 31 and bunny 26, the hero 27, so arm64's cat sits 2 runs from the band's edge and every other count 4 or more from it. A character's clears follow its signature weapon as its first weapon, not its trait: with the old weapons, over 160 other seeds (1001 to 1160, amd64), the hero (star) cleared 99, bear (lolly) 96, frog (bubble) 79, cat (yoyo) 77 and bunny (zap) 69, and no trait of the issue's kind moved a character by more than about 5. So the weapons' early levels are retuned (sim/data.yaml, DESIGN.md Characters): zap's levels 1 to 5, yoyo's and bubble's 1 to 3 raised, lolly's 1 to 3 and star's 2 to 5 lowered; over the same 160 seeds the hero clears 84, frog 97, cat 83, bear 101 and bunny 96 on arm64, and 93, 92, 92, 100 and 80 on amd64 (a count over 160 seeds moves by about 6 by chance alone).
	hero := append(slices.Clone(fresh), balanceRunsFrom(t, "hero", 0, chapterSeeds+1, charSeeds-chapterSeeds, length+120, playFollow, DefaultData, func(*Data) PlayerSpec { return HumanSpec("me") })...)
	heroWon := clears(hero)
	const charBand = charSeeds * 4 / 24
	for _, c := range d.Characters[1:] {
		runs := balanceRunsAs(t, c.Skin, 0, charSeeds, length+120, playFollow, DefaultData, func(d *Data) PlayerSpec {
			return d.LoadoutSpec("me", Loadout{Hero: c.Skin})
		})
		n := clears(runs)
		t.Logf("no meta, %s: the courtyard cleared in %d of %d runs, the hero in %d", c.Skin, n, charSeeds, heroWon)
		if n < heroWon-charBand || n > heroWon+charBand {
			t.Errorf("%s clears the courtyard in %d of %d runs, the hero in %d; want within %d", c.Skin, n, charSeeds, heroWon, charBand)
		}
	}

	// The whole shop: arm64 courtyard 19, ruins 13; amd64 23 and 15 (before game's spawn director caught the spawns its float clock held back a tick, 22 and 18; 17 and 15; before the weapons were retuned, 18 and 16; 19 and 18). Over 144 seeds, 1 to 72 and 1001 to 1072, the courtyard is cleared in 116 and 121 and the ruins in 97 and 98, so the courtyard is cleared in about 82% of runs and 24 runs reach 23 about one time in 20: the courtyard band asks only that the whole shop still loses a run, which 24 runs miss about one time in 110.
	full := func(d *Data) PlayerSpec { return d.LoadoutSpec("me", fullMeta(d, d.Characters[0].Skin)) }
	for _, b := range []struct {
		ch, min, max int
	}{{0, 0, chapterSeeds - 1}, {last, 8, 20}} {
		runs := balanceRunsAs(t, "meta", b.ch, chapterSeeds, length+120, playFollow, DefaultData, full)
		n := clears(runs)
		t.Logf("full meta: %s cleared in %d of %d runs", d.ChapterIDs[b.ch], n, chapterSeeds)
		if n < b.min || n > b.max {
			t.Errorf("with the whole shop bought %s is cleared in %d of %d runs, want %d to %d", d.ChapterIDs[b.ch], n, chapterSeeds, b.min, b.max)
		}
	}

	// The whole shop standing still from minute 5 still falls: arm64 24 of 24 at 334 s at the median, amd64 24 at 333 s.
	still := balanceRunsAs(t, "meta-still", 0, chapterSeeds, length, playStop, DefaultData, full)
	fell := 0
	var deaths []float64
	for _, s := range still {
		deaths = append(deaths, s.seconds)
		if !s.alive && s.seconds < 9*60 {
			fell++
		}
	}
	t.Logf("full meta standing still from minute 5: %d of %d fall before minute 9, median at %.0f s", fell, chapterSeeds, median(deaths))
	if fell < chapterSeeds*14/16 {
		t.Errorf("with the whole shop only %d of %d runs standing still from minute 5 fall before minute 9, want at least %d", fell, chapterSeeds, chapterSeeds*14/16)
	}
	if m := median(deaths); m > 7.5*60 {
		t.Errorf("with the whole shop runs standing still from minute 5 fall at %.0f s at the median, want by 7:30", m)
	}
}
