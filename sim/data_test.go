package sim

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestDataRoundTripIsCanonical checks that sim/data.yaml and every sim/chapters file are in the canonical form the encoder writes, and that encoding is stable. SIM_UPDATE_DATA=1 rewrites the files in canonical form instead.
func TestDataRoundTripIsCanonical(t *testing.T) {
	d, err := ParseData(EmbeddedData())
	if err != nil {
		t.Fatal(err)
	}
	update := os.Getenv("SIM_UPDATE_DATA") != ""
	check := func(name string, have []byte, encode func(*Data) ([]byte, error)) {
		out, err := encode(d)
		if err != nil {
			t.Fatal(err)
		}
		if update && !bytes.Equal(out, have) {
			if err := os.WriteFile(name, out, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("rewrote %s", name)
			return
		}
		if !bytes.Equal(out, have) {
			t.Fatalf("%s is not canonical: re-encode it (SIM_UPDATE_DATA=1 rewrites it)", name)
		}
		again, err := ParseData(EmbeddedData())
		if err != nil {
			t.Fatal(err)
		}
		out2, err := encode(again)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out, out2) {
			t.Fatalf("%s: encode is not stable", name)
		}
	}
	check("data.yaml", EmbeddedData(), (*Data).Encode)
	for i, id := range d.ChapterIDs {
		have, err := EmbeddedChapter(id)
		if err != nil {
			t.Fatal(err)
		}
		check("chapters/"+id+".yaml", have, func(d *Data) ([]byte, error) { return d.EncodeChapter(i) })
	}
}

// parseEdited parses the embedded data with old replaced by new, once, in file: "" for sim/data.yaml or a chapter's id for its sim/chapters file. It fails the test if the replacement does not apply.
func parseEdited(t *testing.T, name, file, old, new string) error {
	t.Helper()
	data := string(EmbeddedData())
	edit := func(src string) string {
		out := strings.Replace(src, old, new, 1)
		if out == src {
			t.Fatalf("%s: replacement did not apply", name)
		}
		return out
	}
	if file == "" {
		data = edit(data)
	}
	_, err := ParseDataWith([]byte(data), func(id string) ([]byte, error) {
		b, err := EmbeddedChapter(id)
		if err == nil && id == file {
			b = []byte(edit(string(b)))
		}
		return b, err
	})
	return err
}

func TestDataRefusesUnknownFields(t *testing.T) {
	if _, err := ParseData([]byte("version: 5\nsurprise: 3\n")); err == nil {
		t.Error("top level: unknown field accepted")
	}
	for name, c := range map[string][3]string{
		"nested":         {"", "  radius: 14\n", "  radius: 14\n  wings: 2\n"},
		"weapon level":   {"", "{count: 2, damage: 9,", "{count: 2, bonus: 1, damage: 9,"},
		"loot":           {"", "    - name: m_small\n", "    - name: m_small\n      rare: true\n"},
		"summon":         {"", "summon: {kind: puff,", "summon: {wave: 2, kind: puff,"},
		"chapter":        {"courtyard", "id: courtyard\n", "id: courtyard\nsurprise: 3\n"},
		"chapter climax": {"forest", "climax: {", "climax: {capMax: 3, "},
		"spawn":          {"ruins", "      maxLive: 180\n", "      maxLive: 180\n      extra: 1\n"},
		"trait":          {"", "      altarScale: 0.75\n", "      altarScale: 0.75\n      luck: 2\n"},
		"upgrade":        {"", "    - id: vitality\n", "    - id: vitality\n      refund: true\n"},
	} {
		if err := parseEdited(t, name, c[0], c[1], c[2]); err == nil {
			t.Errorf("%s: unknown field accepted", name)
		}
	}
}

func TestDataRefusesBadValues(t *testing.T) {
	// Each case replaces its first string with its second, once, in the file the key names after a slash (a chapter's id), or else in sim/data.yaml.
	cases := map[string][2]string{
		"version":                  {"version: 5\n", "version: 3\n"},
		"weapon order":             {"  - id: star\n", "  - id: comet\n"},
		"count":                    {"{count: 2, damage: 11,", "{count: 9, damage: 11,"},
		"behavior":                 {"behavior: hop", "behavior: teleport"},
		"loot item":                {"        - item: magnet\n", "        - item: rocket\n"},
		"cap":                      {"capMax: 140", "capMax: 900"},
		"start weapon":             {"startWeapon: star", "startWeapon: sword"},
		"second doc":               {"version: 5\n", "version: 5\n"},
		"chunk pity":               {"    - name: chunk0\n", "    - name: chunk0\n      pity:\n        - name: x\n          item: candy\n          guaranteeAt: 3\n"},
		"split twice":              {"splitInto: blob", "splitInto: bigblob"},
		"split at rises":           {"splitAt: [0.75, 0.5, 0.25]", "splitAt: [0.5, 0.75]"},
		"split at whole":           {"splitAt: [0.75, 0.5, 0.25]", "splitAt: [1, 0.5]"},
		"summon unknown":           {"summon: {kind: puff,", "summon: {kind: dragon,"},
		"summon splits":            {"summon: {kind: puff,", "summon: {kind: bigblob,"},
		"summon count":             {"count: 4, every: 6,", "count: 0, every: 6,"},
		"summon every":             {"count: 4, every: 6,", "count: 4, every: 0,"},
		"bot smoothing":            {"smoothing: 0.2", "smoothing: 1.5"},
		"hunt ramp":                {"huntFullSeconds: 195", "huntFullSeconds: 30"},
		"hunt ratio":               {"huntRatio: 1.6", "huntRatio: 0.5"},
		"drop misplace":            {"        - item: heart\n          weight: 5\n", "        - item: drop\n          weight: 5\n"},
		"run length":               {"lengthSeconds: 600", "lengthSeconds: 0"},
		"climax cap":               {"climax: {capMax: 180,", "climax: {capMax: 100,"},
		"climax room":              {"climax: {capMax: 180,", "climax: {capMax: 400,"},
		"climax tier":              {"minTier: 2,", "minTier: 3,"},
		"climax elite tier":        {"eliteMinTier: 1,", "eliteMinTier: -1,"},
		"sigil volley":             {"{at: 480, interval: 5, count: 3}", "{at: 480, interval: 5, count: 4}"},
		"sigil order":              {"{at: 360, interval: 7, count: 2}", "{at: 200, interval: 7, count: 2}"},
		"sigil radius":             {"    radius: 70\n", "    radius: 0\n"},
		"linger full":              {"    fullSeconds: 20\n", "    fullSeconds: 5\n"},
		"linger pull":              {"    ringPull: 0.45\n", "    ringPull: 1\n"},
		"hunter kind":              {"    hunterKind: shroom\n", "    hunterKind: colossus\n"},
		"elite loot":               {"loot: m_elite", "loot: m_none"},
		"dash slow":                {"    distance: 90\n", "    distance: 20\n"},
		"dash instant":             {"    seconds: 0.2\n", "    seconds: 0.001\n"},
		"dash cooldown":            {"    cooldown: 3.5\n", "    cooldown: -1\n"},
		"unknown chapter":          {"chapters: [courtyard, forest, ruins]", "chapters: [courtyard, forest, moon]"},
		"twice a chapter":          {"chapters: [courtyard, forest, ruins]", "chapters: [courtyard, forest, courtyard]"},
		"no chapter":               {"chapters: [courtyard, forest, ruins]", "chapters: []"},
		"points":                   {"pointsPerSecond: 10", "pointsPerSecond: 0"},
		"chapter version/forest":   {"version: 5\n", "version: 3\n"},
		"chapter id/forest":        {"id: forest\n", "id: woods\n"},
		"ground/forest":            {"ground: ground/forest.jpg\n", "ground: ''\n"},
		"decoration/courtyard":     {"decorations: {flowers: 5,", "decorations: {cactus: 5,"},
		"decoration weight/ruins":  {"decorations: {flowers: 2,", "decorations: {flowers: -2,"},
		"multipliers/courtyard":    {"scoreMultipliers: [1, 1.25, 2]", "scoreMultipliers: [1, 1.25]"},
		"multipliers fall/forest":  {"scoreMultipliers: [1.4, 1.7, 3]", "scoreMultipliers: [1.4, 1, 3]"},
		"chapter climax/ruins":     {"climax: {hpScale: 2.4,", "climax: {hpScale: 0,"},
		"spawn enemy/courtyard":    {"            - enemy: blob\n", "            - enemy: dragon\n"},
		"live below climax/ruins":  {"      maxLive: 180\n", "      maxLive: 170\n"},
		"final unknown/courtyard":  {"finalBoss: blobking", "finalBoss: dragon"},
		"final splits/ruins":       {"finalBoss: colossus", "finalBoss: bigblob"},
		"final in timeline/forest": {"finalBoss: sporequeen", "finalBoss: phantom"},
		"final event/ruins":        {"kind: boss, monster: bigblob}", "kind: boss, monster: colossus}"},
		"final in wave/forest":     {"            - enemy: jelly\n", "            - enemy: sporequeen\n"},
		"final local/courtyard":    {"local: [blob, jelly]", "local: [blob, blobking]"},
		"event kind/courtyard":     {"kind: horde", "kind: stampede"},
		"event order/courtyard":    {"{at: 210, kind: elite", "{at: 100, kind: elite"},
		"climax names/courtyard":   {"{at: 480, kind: climax}", "{at: 480, kind: climax, monster: blob}"},
		"armory count/forest":      {"kind: armory, count: 2}", "kind: armory, count: 1}"},
		"armory names/forest":      {"kind: armory, count: 2}", "kind: armory, monster: blob, count: 2}"},
		"elite hp/courtyard":       {"kind: elite, monster: jelly, count: 1}", "kind: elite, monster: jelly, count: 1, hpScale: 2}"},
		"boss mass/courtyard":      {"monster: bigblob, hpScale: 2.5}", "monster: bigblob, hpScale: 2.5, massScale: 2}"},
		"boss count/courtyard":     {"kind: boss, monster: bigblob}", "kind: boss, monster: bigblob, count: 2}"},
		"horde count/courtyard":    {"kind: horde, monster: blob, count: 18}", "kind: horde, monster: blob}"},
		"objective tier/forest":    {"kind: reach, tier: 2,", "kind: reach, tier: 3,"},
		"objective kind/ruins":     {"kind: vault, tier: 2,", "kind: chest, tier: 2,"},
		"objective order/ruins":    {"{at: 150, kind: vault", "{at: 10, kind: vault"},
		"objective reward/ruins":   {"kind: altar, reward: o_reward}", "kind: altar, reward: o_none}"},
		"tier scale/forest":        {"    hpScale: 1.7\n", "    hpScale: 0\n"},
		"tier loot/ruins":          {"    chunkLoot: chunk2\n", "    chunkLoot: chunk9\n"},
		"clear starlight/forest":   {"clearStarlight: 30\n", "clearStarlight: -1\n"},
		"character weapon":         {"  - skin: frog\n    weapon: bubble\n", "  - skin: frog\n    weapon: sword\n"},
		"character weapon twice":   {"  - skin: frog\n    weapon: bubble\n", "  - skin: frog\n    weapon: star\n"},
		"character twice":          {"  - skin: frog\n", "  - skin: hero\n"},
		"first character costs":    {"      altarScale: 0.75\n    cost: 0\n", "      altarScale: 0.75\n    cost: 10\n"},
		"character free":           {"    cost: 100\n", "    cost: 0\n"},
		"bot skin no character":    {"skins: [frog, bear, cat, bunny]", "skins: [frog, bear, cat, fox]"},
		"trait scale":              {"      dashScale: 0.75\n", "      dashScale: 3\n"},
		"trait speed":              {"      speed: 0.08\n", "      speed: -0.6\n"},
		"earn per":                 {"    survivalSeconds: 20\n", "    survivalSeconds: 0\n"},
		"earn negative":            {"    altar: 3\n", "    altar: -3\n"},
		"upgrade kind":             {"      kind: maxHP\n", "      kind: luck\n"},
		"upgrade kind twice":       {"      kind: speed\n", "      kind: maxHP\n"},
		"upgrade id twice":         {"    - id: swiftness\n", "    - id: vitality\n"},
		"upgrade cost":             {"      costs: [20, 40, 70]\n", "      costs: [20, 0, 70]\n"},
		"upgrade no ranks":         {"      costs: [20, 40, 70]\n", "      costs: []\n"},
		"upgrade step":             {"      kind: damage\n      step: 0.05\n", "      kind: damage\n      step: 0\n"},
		"head start ranks":         {"      costs: [80, 160]\n", "      costs: [80, 160, 320]\n"},
	}
	for name, c := range cases {
		file := ""
		if i := strings.LastIndexByte(name, '/'); i >= 0 {
			file = name[i+1:]
		}
		if name == "second doc" {
			if _, err := ParseData(append(EmbeddedData(), "---\nversion: 5\n"...)); err == nil {
				t.Errorf("%s: invalid data accepted", name)
			}
			continue
		}
		if err := parseEdited(t, name, file, c[0], c[1]); err == nil {
			t.Errorf("%s: invalid data accepted", name)
		}
	}
}

func TestDataLookups(t *testing.T) {
	d := DefaultData()
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		if d.Weapon(k).ID != k.String() {
			t.Fatalf("weapon %d is %s", k, d.Weapon(k).ID)
		}
		if d.Level(k, 0) != d.Level(k, 1) || d.Level(k, 99) != d.Level(k, MaxLevel) {
			t.Fatal("Level does not clamp")
		}
	}
	for _, id := range []string{"blob", "jelly", "shroom", "puff", "bigblob", "phantom", "colossus"} {
		if _, ok := d.MonsterKindByID(id); !ok {
			t.Fatalf("monster %s missing", id)
		}
	}
	if len(d.c.names) < d.World.MaxPlayers {
		t.Fatal("too few bot names")
	}
}
