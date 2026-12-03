package sim

import (
	"slices"
	"testing"
)

// chapterWorld returns a world of d playing chapter ch.
func chapterWorld(t testing.TB, d *Data, seed uint64, ch int, autoBots bool) *World {
	t.Helper()
	w, err := New(Config{Seed: seed, Data: d, AutoBots: autoBots, Chapter: ch})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// monsterIdx returns the index in w.monsters of the monster id.
func monsterIdx(t testing.TB, w *World, id MonsterID) int {
	t.Helper()
	for i := range w.monsters {
		if w.monsters[i].ID == id {
			return i
		}
	}
	t.Fatalf("no monster %d", id)
	return -1
}

// kindIDs returns the ids of kinds, for messages and comparisons.
func kindIDs(d *Data, kinds []MonsterKind) []string {
	ids := make([]string, len(kinds))
	for i, k := range kinds {
		ids[i] = d.Monster(k).ID
	}
	return ids
}

// TestChaptersFollowTheDesign checks the chapters the embedded data lists: their order, their final bosses, their swarms' kinds, three danger tiers each, multipliers that pay more chapter by chapter, and the one place a world refuses a chapter that does not exist.
func TestChaptersFollowTheDesign(t *testing.T) {
	d := DefaultData()
	if !slices.Equal(d.ChapterIDs, []string{"courtyard", "forest", "ruins"}) {
		t.Fatalf("chapters %v", d.ChapterIDs)
	}
	for i, c := range []struct {
		final  string
		roster []string
		ground string
	}{
		{"blobking", []string{"blob", "jelly", "puff"}, "ground/courtyard.jpg"},
		{"sporequeen", []string{"jelly", "shroom", "puff"}, "ground/forest.jpg"},
		{"colossus", []string{"blob", "jelly", "shroom", "puff"}, "ground/ruins.jpg"},
	} {
		ch := d.Chapter(i)
		if got := d.Monster(d.FinalBoss(i)).ID; got != c.final || ch.FinalBoss != c.final || !d.IsFinalBoss(d.FinalBoss(i)) {
			t.Errorf("chapter %s: final boss %s, want %s", ch.ID, got, c.final)
		}
		if got := kindIDs(d, d.ChapterRoster(i)); !slices.Equal(got, c.roster) {
			t.Errorf("chapter %s: swarm %v, want %v", ch.ID, got, c.roster)
		}
		if ch.Ground != c.ground || ch.Decor != ch.ID || ch.MaxTier() != 2 {
			t.Errorf("chapter %s: ground %s, decor %s, %d tiers", ch.ID, ch.Ground, ch.Decor, ch.MaxTier()+1)
		}
		for _, k := range append(d.ChapterRoster(i), d.FinalBoss(i)) {
			if !slices.Contains(d.ChapterKinds(i), k) {
				t.Errorf("chapter %s: %s is missing from its kinds %v", ch.ID, d.Monster(k).ID, kindIDs(d, d.ChapterKinds(i)))
			}
		}
		for j := range ch.Tiers {
			if i > 0 && ch.ScoreMultipliers[j] <= d.Chapter(i - 1).ScoreMultipliers[j] {
				t.Errorf("chapter %s: tier %d pays %v, no more than the chapter before", ch.ID, j, ch.ScoreMultipliers[j])
			}
		}
	}
	if d.IsFinalBoss(MonsterKind(0)) {
		t.Error("the blob counts as a final boss")
	}
	for _, ch := range []int{-1, len(d.Chapters)} {
		if _, err := New(Config{Seed: 1, Data: d, Chapter: ch}); err == nil {
			t.Errorf("a world of chapter %d was made", ch)
		}
	}
	if i, ok := d.ChapterIndex("forest"); !ok || i != 1 {
		t.Error("ChapterIndex does not find the forest")
	}
	if _, ok := d.ChapterIndex("moon"); ok {
		t.Error("ChapterIndex finds a chapter that does not exist")
	}
}

// TestEachChapterSpawnsOnlyItsRoster runs four minutes of each chapter, bosses, hordes, landmarks and all, with a hero that cannot fall walking outward, and checks that every monster that turns up is one of the chapter's kinds, every plain one of the swarm's, and every kind of the swarm turns up.
func TestEachChapterSpawnsOnlyItsRoster(t *testing.T) {
	d := DefaultData()
	d.Player.MaxHP = 1e9
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	rate := d.World.TickRate
	for ch := range d.Chapters {
		w := chapterWorld(t, d, 21, ch, false)
		h := w.AddPlayer(HumanSpec("me"))
		seen := map[MonsterKind]bool{}
		for n := 0; n < 240*rate; n++ {
			// Walk outward at 25 a second, so the run passes every tier's spawns.
			var in []PlayerInput
			if w.playerByID(h).Pos.X < min(4000, w.Seconds()*25) {
				in = []PlayerInput{{Player: h, Input: Input{MoveX: 1}}}
			}
			w.Step(in)
			for i := range w.monsters {
				m := &w.monsters[i]
				if !m.alive {
					continue
				}
				seen[m.Kind] = true
				if !slices.Contains(d.ChapterKinds(ch), m.Kind) {
					t.Fatalf("chapter %s: a %s turned up at %.0f s, not one of its kinds %v", d.Chapter(ch).ID, d.Monster(m.Kind).ID, w.Seconds(), kindIDs(d, d.ChapterKinds(ch)))
				}
				if !m.Elite && !m.Boss && !slices.Contains(d.ChapterRoster(ch), m.Kind) {
					t.Fatalf("chapter %s: a plain %s turned up at %.0f s, not one of its swarm %v", d.Chapter(ch).ID, d.Monster(m.Kind).ID, w.Seconds(), kindIDs(d, d.ChapterRoster(ch)))
				}
			}
		}
		for _, k := range d.ChapterRoster(ch) {
			if !seen[k] {
				t.Errorf("chapter %s: no %s turned up in four minutes", d.Chapter(ch).ID, d.Monster(k).ID)
			}
		}
	}
}

// TestBlobkingSplitsAtItsThresholds hits the courtyard's final boss down past each share of its health in splitAt and checks that each crossing splits off splitCount blobs once, a hit that crosses two shares splits twice, and its fall splits nothing more.
func TestBlobkingSplitsAtItsThresholds(t *testing.T) {
	d := quietData(t)
	w := chapterWorld(t, d, 3, 0, false)
	p := addAt(t, w, Vec{}, false)
	king := d.FinalBoss(0)
	md := d.Monster(king)
	if md.ID != "blobking" || !slices.Equal(md.SplitAt, []float64{0.75, 0.5, 0.25}) || md.SplitCount != 6 {
		t.Fatalf("the courtyard's final boss is %s, splitting %d at %v", md.ID, md.SplitCount, md.SplitAt)
	}
	if !w.spawnMonster(king, Vec{X: 300}, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	id := w.monsters[0].ID
	split, _ := d.MonsterKindByID(md.SplitInto)
	blobs := func() int {
		n := 0
		for i := range w.monsters {
			if m := &w.monsters[i]; m.alive && m.Kind == split {
				n++
			}
		}
		return n
	}
	hitTo := func(share float64) {
		t.Helper()
		i := monsterIdx(t, w, id)
		m := &w.monsters[i]
		w.hitMonster(i, m.HP-share*m.MaxHP, p, WeaponStar, 0, false, p.Pos)
	}
	for _, c := range []struct {
		to     float64
		blobs  int
		splits int
	}{{0.8, 0, 0}, {0.76, 0, 0}, {0.74, 6, 1}, {0.6, 6, 1}, {0.2, 18, 3}, {0.1, 18, 3}} {
		hitTo(c.to)
		m := monsterByID(w, id)
		if got := blobs(); got != c.blobs || m.splits != c.splits {
			t.Fatalf("hit to %.0f%% of its health: %d blobs and %d splits, want %d and %d", c.to*100, got, m.splits, c.blobs, c.splits)
		}
	}
	splitOff := func() int { return countEvents(w, EventSpawn, func(e Event) bool { return e.Monster == split }) }
	before := splitOff()
	w.hitMonster(monsterIdx(t, w, id), 1e9, p, WeaponStar, 0, false, p.Pos)
	if m := monsterByID(w, id); m != nil && m.alive {
		t.Fatal("the final boss did not fall")
	}
	if n := splitOff() - before; n != 0 {
		t.Fatalf("its fall split off %d more blobs", n)
	}
}

// TestSporequeenSummonsOnSchedule stands the forest's final boss next to a hero that cannot fall and checks that it calls a ring of summon.count puffs every summon.every seconds from its arrival, around itself, on top of the cap.
func TestSporequeenSummonsOnSchedule(t *testing.T) {
	d := quietData(t)
	w := chapterWorld(t, d, 4, 1, false)
	p := addAt(t, w, Vec{}, false)
	p.NumWeapons = 0
	invulnerable(p)
	queen := d.FinalBoss(1)
	md := d.Monster(queen)
	s := md.Summon
	if md.ID != "sporequeen" || s == nil || s.Kind != "puff" || s.Count != 4 || s.Every != 6 {
		t.Fatalf("the forest's final boss is %s, summoning %+v", md.ID, s)
	}
	if !w.spawnMonster(queen, Vec{X: 400}, rankBoss, p.ID) {
		t.Fatal("monsters full")
	}
	id := w.monsters[0].ID
	puff, _ := d.MonsterKindByID(s.Kind)
	rate := d.World.TickRate
	every := int(s.Every * float64(rate))
	puffs := func() (n int) {
		q := monsterByID(w, id)
		for i := range w.monsters {
			if m := &w.monsters[i]; m.alive && m.Kind == puff {
				n++
				if !m.extra || m.Owner != p.ID {
					t.Fatalf("a summoned puff counts towards the cap or belongs to %d", m.Owner)
				}
				if dist := m.Pos.Dist(q.Pos); dist > s.Radius+3*md.Speed*s.Every+100 {
					t.Fatalf("a puff stands %.0f from the queen", dist)
				}
			}
		}
		return n
	}
	for ring := 1; ring <= 3; ring++ {
		steps(w, every-1)
		if got := puffs(); got != (ring-1)*s.Count {
			t.Fatalf("a tick before ring %d: %d puffs, want %d", ring, got, (ring-1)*s.Count)
		}
		steps(w, 1)
		if got := puffs(); got != ring*s.Count {
			t.Fatalf("at ring %d (%.2f s): %d puffs, want %d", ring, w.Seconds(), got, ring*s.Count)
		}
	}
}

// TestChaptersHaveTheirOwnLayout checks that one seed lays out the chunks' decorations and the landmarks differently in each chapter, each chapter from its own decorations, and the same again for the same chapter.
func TestChaptersHaveTheirOwnLayout(t *testing.T) {
	d := DefaultData()
	type layout struct {
		decor     []Decoration
		landmarks []LandmarkState
	}
	lay := func(ch int) layout {
		w := chapterWorld(t, d, 7, ch, false)
		var l layout
		for x := -3; x <= 3; x++ {
			for y := -3; y <= 3; y++ {
				k := ChunkKey{X: int32(x), Y: int32(y)}
				w.ensureChunk(k)
				c := chunkState(t, w, k)
				l.decor = append(l.decor, c.DecorationList()...)
			}
		}
		l.landmarks = w.View().LandmarksNear(Vec{}, 9000, nil)
		return l
	}
	layouts := make([]layout, len(d.Chapters))
	for ch := range d.Chapters {
		layouts[ch] = lay(ch)
		again := lay(ch)
		if !slices.Equal(layouts[ch].decor, again.decor) || !slices.Equal(layouts[ch].landmarks, again.landmarks) {
			t.Fatalf("chapter %d: the same seed laid out differently", ch)
		}
		if len(layouts[ch].decor) == 0 || len(layouts[ch].landmarks) == 0 {
			t.Fatalf("chapter %d: %d decorations and %d landmarks", ch, len(layouts[ch].decor), len(layouts[ch].landmarks))
		}
		for _, dc := range layouts[ch].decor {
			if wt := d.Chapter(ch).Decorations[d.Chunks.Kinds[dc.Kind].ID]; wt <= 0 {
				t.Fatalf("chapter %d: a %s, which it does not weigh", ch, d.Chunks.Kinds[dc.Kind].ID)
			}
		}
	}
	for a := range layouts {
		for b := a + 1; b < len(layouts); b++ {
			if slices.Equal(layouts[a].decor, layouts[b].decor) {
				t.Errorf("chapters %d and %d lay out the same decorations", a, b)
			}
			same := 0
			for _, la := range layouts[a].landmarks {
				for _, lb := range layouts[b].landmarks {
					if la.Pos == lb.Pos {
						same++
					}
				}
			}
			if same > len(layouts[a].landmarks)/4 {
				t.Errorf("chapters %d and %d share %d of %d landmark places", a, b, same, len(layouts[a].landmarks))
			}
		}
	}
}
