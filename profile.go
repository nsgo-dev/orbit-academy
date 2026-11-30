package main

import (
	"cmp"
	"errors"
	"slices"

	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	// profilePrefix is the storage key prefix of the game's saves.
	profilePrefix = "orbitacademy"
	// profileSlot is the save slot that holds the player's settings and best runs.
	profileSlot = "profile"
	// profileVersion is the version of profile's saved form; bump it and register a save.Migration when the form changes.
	profileVersion = 1
	// maxBest is how many best runs the profile keeps.
	maxBest = 5
)

// score is one finished run.
type score struct {
	Ticks  int64  `json:"ticks"`
	Kills  int    `json:"kills"`
	Tier   int    `json:"tier"`
	Weapon string `json:"weapon"`
	Level  int    `json:"level"`
}

// better reports whether a beats b: a longer survival, then more kills.
func (a score) better(b score) bool {
	if a.Ticks != b.Ticks {
		return a.Ticks > b.Ticks
	}
	return a.Kills > b.Kills
}

// profile is what the game keeps between launches.
type profile struct {
	// Sound and Haptics are on unless the player turned them off.
	SoundOff   bool `json:"soundOff,omitempty"`
	HapticsOff bool `json:"hapticsOff,omitempty"`
	// ReduceMotion is the player's choice, or nil to follow the system setting.
	ReduceMotion *bool `json:"reduceMotion,omitempty"`
	// Runs counts the runs started, so the desktop movement hint shows on the first only.
	Runs int `json:"runs"`
	// Best holds the best runs, best first.
	Best []score `json:"best,omitempty"`
}

// record adds s to the best runs and reports whether it is the new best.
func (p *profile) record(s score) bool {
	first := len(p.Best) == 0 || s.better(p.Best[0])
	p.Best = append(p.Best, s)
	slices.SortStableFunc(p.Best, func(a, b score) int {
		if a.better(b) {
			return -1
		}
		if b.better(a) {
			return 1
		}
		return cmp.Compare(a.Tier, b.Tier)
	})
	if len(p.Best) > maxBest {
		p.Best = p.Best[:maxBest]
	}
	return first
}

// profileStore saves the profile to a save.Store, a versioned JSON slot in the app's storage on every platform.
type profileStore struct {
	store *save.Store
}

func newProfileStore(storage core.Storage) *profileStore {
	return &profileStore{store: save.NewStorageStore(storage, profilePrefix, save.WithVersion(profileVersion))}
}

// load returns the saved profile, or a fresh one when there is none; it returns the error of a save it cannot read along with a fresh profile, so the game still starts.
func (s *profileStore) load() (profile, error) {
	var p profile
	err := s.store.Load(profileSlot, &p)
	if errors.Is(err, save.ErrNotFound) {
		err = nil
	}
	if err != nil {
		p = profile{}
	}
	// A save edited by hand may hold anything: keep only plausible runs.
	p.Best = slices.DeleteFunc(p.Best, func(s score) bool { return s.Ticks < 0 || s.Kills < 0 || s.Tier < 0 })
	if len(p.Best) > maxBest {
		p.Best = p.Best[:maxBest]
	}
	return p, err
}

func (s *profileStore) save(p profile) error { return s.store.Save(profileSlot, p) }
