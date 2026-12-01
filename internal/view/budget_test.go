package view

import (
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// ultrawide is a 3440x1440 desktop monitor, the widest view the ground has to tile.
var ultrawide = device{"ultrawide", 3440, 1440, core.IdiomDesktop, core.Edges{}}

// soakHero is a hero strong enough to hold a busy fight for minutes, standing just inside the courtyard's border with the forest.
func soakHero(g *orbitGame) sim.PlayerSpec {
	spec := sim.HumanSpec(g.ui.t("you"))
	spec.Pos = sim.Vec{X: g.art.ground.edges[0] - 500}
	spec.Weapons = []sim.WeaponState{
		{Kind: sim.WeaponStar, Level: 6},
		{Kind: sim.WeaponBubble, Level: 5},
		{Kind: sim.WeaponYoyo, Level: 5},
		{Kind: sim.WeaponZap, Level: 4},
		{Kind: sim.WeaponLolly, Level: 4},
	}
	return spec
}

// nearBorder reports whether the world rectangle view reaches into a band where one area's ground fades into the next.
func nearBorder(gr *ground, view sim.Rect) bool {
	near := math.Hypot(max(0, view.Min.X, -view.Max.X), max(0, view.Min.Y, -view.Max.Y))
	far := math.Hypot(max(math.Abs(view.Min.X), math.Abs(view.Max.X)), max(math.Abs(view.Min.Y), math.Abs(view.Max.Y)))
	for _, e := range gr.edges {
		if far >= e-groundBlend/2 && near <= e+groundBlend/2 {
			return true
		}
	}
	return false
}

// soakWalk returns the direction, a unit vector, a soaking hero at pos walks in t seconds into the soak: round the origin along the border at distance edge, weaving in and out across its band every 16 seconds, so the view keeps meeting border tiles it has not met for a while.
func soakWalk(edge float64, pos sim.Vec, t float64) (float64, float64) {
	r := max(math.Hypot(pos.X, pos.Y), 1)
	ux, uy := pos.X/r, pos.Y/r
	target := edge + 450*math.Sin(t*2*math.Pi/16)
	out := min(max((target-r)/150, -1.5), 1.5)
	dx, dy := -uy+ux*out, ux+uy*out
	l := math.Hypot(dx, dy)
	return dx / l, dy / l
}

// liveHeap returns the live heap after a full collection.
func liveHeap() uint64 {
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.HeapAlloc
}

// Budgets of a busy fight's frame, with headroom over what the game draws and keeps.
const (
	// opsBudget is how many drawing operations a frame of a busy fight may record. A soak's frames record about 1900 on average and 3600 at most; maxParticles particles alone take about 3600 (TestParticlesDrawTheSamePixels), so a frame at the particle cap over a busy fight stays well under this.
	opsBudget = 9000
	// heapGrowthBudget is how much the live heap's floor, less the baked ground tiles, may rise between the first and the last minute of a soak.
	heapGrowthBudget = 6 << 20
)

// TestBusyFightStaysWithinBudget plays a busy fight on an ultrawide monitor for SOAK_MINUTES of play (2 by default), walking the hero round the origin along the courtyard's border with the forest and in and out across it, and checks that no frame bakes more than groundBakesPerFrame border tiles, that every frame records fewer than opsBudget drawing operations, that the ground keeps no more baked border tiles than the view and its margin hold, and that the live heap stays flat. It logs the worst frame time, which is wall-clock time and so not asserted.
func TestBusyFightStaysWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("a soak of minutes")
	}
	minutes := 2.0
	if s := os.Getenv("SOAK_MINUTES"); s != "" {
		m, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatal(err)
		}
		minutes = m
	}
	app, g := startGame(t, ultrawide)
	g.beginRun(soakHero(g), false)
	canvas := app.Find("game-canvas")
	const warmUp = 60 * stepRate
	frames := int(minutes * 60 * stepRate)
	var (
		ops, opsMax, particlesMax, blendsMax, runs int
		worst, worstBorder                         time.Duration
		times                                      []time.Duration
		floors                                     []uint64
		floor                                      uint64 = math.MaxUint64
	)
	held := map[string]bool{}
	hold := func(key string, on bool) {
		if held[key] != on {
			if on {
				app.KeyDown(key)
			} else {
				app.KeyUp(key)
			}
			held[key] = on
		}
	}
	for f := range frames {
		h, _ := g.run.view.Player(g.run.human)
		dx, dy := soakWalk(g.art.ground.edges[0], h.Pos, float64(f)/stepRate)
		hold("right", dx > 0.38)
		hold("left", dx < -0.38)
		hold("down", dy > 0.38)
		hold("up", dy < -0.38)
		bakes := g.art.ground.bakes
		start := time.Now()
		app.Advance(stepTime)
		took := time.Since(start)
		if n := g.art.ground.bakes - bakes; n > groundBakesPerFrame {
			t.Fatalf("a frame baked %d ground tiles", n)
		}
		if g.screen != screenPlay || g.run.overTicks > 0 {
			runs++
			g.beginRun(soakHero(g), false)
			continue
		}
		if f < warmUp {
			continue
		}
		n := len(canvas.Drawing.Ops)
		ops += n
		opsMax = max(opsMax, n)
		particlesMax = max(particlesMax, len(g.fx.particles))
		blendsMax = max(blendsMax, len(g.art.ground.blends))
		times = append(times, took)
		worst = max(worst, took)
		if nearBorder(g.art.ground, g.cam.rect(g.viewSize())) {
			worstBorder = max(worstBorder, took)
		}
		if (f-warmUp)%(5*stepRate) == 0 {
			// The baked border tiles in view come and go as the hero weaves across the border; a leak shows in the rest.
			floor = min(floor, liveHeap()-uint64(bakedTiles(g.art.ground))*groundTexels*groundTexels*4)
		}
		if (f-warmUp+1)%(60*stepRate) == 0 {
			floors = append(floors, floor)
			floor = math.MaxUint64
		}
	}
	for k := range held {
		hold(k, false)
	}
	measured := len(times)
	if measured == 0 {
		t.Fatal("no frame was measured after the warm-up")
	}
	slices.Sort(times)
	t.Logf("%d frames after a %d s warm-up (%d restarts): ops/frame mean %d, max %d; particles max %d; ground tiles held max %d, baked %d", measured, warmUp/stepRate, runs, ops/measured, opsMax, particlesMax, blendsMax, g.art.ground.bakes)
	t.Logf("frame time p50 %v, p99 %v, worst %v, worst with a border in view %v", times[measured/2], times[measured*99/100], worst, worstBorder)
	for i, fl := range floors {
		t.Logf("live heap floor, less the baked ground tiles, in minute %d after the warm-up: %.1f MiB", i+1, float64(fl)/(1<<20))
	}
	if opsMax > opsBudget {
		t.Errorf("a frame recorded %d drawing operations, over the budget of %d", opsMax, opsBudget)
	}
	if limit := groundWorkingSet(ultrawide, wideCameraHeight); blendsMax > limit {
		t.Errorf("the ground kept %d baked tiles, more than the %d a view and its margin hold", blendsMax, limit)
	}
	if len(floors) >= 2 {
		if grew := int64(floors[len(floors)-1]) - int64(floors[0]); grew > heapGrowthBudget {
			t.Errorf("the live heap's floor grew %.1f MiB from the first minute to the last", float64(grew)/(1<<20))
		}
	}
}

// groundWorkingSet is how many ground tiles a view of dev's size, camHeight world units high, touches with a tile's margin all round.
func groundWorkingSet(dev device, camHeight float64) int {
	h := camHeight
	w := h * float64(dev.w) / float64(dev.h)
	cols := int(math.Ceil(w/groundTile)) + 1 + 2*groundMargin
	rows := int(math.Ceil(h/groundTile)) + 1 + 2*groundMargin
	return cols * rows
}

// BenchmarkBusyFightFrame measures one frame of a busy fight on a desktop window: a fixed step of the world and the drawing of the frame. Run it with -benchmem; its allocations include NSGo's own per frame.
func BenchmarkBusyFightFrame(b *testing.B) {
	app, g := startGame(b, desktopDev)
	begin := func() {
		// The busy fight of TestRenderScreens: a hero holding their ground while the swarm closes in.
		spec := sim.HumanSpec(g.ui.t("you"))
		spec.Weapons = []sim.WeaponState{{Kind: sim.WeaponStar, Level: 3}, {Kind: sim.WeaponBubble, Level: 3}}
		g.beginRun(spec, false)
		for range 200 {
			app.Advance(time.Second)
			if g.screen != screenPlay || g.run.overTicks > 0 {
				break
			}
			if monstersInView(g) >= busyFight {
				return
			}
		}
		b.Fatal("the fight did not get busy")
	}
	begin()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		app.Advance(stepTime)
		if g.screen != screenPlay || g.run.overTicks > 0 {
			b.StopTimer()
			begin()
			b.StartTimer()
		}
	}
}

// bakedTiles counts the border tiles gr holds baked.
func bakedTiles(gr *ground) int {
	n := 0
	for _, bt := range gr.blends {
		if bt.src.Pixels != nil {
			n++
		}
	}
	return n
}

// TestCrossingBordersKeepsFramesShort walks the camera of an ultrawide monitor out across the courtyard's border with the forest along eight directions at a student's speed, each time on a fresh ground and from where the border first comes into view, then back to the origin. It checks that no frame bakes more than groundBakesPerFrame tiles and that two seconds away from every border the ground holds no baked tiles. It logs, for each crossing, the time the ground took to draw in its slowest frame (the least of three tries, as the time is wall-clock) and the most tiles a frame baked, and the live heap at the borders and back at the origin.
func TestCrossingBordersKeepsFramesShort(t *testing.T) {
	if testing.Short() {
		t.Skip("walks across a border 24 times")
	}
	_, g := startGame(t, ultrawide)
	g.beginRun(soakHero(g), false)
	files, tierDistance := projectFS(t), g.data.World.TierDistance
	speed := g.data.Player.Speed / stepRate
	frame := func(pos sim.Vec) (time.Duration, int) {
		before := bakedTiles(g.art.ground)
		g.clock += stepTime
		g.cam.snap(pos)
		p := g.projection(g.size, 1)
		s := time.Now()
		g.drawGround(&core.Drawing{}, p, p.worldRect())
		return time.Since(s), bakedTiles(g.art.ground) - before
	}
	worst := make([]time.Duration, 8)
	mostBakes := 0
	var atBorder uint64
	for try := range 3 {
		for i := range 8 {
			gr, err := loadGround(files, tierDistance)
			if err != nil {
				t.Fatal(err)
			}
			g.art.ground = gr
			a := float64(i) * math.Pi / 4
			u := sim.Vec{X: math.Cos(a), Y: math.Sin(a)}
			view := g.cam.rect(g.viewSize())
			// Start where the view's far corner just reaches the band.
			r := gr.edges[0] - groundBlend/2 - math.Hypot(view.Max.X-view.Min.X, view.Max.Y-view.Min.Y)/2
			var w time.Duration
			for f := range 10 * stepRate {
				d := r + float64(f)*speed
				took, baked := frame(sim.Vec{X: u.X * d, Y: u.Y * d})
				w = max(w, took)
				mostBakes = max(mostBakes, baked)
			}
			if try == 0 || w < worst[i] {
				worst[i] = w
			}
			atBorder = max(atBorder, liveHeap())
		}
	}
	for range 2 * stepRate {
		frame(sim.Vec{})
	}
	away := liveHeap()
	t.Logf("the ground's slowest frame of each crossing, least of three tries: %v; at most %d tiles baked in a frame", worst, mostBakes)
	t.Logf("live heap: up to %.1f MiB at a border, %.1f MiB two seconds back at the origin, with %d baked tiles held there", float64(atBorder)/(1<<20), float64(away)/(1<<20), len(g.art.ground.blends))
	if mostBakes > groundBakesPerFrame {
		t.Errorf("a frame baked %d ground tiles", mostBakes)
	}
	if n := len(g.art.ground.blends); n != 0 {
		t.Errorf("two seconds away from every border the ground still holds %d baked tiles", n)
	}
}

// BenchmarkGroundBake measures baking one border tile, the ground's cost for every tile a frame bakes.
func BenchmarkGroundBake(b *testing.B) {
	gr, err := loadGround(projectFS(b), sim.DefaultData().World.TierDistance)
	if err != nil {
		b.Fatal(err)
	}
	tx := int(gr.edges[0]) / groundTile
	b.ReportAllocs()
	for range b.N {
		gr.bake(0, float64(tx*groundTile), 0)
	}
}
