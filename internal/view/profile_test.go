package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The storage keys save.StorageBackend keeps the profile slot under.
const (
	profileKey       = profilePrefix + ".slot." + profileSlot
	profileBackupKey = profilePrefix + ".bak." + profileSlot
	profileDamaged   = profilePrefix + ".damaged." + profileSlot
	unreadableKey    = profilePrefix + ".slot." + profileUnreadableSlot
)

func TestScoreBetter(t *testing.T) {
	for _, c := range []struct {
		name string
		a, b score
		want bool
	}{
		{"longer survival wins", score{Ticks: 200, Kills: 1}, score{Ticks: 100, Kills: 50}, true},
		{"shorter survival loses", score{Ticks: 100, Kills: 50}, score{Ticks: 200, Kills: 1}, false},
		{"a tie goes to more kills", score{Ticks: 100, Kills: 9}, score{Ticks: 100, Kills: 8}, true},
		{"fewer kills lose a tie", score{Ticks: 100, Kills: 8}, score{Ticks: 100, Kills: 9}, false},
		{"an equal run is not better", score{Ticks: 100, Kills: 8, Tier: 3}, score{Ticks: 100, Kills: 8}, false},
	} {
		if got := c.a.better(c.b); got != c.want {
			t.Errorf("%s: %+v better than %+v = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

// TestRecordKeepsTheTopFive records seven runs and checks that the five best stay, best first, survival before kills, and that record reports only a new best.
func TestRecordKeepsTheTopFive(t *testing.T) {
	var p profile
	runs := []struct {
		s       score
		newBest bool
	}{
		{score{Ticks: 300, Kills: 4}, true},
		{score{Ticks: 100, Kills: 1}, false},
		{score{Ticks: 300, Kills: 9}, true},  // same time, more kills
		{score{Ticks: 300, Kills: 9}, false}, // an equal run is no new best
		{score{Ticks: 500, Kills: 0}, true},
		{score{Ticks: 50, Kills: 99}, false},
		{score{Ticks: 200, Kills: 2}, false},
	}
	for i, r := range runs {
		if got := p.record(r.s); got != r.newBest {
			t.Errorf("run %d %+v: new best %v, want %v", i, r.s, got, r.newBest)
		}
	}
	want := []score{{Ticks: 500}, {Ticks: 300, Kills: 9}, {Ticks: 300, Kills: 9}, {Ticks: 300, Kills: 4}, {Ticks: 200, Kills: 2}}
	if !slices.Equal(p.Best, want) {
		t.Errorf("best runs %+v, want %+v", p.Best, want)
	}
	// A run worse than all five does not get in.
	if p.record(score{Ticks: 10}) || len(p.Best) != maxBest || p.Best[maxBest-1] != want[maxBest-1] {
		t.Errorf("a run worse than the five best changed them: %+v", p.Best)
	}
}

// TestFutureProfileIsNeverOverwritten starts on a profile a newer version of the game wrote: the game plays with defaults, and neither the settings changed nor a finished run write over it, nor is that run called a new record.
func TestFutureProfileIsNeverOverwritten(t *testing.T) {
	future := `{"version":99,"data":{"runs":42,"soundOff":true,"best":[{"ticks":99999,"kills":7}],"newField":"kept"}}`
	app, g := startGame(t, desktopDev, nsgotest.Storage(map[string]string{profileKey: future}))
	if !g.store.readOnly {
		t.Fatal("the store is not read-only for a future profile")
	}
	if g.prof.Runs != 0 || g.prof.Music != fullVolume || g.prof.Sound != fullVolume || len(g.prof.Best) != 0 {
		t.Fatalf("the game did not start with defaults: %+v", g.prof)
	}
	tap(t, app, g.ui.title, "title_settings")
	slide(t, app, g.ui.settings, "sound", 0)
	tap(t, app, g.ui.settings, "motion")
	tap(t, app, g.ui.settings, "settings_back")
	if g.prof.Sound != 0 {
		t.Fatal("the sound slider does not work for the session")
	}
	app.Key("enter")
	app.Advance(2 * time.Second)
	playToTheEnd(t, app, g, overwhelm(g))
	if g.run.newBest {
		t.Error("an unsaved run is called a new record")
	}
	if got := label(g.ui.result, "result_best").Text; !strings.HasPrefix(got, g.ui.t("result.old")) {
		t.Errorf("the result reads %q, not the plain best", got)
	}
	kept := keep(app)
	if kept[profileKey] != future {
		t.Errorf("the future profile was overwritten with %q", kept[profileKey])
	}
	for _, k := range []string{profileBackupKey, profileDamaged, unreadableKey} {
		if v, ok := kept[k]; ok {
			t.Errorf("the session wrote %s = %q", k, v)
		}
	}
}

// TestUnreadableProfileIsSetAsideAndStartsAfresh starts on profiles that cannot be read, one that is not JSON and one whose data has the wrong types: each is copied aside before a fresh profile is saved over it, and the fresh one then saves and loads as usual.
func TestUnreadableProfileIsSetAsideAndStartsAfresh(t *testing.T) {
	for name, raw := range map[string]string{
		"garbage":    `{not json`,
		"wrong type": `{"version":1,"data":{"runs":"many"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			app, g := startGame(t, phone, nsgotest.Storage(map[string]string{profileKey: raw}))
			if g.store.readOnly {
				t.Fatal("an unreadable profile made the store read-only")
			}
			if kept := keep(app); kept[unreadableKey] != raw {
				t.Fatalf("the unreadable profile was not set aside: %q", kept[unreadableKey])
			}
			tap(t, app, g.ui.title, "title_settings")
			slide(t, app, g.ui.settings, "music", 0)
			tap(t, app, g.ui.settings, "settings_back")
			kept := keep(app)
			if kept[unreadableKey] != raw {
				t.Errorf("saving the fresh profile lost the copy set aside: %q", kept[unreadableKey])
			}
			_, g2 := startGame(t, phone, nsgotest.Storage(kept))
			if g2.store.readOnly || g2.prof.Music != 0 {
				t.Fatalf("the fresh profile did not save: read-only %v, %+v", g2.store.readOnly, g2.prof)
			}
		})
	}
}

// TestVersionOneProfileMigrates loads profiles version 1 of the game wrote, with its one sound switch: the sound off becomes both volumes at 0, on or unset both at full, and the rest of the profile carries over; the next save writes version 2 without the old switch.
func TestVersionOneProfileMigrates(t *testing.T) {
	for _, c := range []struct {
		name, data string
		volume     int
	}{
		{"sound off", `{"soundOff":true,"hapticsOff":true,"runs":3,"best":[{"ticks":600,"kills":9,"tier":1,"weapon":"star","level":3}]}`, 0},
		{"sound on", `{"runs":3,"hapticsOff":true,"best":[{"ticks":600,"kills":9,"tier":1,"weapon":"star","level":3}]}`, fullVolume},
	} {
		t.Run(c.name, func(t *testing.T) {
			v1 := `{"version":1,"data":` + c.data + `}`
			app, g := startGame(t, phone, nsgotest.Storage(map[string]string{profileKey: v1}))
			if g.store.readOnly {
				t.Fatal("a version 1 profile made the store read-only")
			}
			p := g.prof
			if p.Music != c.volume || p.Sound != c.volume || !p.HapticsOff || p.Runs != 3 || len(p.Best) != 1 || p.Best[0].Kills != 9 || p.Hints != 0 {
				t.Fatalf("the migrated profile is %+v", p)
			}
			if got := g.sounds.mixer.Volume(musicBus); (got == 0) != (c.volume == 0) {
				t.Errorf("the music bus plays at %v", got)
			}
			app.Key("enter")
			app.Advance(stepTime)
			saved := keep(app)[profileKey]
			if !strings.Contains(saved, `"version":2`) || strings.Contains(saved, "soundOff") {
				t.Fatalf("the next save wrote %s", saved)
			}
			_, g2 := startGame(t, phone, nsgotest.Storage(keep(app)))
			if g2.prof.Music != c.volume || g2.prof.Sound != c.volume || g2.prof.Runs != 4 {
				t.Errorf("the saved profile loads as %+v", g2.prof)
			}
		})
	}
}
