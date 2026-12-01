package view

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// mapScene is a fight for the radar: the hero mid-run beside a chest, a weaker student and a stronger one in range, a third far beyond the rim, and the boss come early.
type mapScene struct {
	weak, strong, far sim.PlayerID
}

// minimapScene starts a run for the radar: it finds a run whose world has a chest around its start, starts the same world again with the hero beside it, adds three students who stand still (they are not bots, so the render is the same from run to run) and plays until a boss and an elite, brought forward on the timeline, have come.
func minimapScene(t *testing.T, app *nsgotest.App, g *orbitGame) mapScene {
	t.Helper()
	ev := g.data.Events
	g.data.Events.WarnSeconds = 0.5
	g.data.Events.Timeline = []sim.TimedEvent{{At: 1, Kind: sim.EventBoss, Monster: "bigblob"}, {At: 1, Kind: sim.EventElite, Monster: "shroom", Count: 1}}
	if err := g.data.Validate(); err != nil {
		t.Fatal(err)
	}
	// Back to the real timeline once they have come, so later runs meet it as usual.
	defer func() {
		g.data.Events = ev
		if err := g.data.Validate(); err != nil {
			t.Error(err)
		}
	}()
	spec := midRunHero(g)
	box, best := sim.Vec{}, math.Inf(1)
	// Chests are rare: try the worlds of the next runs until one has a chest around its start.
	for range 30 {
		g.beginRun(spec, false)
		app.Advance(stepTime)
		for i := range g.run.view.PickupCount() {
			if pk := g.run.view.PickupAt(i); pk.Kind == sim.PickupBox && pk.Pos.Len() < best {
				box, best = pk.Pos, pk.Pos.Len()
			}
		}
		if !math.IsInf(best, 1) {
			break
		}
	}
	if math.IsInf(best, 1) {
		t.Fatal("no chest lies around the start of thirty runs")
	}
	// The same seed again, so the same chunks with the same chest load around the hero.
	g.runs--
	spec.Pos = box.Add(sim.Vec{X: -260, Y: 150})
	g.beginRun(spec, false)
	h := hero(t, g)
	var sc mapScene
	sc.weak = g.run.world.AddPlayer(sim.PlayerSpec{Name: "诺克斯", Skin: "frog", Personality: 0, Pos: h.Pos.Add(sim.Vec{X: 330, Y: -170}),
		Weapons: []sim.WeaponState{{Kind: sim.WeaponStar, Level: 1}}})
	sc.strong = g.run.world.AddPlayer(sim.PlayerSpec{Name: "赛琳", Skin: "bear", Personality: 1, Pos: h.Pos.Add(sim.Vec{X: -420, Y: 260}),
		Weapons: []sim.WeaponState{{Kind: sim.WeaponStar, Level: 7}, {Kind: sim.WeaponLolly, Level: 6}, {Kind: sim.WeaponZap, Level: 5}, {Kind: sim.WeaponBubble, Level: 5}}})
	sc.far = g.run.world.AddPlayer(sim.PlayerSpec{Name: "凯恩", Skin: "cat", Personality: 2, Pos: h.Pos.Add(sim.Vec{X: -300, Y: -1900}),
		Weapons: []sim.WeaponState{{Kind: sim.WeaponYoyo, Level: 3}, {Kind: sim.WeaponStar, Level: 2}}})
	for range 6 * stepRate {
		app.Advance(stepTime)
		boss, elite := false, false
		for i := range g.run.view.MonsterCount() {
			m := g.run.view.MonsterAt(i)
			boss, elite = boss || m.Boss, elite || m.Elite
		}
		if boss && elite {
			app.Advance(500 * time.Millisecond)
			return sc
		}
	}
	t.Fatal("the boss and the elite did not come")
	return sc
}

// blipOf returns the radar's marks of kind.
func blipsOf(g *orbitGame, kind blipKind) []mapBlip {
	var out []mapBlip
	for _, b := range g.blips {
		if b.kind == kind {
			out = append(out, b)
		}
	}
	return out
}

// TestMinimapMarksRivalsBossesAndChests checks on a desktop that the radar marks the weaker and the stronger student as such where they stand, the far one at its rim in its direction, the boss, the elite and the chest; that its screen reader text names the nearest student and the boss; and that it draws without allocating.
func TestMinimapMarksRivalsBossesAndChests(t *testing.T) {
	app, g := startGame(t, desktopDev)
	sc := minimapScene(t, app, g)
	nodes := canvasNodes(t, app)
	h := hero(t, g)
	for _, c := range []struct {
		id   sim.PlayerID
		kind blipKind
		rim  bool
	}{{sc.weak, blipWeaker, false}, {sc.strong, blipStronger, false}, {sc.far, numBlipKinds, true}} {
		p, ok := g.run.view.Player(c.id)
		if !ok {
			t.Fatalf("student %d left the world", c.id)
		}
		got := standing(g.data, &h, &p)
		if c.kind == numBlipKinds {
			// However the far student measures up, it is at the rim.
			c.kind = got
		}
		if got != c.kind {
			t.Errorf("%s is marked %d, want %d", p.Name, got, c.kind)
		}
		found := false
		for _, b := range blipsOf(g, c.kind) {
			found = found || b.rim == c.rim
		}
		if !found {
			t.Errorf("%s has no mark of kind %d (at the rim: %v) among %+v", p.Name, c.kind, c.rim, g.blips)
		}
	}
	// The far student is almost due north: its pip points that way, a unit vector, and it is the only student at the rim.
	for _, b := range g.blips {
		if b.rim && b.kind >= blipWeaker && (math.Abs(math.Hypot(float64(b.x), float64(b.y))-1) > 1e-3 || b.y > -0.9) {
			t.Errorf("the far student's pip points along (%v, %v)", b.x, b.y)
		}
	}
	if len(blipsOf(g, blipBoss)) == 0 {
		t.Errorf("the boss has no mark among %+v", g.blips)
	}
	if _, ok := eliteOf(g); !ok {
		t.Fatal("the elite fell before the radar was checked")
	}
	if len(blipsOf(g, blipElite)) == 0 {
		t.Errorf("the elite has no mark among %+v", g.blips)
	}
	inRange := false
	for _, b := range blipsOf(g, blipChest) {
		inRange = inRange || !b.rim
	}
	if !inRange {
		t.Errorf("the chest beside the hero has no mark in range among %+v", g.blips)
	}
	n := nodeByID(nodes, "minimap")
	if n == nil {
		t.Fatal("the radar names nothing for screen readers")
	}
	if !strings.Contains(n.Label, "诺克斯") || !strings.Contains(n.Label, "比你弱") || !strings.Contains(n.Label, "首领") {
		t.Errorf("the radar reads %q", n.Label)
	}
	if b := g.ui.hud.Widget(g.ui.ids.minimap).Bounds(); n.Bounds != b {
		t.Errorf("the radar's node %+v is not on its HUD node %+v", n.Bounds, b)
	}

	p := g.projection(g.viewSize(), 1)
	d := &core.Drawing{}
	g.drawMinimap(d, p, h, 1)
	if allocs := testing.AllocsPerRun(20, func() {
		d.Reset()
		g.drawMinimap(d, p, h, 1)
	}); allocs > 0 {
		t.Errorf("drawing the radar allocates %v times a frame", allocs)
	}
	t.Logf("the radar records %d drawing operations a frame", len(d.Ops))
}

// TestMinimapOpensOnAPhone checks that a phone shows the radar's button only, that a tap on it opens the radar under the button and the leaderboard and a tap on the radar closes it, with the button's state named for screen readers.
func TestMinimapOpensOnAPhone(t *testing.T) {
	app, g := startGame(t, phone)
	minimapScene(t, app, g)
	nodes := canvasNodes(t, app)
	toggle := nodeByID(nodes, mapToggle)
	if toggle == nil || toggle.Role != core.RoleButton || toggle.Expanded != core.ExpandedFalse {
		t.Fatalf("the map button is %+v", toggle)
	}
	if nodeByID(nodes, "minimap") != nil {
		t.Fatal("the radar shows before its button is tapped")
	}
	app.PressAt("game-view", centre(t, g.ui.hud, g.ui.ids.minimap))
	nodes = canvasNodes(t, app)
	radar := nodeByID(nodes, "minimap")
	if !g.mapExpanded || radar == nil || nodeByID(nodes, mapToggle).Expanded != core.ExpandedTrue {
		t.Fatal("a tap on the map button did not open the radar")
	}
	rb := radar.Bounds
	for _, id := range []string{g.ui.ids.minimap, g.ui.ids.board, g.ui.hudID("slots"), g.ui.hudID("pause")} {
		if b := g.ui.hud.Widget(id).Bounds(); overlaps(rb, b) {
			t.Errorf("the radar %+v overlaps %s %+v", rb, id, b)
		}
	}
	if right := float64(rb.Origin.X + rb.Size.Width); right > float64(phone.w-phone.safe.Right) || rb.Origin.Y+rb.Size.Height > phone.h-phone.safe.Bottom {
		t.Errorf("the radar %+v leaves the safe area", rb)
	}
	app.PressAt("game-view", core.Point{X: rb.Origin.X + rb.Size.Width/2, Y: rb.Origin.Y + rb.Size.Height/2})
	app.Advance(stepTime)
	if g.mapExpanded {
		t.Error("a tap on the radar did not close it")
	}
}

// overlaps reports whether two bounds share any area.
func overlaps(a, b core.Bounds) bool {
	return a.Origin.X < b.Origin.X+b.Size.Width && b.Origin.X < a.Origin.X+a.Size.Width &&
		a.Origin.Y < b.Origin.Y+b.Size.Height && b.Origin.Y < a.Origin.Y+a.Size.Height
}

// TestCompassNamesDirections checks the summary's eight directions with north up.
func TestCompassNamesDirections(t *testing.T) {
	for _, c := range []struct {
		dx, dy float64
		want   string
	}{{0, -1, "dir.n"}, {1, 0, "dir.e"}, {0, 1, "dir.s"}, {-1, 0, "dir.w"}, {1, -1, "dir.ne"}, {-1, 1, "dir.sw"}, {-1, -1, "dir.nw"}, {1, 1, "dir.se"}} {
		if got := compass[compassOf(c.dx, c.dy)]; got != c.want {
			t.Errorf("(%v, %v) is %s, want %s", c.dx, c.dy, got, c.want)
		}
	}
}
