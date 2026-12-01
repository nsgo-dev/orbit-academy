package view

import (
	"io/fs"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestStartWaitsForTheCoreImages starts where no image loads: the start button offers to try again and starts no run; once the images load, trying again enables it and it starts a run. While they load the button is disabled.
func TestStartWaitsForTheCoreImages(t *testing.T) {
	files := projectFS(t)
	app, g := startGame(t, desktopDev, func(a *nsgotest.App) { a.ImageSizes = nil })
	start := button(g.ui.title, "start")
	if g.core.state != loadFailed || start.Text != g.ui.t("title.retry") || start.Disabled {
		t.Fatalf("with no images the core load is %v and the start button reads %q, disabled %v", g.core.state, start.Text, start.Disabled)
	}
	if len(g.core.failed) != len(g.art.coreImages()) {
		t.Errorf("%d failed images listed, want %d", len(g.core.failed), len(g.art.coreImages()))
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
	if g.core.state != loadReady || start.Text != g.ui.t("title.start") || start.Disabled {
		t.Fatalf("after the images loaded the core load is %v and the start button reads %q, disabled %v", g.core.state, start.Text, start.Disabled)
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
	if g.core.state != loadReady || g.core.titleIn || !g.core.bladeIn {
		t.Fatalf("without the title art the core load is %v, title in %v, blade in %v", g.core.state, g.core.titleIn, g.core.bladeIn)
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

// TestStartShowsProgress checks that while the core images load the start button reads the share of their bytes loaded and names itself to screen readers as a progress bar, and that it is a button again once they are in.
func TestStartShowsProgress(t *testing.T) {
	app, g := startGame(t, phone)
	app.Post(func() {
		g.core.state, g.core.done, g.core.total = loadPending, 420, 1000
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
		g.core.done = 999
		g.fillStart()
	})
	app.Settle()
	if g.percent() != 99 {
		t.Errorf("one image short the button shows %d%%", g.percent())
	}
	app.Post(func() {
		g.core.state, g.core.done, g.core.readyAt = loadReady, 1000, g.clock
		g.fillStart()
	})
	app.Settle()
	n = nodeByID(canvasNodes(t, app), "start")
	if n == nil || n.Role != core.RoleButton || n.Label != g.ui.t("title.start") {
		t.Fatalf("once loaded the start button is named %+v", n)
	}
}

// TestLoadWeightsMatchFiles checks that loadKiB lists every image the title loads, at its file's size.
func TestLoadWeightsMatchFiles(t *testing.T) {
	files := projectFS(t)
	_, g := startGame(t, desktopDev)
	for _, src := range append(g.art.titleImages(), g.art.coreImages()...) {
		p := strings.TrimPrefix(src.URI, "asset:")
		info, err := fs.Stat(files, path.Join("resources", p))
		if err != nil {
			t.Error(err)
			continue
		}
		kib, ok := loadKiB[p]
		want := int((info.Size() + 512) / 1024)
		switch {
		case !ok:
			t.Errorf("loadKiB does not list %s, %d KiB", p, want)
		case kib < want*3/4 || kib > want*5/4:
			t.Errorf("loadKiB lists %s at %d KiB; the file is %d KiB", p, kib, want)
		}
	}
}

// TestRenderScreensWhileLoading renders the title while it loads, into .game/shots for review with TestRenderScreens's: the art's stand-in at 0% and at half way, the art in while the core images load, and the start button's highlight the moment they are in, on every device.
func TestRenderScreensWhileLoading(t *testing.T) {
	for _, dev := range devices {
		t.Run(dev.name, func(t *testing.T) {
			app, g := startGame(t, dev, nsgotest.TextEngine(nsgotest.PlatformTextEngine()))
			app.Advance(700 * time.Millisecond)
			set := func(titleIn, bladeIn bool, progress float64) {
				app.Post(func() {
					g.core.startedAt = g.clock - 10*time.Second
					g.core.titleIn, g.core.bladeIn = titleIn, bladeIn
					g.core.titleAt, g.core.bladeAt = g.clock-time.Second, g.clock-time.Second
					g.core.state, g.core.total = loadPending, 1000
					g.core.done = int(progress * 1000)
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
			// The core images in a moment ago: the start button's highlight, a quarter of the way through.
			app.Post(func() {
				g.core.state, g.core.done = loadReady, g.core.total
				g.core.readyAt = g.clock - readyGlow/4
				g.fillStart()
			})
			app.Settle()
			shoot(t, app, g, dev, "loading_ready")
		})
	}
}
