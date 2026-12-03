package view

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestStartWaitsForTheSharedSet starts where no image loads: the start button offers to try again and starts no run, and the world set does not start; once the images load, trying again enables it and it starts a run. While they load the button is disabled.
func TestStartWaitsForTheSharedSet(t *testing.T) {
	files := projectFS(t)
	app, g := startGame(t, desktopDev, func(a *nsgotest.App) { a.ImageSizes = nil })
	start := button(g.ui.title, "start")
	if g.load.shared.state != loadFailed || start.Text != g.ui.t("title.retry") || start.Disabled {
		t.Fatalf("with no images the shared set is %v and the start button reads %q, disabled %v", g.load.shared.state, start.Text, start.Disabled)
	}
	if len(g.load.shared.failed) != len(g.load.shared.images) {
		t.Errorf("%d failed images listed, want %d", len(g.load.shared.failed), len(g.load.shared.images))
	}
	if g.load.world.state != loadIdle {
		t.Errorf("the world set is %v while the shared set failed", g.load.world.state)
	}
	app.Key("enter")
	app.Advance(stepTime)
	waitBaked(t, app, g)
	if g.run != nil || g.screen != screenTitle {
		t.Fatal("a run started without its images")
	}

	imagesLoad(t, files)(app)
	var pendingText string
	var pendingDisabled bool
	app.Post(func() {
		g.startFromTitle()
		pendingText, pendingDisabled = start.Text, start.Disabled
	})
	app.Settle()
	if pendingText != g.ui.t("title.loading", l10n.Param("percent", 0)) || !pendingDisabled {
		t.Errorf("while loading the start button reads %q, disabled %v", pendingText, pendingDisabled)
	}
	waitBaked(t, app, g)
	if g.load.shared.state != loadReady || g.load.world.state != loadReady || start.Text != g.ui.t("title.start") || start.Disabled {
		t.Fatalf("after the images loaded the shared set is %v, the world %v, and the start button reads %q, disabled %v", g.load.shared.state, g.load.world.state, start.Text, start.Disabled)
	}
	tap(t, app, g.ui.title, "start")
	if g.run == nil || g.screen != screenPlay {
		t.Fatal("the start button did not start a run once the images loaded")
	}
}

// TestTitleArtIsNotRequired loads everything but the title art: the start button still becomes ready, and the title keeps the art's stand-in.
func TestTitleArtIsNotRequired(t *testing.T) {
	files := projectFS(t)
	app, g := startGame(t, desktopDev, func(a *nsgotest.App) {
		imagesLoad(t, files)(a)
		delete(a.ImageSizes, "asset:ui/title.jpg")
	})
	if g.load.shared.state != loadReady || g.load.titleIn || !g.load.bladeIn {
		t.Fatalf("without the title art the shared set is %v, title in %v, blade in %v", g.load.shared.state, g.load.titleIn, g.load.bladeIn)
	}
	if g.titleFade() != 0 {
		t.Error("the title fades in art that did not load")
	}
	if g.progress() != 1 || g.percent() != 100 {
		t.Errorf("after the load the progress is %v (%d%%)", g.progress(), g.percent())
	}
	tap(t, app, g.ui.title, "start")
	if g.run == nil {
		t.Fatal("the start button did not start a run without the title art")
	}
}

// TestStartShowsProgress checks that while the shared set loads the start button reads the share of its bytes loaded and names itself to screen readers as a progress bar, and that it is a button again once they are in.
func TestStartShowsProgress(t *testing.T) {
	app, g := startGame(t, phone)
	app.Post(func() {
		g.load.shared.state, g.load.shared.done, g.load.shared.total = loadPending, 420, 1000
		g.fillStart()
	})
	app.Settle()
	start := button(g.ui.title, "start")
	if want := g.ui.t("title.loading", l10n.Param("percent", 42)); start.Text != want || !start.Disabled {
		t.Errorf("at 42%% the start button reads %q, disabled %v; want %q", start.Text, start.Disabled, want)
	}
	n := nodeByID(canvasNodes(t, app), "start")
	if n == nil || n.Role != core.RoleProgressBar || n.Value != 42 || n.Max != 100 || n.ValueText != "42%" || n.Label != g.ui.t("title.loadingName") {
		t.Fatalf("while loading the start button is named %+v", n)
	}
	// Everything answered but one image: the button does not claim 100%.
	app.Post(func() {
		g.load.shared.done = 999
		g.fillStart()
	})
	app.Settle()
	if g.percent() != 99 {
		t.Errorf("one image short the button shows %d%%", g.percent())
	}
	app.Post(func() {
		g.load.shared.state, g.load.shared.done, g.load.shared.readyAt = loadReady, 1000, g.clock
		g.fillStart()
	})
	app.Settle()
	n = nodeByID(canvasNodes(t, app), "start")
	if n == nil || n.Role != core.RoleButton || n.Label != g.ui.t("title.start") {
		t.Fatalf("once loaded the start button is named %+v", n)
	}
}

// TestRenderScreensWhileLoading renders the title while it loads, into .game/shots for review with TestRenderScreens's: the art's stand-in at 0% and at half way, the art in while the shared set loads, the start button's highlight the moment it is in, and a start pressed before the world set is in waiting for it, on every device and on a phone held upright.
func TestRenderScreensWhileLoading(t *testing.T) {
	for _, dev := range append(slices.Clone(devices), upright) {
		t.Run(dev.name, func(t *testing.T) {
			app, g := startGame(t, dev, nsgotest.TextEngine(nsgotest.PlatformTextEngine()))
			app.Advance(700 * time.Millisecond)
			set := func(titleIn, bladeIn bool, progress float64) {
				app.Post(func() {
					g.load.startedAt = g.clock - 10*time.Second
					g.load.titleIn, g.load.bladeIn = titleIn, bladeIn
					g.load.titleAt, g.load.bladeAt = g.clock-time.Second, g.clock-time.Second
					g.load.shared.state, g.load.shared.total = loadPending, 1000
					g.load.shared.done = int(progress * 1000)
					g.fillStart()
				})
				app.Settle()
			}
			set(false, false, 0)
			shoot(t, app, g, dev, "loading_start")
			set(false, false, 0.5)
			shoot(t, app, g, dev, "loading_half")
			set(true, true, 0.72)
			shoot(t, app, g, dev, "loading_art")
			// The shared set in a moment ago: the start button's highlight, a quarter of the way through.
			app.Post(func() {
				g.load.shared.state, g.load.shared.done = loadReady, g.load.shared.total
				g.load.shared.readyAt = g.clock - readyGlow/4
				g.fillStart()
			})
			app.Settle()
			shoot(t, app, g, dev, "loading_ready")
			// A start pressed with the world set a third of the way in: the button waits on it.
			app.Post(func() {
				g.load.world.state, g.load.world.total = loadPending, 1000
				g.load.world.done = 330
				g.load.waitWorld = true
				g.fillStart()
			})
			app.Settle()
			shoot(t, app, g, dev, "loading_world")
		})
	}
}
