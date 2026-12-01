package view

import (
	"log"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// loadState is how far the images a run cannot start without have loaded.
type loadState uint8

const (
	loadPending loadState = iota
	loadReady
	loadFailed
)

// coreLoad follows the loading of the core images: every student's and monster's atlas, the weapons and the pickups, which a run draws from its first frame. On the web every "asset:" image is fetched the first time it is drawn, about 6 MB for these, so the title keeps its start button disabled until they are in, rather than opening a run of invisible bodies.
type coreLoad struct {
	state loadState
	// pending counts the images still loading in the current attempt; failed lists the ones that did not load.
	pending int
	failed  []string
	// attempt numbers the attempts, so an answer from an earlier one is ignored.
	attempt int
}

// coreImages returns the images a run draws from its first frame.
func (a *art) coreImages() []core.ImageSource {
	var out []core.ImageSource
	for _, set := range [...]map[string]*animated{a.chars, a.monsters} {
		for _, an := range set {
			out = append(out, an.src)
		}
	}
	for _, w := range a.weapons {
		out = append(out, w.src)
	}
	for _, p := range a.pickups {
		if p.src.URI != "" {
			out = append(out, p.src)
		}
	}
	return out
}

// loadCore starts loading the core images and shows the start button as loading until they are in. A failed load is logged and leaves the start button offering to try again.
func (g *orbitGame) loadCore() {
	g.core.attempt++
	attempt := g.core.attempt
	images := g.art.coreImages()
	g.core.state, g.core.pending, g.core.failed = loadPending, len(images), nil
	g.fillStart()
	g.cx.Run(func() {
		for _, src := range images {
			g.cx.PrefetchImage(src, func(ok bool) {
				if attempt != g.core.attempt {
					return
				}
				g.core.pending--
				if !ok {
					g.core.failed = append(g.core.failed, src.URI)
				}
				if g.core.pending > 0 {
					return
				}
				g.core.state = loadReady
				if len(g.core.failed) > 0 {
					g.core.state = loadFailed
					log.Printf("orbitacademy: %d core images did not load: %s", len(g.core.failed), strings.Join(g.core.failed, ", "))
				}
				g.fillStart()
			})
		}
	})
}

// fillStart shows the title's start button for the core images' state: disabled while they load, offering to try again when they failed.
func (g *orbitGame) fillStart() {
	b := button(g.ui.title, "start")
	switch g.core.state {
	case loadPending:
		b.Text, b.Disabled = g.ui.t("title.loading"), true
	case loadFailed:
		b.Text, b.Disabled = g.ui.t("title.retry"), false
	default:
		b.Text, b.Disabled = g.ui.t("title.start"), false
	}
}

// startFromTitle starts a run from the title once the core images are in, tries loading them again after a failure, and does nothing while they load.
func (g *orbitGame) startFromTitle() {
	switch g.core.state {
	case loadReady:
		g.startRun()
	case loadFailed:
		g.loadCore()
	}
}
