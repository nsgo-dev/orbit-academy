package view

import (
	"testing"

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
	if pendingText != g.ui.t("title.loading") || !pendingDisabled {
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
