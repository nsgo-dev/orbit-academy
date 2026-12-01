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
	if g.prof.Runs != 0 || g.prof.SoundOff || len(g.prof.Best) != 0 {
		t.Fatalf("the game did not start with defaults: %+v", g.prof)
	}
	tap(t, app, g.ui.title, "title_settings")
	tap(t, app, g.ui.settings, "sound")
	tap(t, app, g.ui.settings, "motion")
	tap(t, app, g.ui.settings, "settings_back")
	if !g.prof.SoundOff {
		t.Fatal("the sound switch does not work for the session")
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
			tap(t, app, g.ui.settings, "sound")
			tap(t, app, g.ui.settings, "settings_back")
			kept := keep(app)
			if kept[unreadableKey] != raw {
				t.Errorf("saving the fresh profile lost the copy set aside: %q", kept[unreadableKey])
			}
			_, g2 := startGame(t, phone, nsgotest.Storage(kept))
			if g2.store.readOnly || !g2.prof.SoundOff {
				t.Fatalf("the fresh profile did not save: read-only %v, %+v", g2.store.readOnly, g2.prof)
			}
		})
	}
}
