package view

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

const (
	// profilePrefix is the storage key prefix of the game's saves.
	profilePrefix = "orbitacademy"
	// profileSlot is the save slot that holds the player's settings and best runs.
	profileSlot = "profile"
	// profileVersion is the version of profile's saved form; bump it and register a save.Migration in newProfileStore when the form changes.
	profileVersion = 4
	// maxBest is how many best runs the profile keeps.
	maxBest = 5
)

// score is one finished run.
type score struct {
	Ticks int64 `json:"ticks"`
	// Kills counts the monsters defeated and Knockouts the students; a run saved before version 2 counts both in Kills.
	Kills     int    `json:"kills"`
	Knockouts int    `json:"knockouts,omitempty"`
	Tier      int    `json:"tier"`
	Weapon    string `json:"weapon"`
	Level     int    `json:"level"`
	// Cleared marks a run won by defeating the final boss; Ticks is then the time it fell.
	Cleared bool `json:"cleared,omitempty"`
	// Points is the run's score, sim.Data.RunScore of Ticks and Tier; version 2 added it, and migrateProfile1 scores the runs saved before.
	Points int `json:"score"`
}

// better reports whether a beats b: a clear beats any fall, then the higher score, then a faster clear or a longer survival, then more students and monsters defeated.
func (a score) better(b score) bool {
	if a.Cleared != b.Cleared {
		return a.Cleared
	}
	if a.Points != b.Points {
		return a.Points > b.Points
	}
	if a.Ticks != b.Ticks && a.Cleared {
		return a.Ticks < b.Ticks
	}
	if a.Ticks != b.Ticks {
		return a.Ticks > b.Ticks
	}
	return a.Kills+a.Knockouts > b.Kills+b.Knockouts
}

// sortBest puts runs in order, best first; equal runs keep their order, ties broken by the furthest tier.
func sortBest(best []score) {
	slices.SortStableFunc(best, func(a, b score) int {
		if a.better(b) {
			return -1
		}
		if b.better(a) {
			return 1
		}
		return cmp.Compare(a.Tier, b.Tier)
	})
}

// profile is what the game keeps between launches.
type profile struct {
	// Music and Sound are the volumes of the music and the sound effects the player chose, in percent of the mix game.yaml's buses set, 0 to 100.
	Music int `json:"music"`
	Sound int `json:"sound"`
	// Haptics are on unless the player turned them off.
	HapticsOff bool `json:"hapticsOff,omitempty"`
	// ReduceMotion is the player's choice, or nil to follow the system setting.
	ReduceMotion *bool `json:"reduceMotion,omitempty"`
	// Locale is the tag of the language the player chose, or "" to follow the system's or the browser's. A profile saved before it, or by a version that spoke a language this one does not, follows the system's.
	Locale string `json:"locale,omitempty"`
	// Runs counts the runs started, so the desktop movement hint shows on the first only.
	Runs int `json:"runs"`
	// Hints are the one-time hints already shown.
	Hints hintSet `json:"hints,omitempty"`
	// Best holds the best runs, best first.
	Best []score `json:"best,omitempty"`
	// LegacyBest holds the best runs of the fifteen-minute runs (sim data version 1), best first, as the version 4 migration moved them out of Best: they are kept but not shown, since they cannot be compared with the ten-minute runs' scores.
	LegacyBest []score `json:"legacyBest,omitempty"`
}

// fullVolume is the volume a new profile starts with, in percent.
const fullVolume = 100

// newProfile returns the profile of a player who has never played: full volumes, nothing else set.
func newProfile() profile { return profile{Music: fullVolume, Sound: fullVolume} }

// migrateProfile2 upgrades a version 2 profile to version 3. Version 2 had a sound switch for everything, soundOff, where version 3 has a volume each for the music and the sound effects: a profile with the sound off keeps it off as both volumes at 0, any other starts at full volume.
func migrateProfile2(data json.RawMessage) (json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	var off bool
	if raw, ok := m["soundOff"]; ok {
		if err := json.Unmarshal(raw, &off); err != nil {
			return nil, err
		}
	}
	delete(m, "soundOff")
	vol := json.RawMessage("100")
	if off {
		vol = json.RawMessage("0")
	}
	m["music"], m["sound"] = vol, vol
	return json.Marshal(m)
}

// record adds s to the best runs and reports whether it is the new best.
func (p *profile) record(s score) bool {
	first := len(p.Best) == 0 || s.better(p.Best[0])
	p.Best = append(p.Best, s)
	sortBest(p.Best)
	if len(p.Best) > maxBest {
		p.Best = p.Best[:maxBest]
	}
	return first
}

// profileUnreadableSlot is the slot an unreadable profile's raw copies are kept in before the game starts afresh, so the player's data can still be recovered by hand; its backup copy, if any, goes to profileUnreadableSlot + "-backup".
const profileUnreadableSlot = "profile-unreadable"

// errProfileReadOnly is what save returns when the session may not write the profile: the stored one was written by a newer version of the game, or could not be set aside before starting afresh.
var errProfileReadOnly = errors.New("profile: read-only this session; the stored profile is kept as it is")

// profileStore saves the profile to a save.Store, a versioned JSON slot in the app's storage on every platform.
type profileStore struct {
	backend save.Backend
	store   *save.Store
	// readOnly is set by load when the stored profile must not be overwritten: the session plays with what it loaded, and save writes nothing.
	readOnly bool
}

func newProfileStore(storage core.Storage, d *sim.Data) *profileStore {
	backend := save.StorageBackend(storage, profilePrefix)
	return &profileStore{backend: backend, store: save.NewStore(backend, save.WithVersion(profileVersion), save.WithMigration(1, migrateProfile1(d)), save.WithMigration(2, migrateProfile2), save.WithMigration(3, migrateProfile3))}
}

// migrateProfile3 upgrades a version 3 profile to version 4. Version 3's best runs were runs of fifteen minutes, scored up to 36000; version 4's are runs of ten, scored up to 24000, so the old ones would sit above every new run for good: they move to legacyBest, kept but not shown. The settings and the hints carry over untouched.
func migrateProfile3(data json.RawMessage) (json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	if best, ok := m["best"]; ok {
		m["legacyBest"] = best
		delete(m, "best")
	}
	return json.Marshal(m)
}

// migrateProfile1 upgrades a version 1 profile to version 2: it scores the best runs saved before runs had a score, from their survival time and furthest tier as d scores them now, and puts them in the order scores give. The other fields pass through untouched.
func migrateProfile1(d *sim.Data) save.Migration {
	return func(raw json.RawMessage) (json.RawMessage, error) {
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, err
		}
		b, ok := doc["best"]
		if !ok {
			return raw, nil
		}
		var best []score
		if err := json.Unmarshal(b, &best); err != nil {
			return nil, err
		}
		for i := range best {
			best[i].Points = d.RunScore(best[i].Ticks, best[i].Tier)
		}
		sortBest(best)
		out, err := json.Marshal(best)
		if err != nil {
			return nil, err
		}
		doc["best"] = out
		return json.Marshal(doc)
	}
}

// load returns the saved profile, or a fresh one when there is none or it cannot be used, with the error that made it fresh so the game still starts:
//   - a profile from a newer version of the game (or one this build has no migration for) is left untouched: the store turns read-only for the session and the game plays with defaults;
//   - any other unreadable profile is copied raw to profileUnreadableSlot first, and the game starts afresh over it; if that copy fails, the store turns read-only instead, so nothing is lost.
func (s *profileStore) load() (profile, error) {
	p := newProfile()
	err := s.store.Load(profileSlot, &p)
	switch {
	case err == nil:
	case errors.Is(err, save.ErrNotFound):
		err = nil
	case errors.Is(err, save.ErrFutureVersion), errors.Is(err, save.ErrMissingMigration):
		p = newProfile()
		s.readOnly = true
		err = fmt.Errorf("the stored profile is from another version of the game; playing with defaults and leaving it untouched: %w", err)
	default:
		p = newProfile()
		if berr := s.setAside(); berr != nil {
			s.readOnly = true
			err = fmt.Errorf("the stored profile is unreadable and could not be set aside (%w); playing with defaults and leaving it untouched: %w", berr, err)
		} else {
			err = fmt.Errorf("the stored profile is unreadable; set it aside in slot %q and started afresh: %w", profileUnreadableSlot, err)
		}
	}
	// A save edited by hand may hold anything: keep the volumes in range and only plausible runs.
	p.Music, p.Sound = min(max(p.Music, 0), fullVolume), min(max(p.Sound, 0), fullVolume)
	implausible := func(s score) bool { return s.Ticks < 0 || s.Kills < 0 || s.Knockouts < 0 || s.Tier < 0 || s.Points < 0 }
	p.Best = slices.DeleteFunc(p.Best, implausible)
	p.LegacyBest = slices.DeleteFunc(p.LegacyBest, implausible)
	if len(p.Best) > maxBest {
		p.Best = p.Best[:maxBest]
	}
	if len(p.LegacyBest) > maxBest {
		p.LegacyBest = p.LegacyBest[:maxBest]
	}
	return p, err
}

// setAside copies the profile slot's raw primary and backup copies, whichever exist, to profileUnreadableSlot, before a fresh profile is saved over them.
func (s *profileStore) setAside() error {
	copies := [...]struct {
		read func(string) ([]byte, error)
		to   string
	}{
		{s.backend.Read, profileUnreadableSlot},
		{s.backend.ReadBackup, profileUnreadableSlot + "-backup"},
	}
	for _, c := range copies {
		raw, err := c.read(profileSlot)
		if errors.Is(err, save.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if err := s.backend.Write(c.to, raw); err != nil {
			return err
		}
	}
	return nil
}

// save writes p to the profile slot, or returns errProfileReadOnly without writing when load made the store read-only.
func (s *profileStore) save(p profile) error {
	if s.readOnly {
		return errProfileReadOnly
	}
	return s.store.Save(profileSlot, p)
}
