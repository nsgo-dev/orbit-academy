package sim

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestDataRoundTripIsCanonical(t *testing.T) {
	d, err := ParseData(EmbeddedData())
	if err != nil {
		t.Fatal(err)
	}
	out, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SIM_PRINT_DATA") != "" {
		os.Stdout.WriteString("----BEGIN DATA----\n")
		os.Stdout.Write(out)
		os.Stdout.WriteString("----END DATA----\n")
	}
	if !bytes.Equal(out, EmbeddedData()) {
		t.Fatalf("data.yaml is not canonical: re-encode it (SIM_PRINT_DATA=1 prints the canonical form)")
	}
	again, err := ParseData(out)
	if err != nil {
		t.Fatal(err)
	}
	out2, err := again.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, out2) {
		t.Fatal("encode is not stable")
	}
}

func TestDataRefusesUnknownFields(t *testing.T) {
	cases := map[string]string{
		"top level":    "version: 1\nsurprise: 3\n",
		"nested":       strings.Replace(string(EmbeddedData()), "  radius: 14\n", "  radius: 14\n  wings: 2\n", 1),
		"weapon level": strings.Replace(string(EmbeddedData()), "{count: 2, damage: 9,", "{count: 2, bonus: 1, damage: 9,", 1),
		"spawn":        strings.Replace(string(EmbeddedData()), "      maxLive: 180\n", "      maxLive: 180\n      extra: 1\n", 1),
		"loot":         strings.Replace(string(EmbeddedData()), "    - name: m_small\n", "    - name: m_small\n      rare: true\n", 1),
	}
	for name, src := range cases {
		if _, err := ParseData([]byte(src)); err == nil {
			t.Errorf("%s: unknown field accepted", name)
		}
	}
}

func TestDataRefusesBadValues(t *testing.T) {
	cases := map[string][2]string{
		"version":           {"version: 3\n", "version: 2\n"},
		"weapon order":      {"  - id: star\n", "  - id: comet\n"},
		"count":             {"{count: 2, damage: 11,", "{count: 9, damage: 11,"},
		"behavior":          {"behavior: hop", "behavior: teleport"},
		"loot item":         {"        - item: magnet\n", "        - item: rocket\n"},
		"spawn enemy":       {"            - enemy: blob\n", "            - enemy: dragon\n"},
		"cap":               {"capMax: 140", "capMax: 900"},
		"tier count":        {"maxTier: 5", "maxTier: 4"},
		"start weapon":      {"startWeapon: star", "startWeapon: sword"},
		"second doc":        {"version: 3\n", "version: 3\n"},
		"chunk pity":        {"    - name: chunk0\n", "    - name: chunk0\n      pity:\n        - name: x\n          item: candy\n          guaranteeAt: 3\n"},
		"split twice":       {"splitInto: blob", "splitInto: bigblob"},
		"bot smoothing":     {"smoothing: 0.2", "smoothing: 1.5"},
		"hunt ramp":         {"huntFullSeconds: 195", "huntFullSeconds: 30"},
		"hunt ratio":        {"huntRatio: 1.6", "huntRatio: 0.5"},
		"drop misplace":     {"        - item: heart\n          weight: 5\n", "        - item: drop\n          weight: 5\n"},
		"run length":        {"lengthSeconds: 600", "lengthSeconds: 0"},
		"final unknown":     {"finalBoss: colossus", "finalBoss: dragon"},
		"final is boss":     {"finalBoss: colossus", "finalBoss: phantom"},
		"final splits":      {"finalBoss: colossus", "finalBoss: bigblob"},
		"event kind":        {"kind: horde", "kind: stampede"},
		"event order":       {"{at: 210, kind: elite", "{at: 100, kind: elite"},
		"climax names":      {"{at: 480, kind: climax}", "{at: 480, kind: climax, monster: blob}"},
		"armory count":      {"kind: armory, count: 2}", "kind: armory, count: 1}"},
		"armory names":      {"kind: armory, count: 2}", "kind: armory, monster: blob, count: 2}"},
		"elite hp":          {"kind: elite, monster: shroom, count: 1}", "kind: elite, monster: shroom, count: 1, hpScale: 2}"},
		"boss mass":         {"monster: bigblob, hpScale: 2.5}", "monster: bigblob, hpScale: 2.5, massScale: 2}"},
		"climax cap":        {"climax: {capMax: 180,", "climax: {capMax: 100,"},
		"climax room":       {"climax: {capMax: 180,", "climax: {capMax: 400,"},
		"climax tier":       {"minTier: 5,", "minTier: 9,"},
		"climax elite tier": {"eliteMinTier: 4,", "eliteMinTier: -1,"},
		"sigil volley":      {"{at: 480, interval: 5, count: 3}", "{at: 480, interval: 5, count: 4}"},
		"sigil order":       {"{at: 360, interval: 7, count: 2}", "{at: 200, interval: 7, count: 2}"},
		"sigil radius":      {"    radius: 70\n", "    radius: 0\n"},
		"linger full":       {"    fullSeconds: 20\n", "    fullSeconds: 5\n"},
		"linger pull":       {"    ringPull: 0.45\n", "    ringPull: 1\n"},
		"hunter kind":       {"    hunterKind: shroom\n", "    hunterKind: colossus\n"},
		"live below climax": {"      maxLive: 180\n", "      maxLive: 170\n"},
		"boss count":        {"kind: boss, monster: bigblob}", "kind: boss, monster: bigblob, count: 2}"},
		"horde count":       {"kind: horde, monster: blob, count: 18}", "kind: horde, monster: blob}"},
		"elite loot":        {"loot: m_elite", "loot: m_none"},
		"final event":       {"kind: boss, monster: bigblob}", "kind: boss, monster: colossus}"},
		"final in wave":     {"            - enemy: jelly\n", "            - enemy: colossus\n"},
		"final local":       {"local: [blob, jelly]", "local: [blob, colossus]"},
		"dash slow":         {"    distance: 90\n", "    distance: 20\n"},
		"dash instant":      {"    seconds: 0.2\n", "    seconds: 0.001\n"},
		"dash cooldown":     {"    cooldown: 3.5\n", "    cooldown: -1\n"},
	}
	for name, c := range cases {
		src := strings.Replace(string(EmbeddedData()), c[0], c[1], 1)
		if name == "second doc" {
			src += "---\nversion: 3\n"
		}
		if src == string(EmbeddedData()) {
			t.Fatalf("%s: replacement did not apply", name)
		}
		if _, err := ParseData([]byte(src)); err == nil {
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

// TestAreaOf checks the one mapping from danger tiers to areas: the default world's six tiers make three areas of two, every world's tiers fill the areas in order without a gap, and AreaTiers agrees with AreaOf and AreaStart.
func TestAreaOf(t *testing.T) {
	d := DefaultData()
	for tier, want := range []int{0, 0, 1, 1, 2, 2} {
		if got := d.AreaOf(tier); got != want {
			t.Errorf("tier %d lies in area %d, want %d", tier, got, want)
		}
	}
	if d.AreaOf(-1) != 0 || d.AreaOf(d.World.MaxTier+3) != NumAreas-1 {
		t.Error("tiers outside the world do not count as the nearest one")
	}
	for maxTier := range MaxTiers {
		w := d
		w.World.MaxTier = maxTier
		last := 0
		for tier := 0; tier <= maxTier; tier++ {
			a := w.AreaOf(tier)
			if a < last || a > last+1 || a >= NumAreas {
				t.Fatalf("maxTier %d: tier %d lies in area %d after area %d", maxTier, tier, a, last)
			}
			if first, end := w.AreaTiers(tier); first != w.AreaStart(a) || first > tier || end < tier || w.AreaOf(first) != a || w.AreaOf(end) != a {
				t.Fatalf("maxTier %d: tier %d spans [%d, %d] in area %d, which starts at %d", maxTier, tier, first, end, a, w.AreaStart(a))
			}
			last = a
		}
	}
}
