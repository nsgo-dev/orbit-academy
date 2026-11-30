package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/gametest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/spinlings/sim"
)

// shotsDir is where the review renders go; .game/ is ignored by Git.
const shotsDir = ".game/shots"

var (
	resourcesOnce   sync.Once
	resourceImages  map[string]image.Image
	resourceBytes   map[string][]byte
	resourceLoadErr error
)

// loadResourceImages decodes every image in resources/, keyed by its "asset:" URI, for the software renderer.
func loadResourceImages(t *testing.T) (map[string]image.Image, map[string][]byte) {
	t.Helper()
	fsys := projectFS(t)
	resourcesOnce.Do(func() {
		resourceImages, resourceBytes = map[string]image.Image{}, map[string][]byte{}
		resourceLoadErr = fs.WalkDir(fsys, "resources", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if ext := path.Ext(p); ext != ".png" && ext != ".jpg" {
				return nil
			}
			data, err := fs.ReadFile(fsys, p)
			if err != nil {
				return err
			}
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			uri := "asset:" + strings.TrimPrefix(p, "resources/")
			resourceImages[uri], resourceBytes[uri] = img, data
			return nil
		})
	})
	if resourceLoadErr != nil {
		t.Fatal(resourceLoadErr)
	}
	return resourceImages, resourceBytes
}

// shoot draws the game's current frame on dev and writes it as <name>_<device>.png with the software renderer gametest.RenderOps, and, where the platform has a windowless renderer with its fonts, as <name>_<device>_text.png too, which shows the Chinese text RenderOps's bitmap font leaves out. It fails on a frame that is one flat colour.
func shoot(t *testing.T, app *nsgotest.App, g *orbitGame, dev device, name string) {
	t.Helper()
	imgs, raw := loadResourceImages(t)
	size := core.Size{Width: dev.w, Height: dev.h}
	d := &core.Drawing{}
	app.Post(func() { g.draw(d, size) })
	app.Settle()
	if len(d.Ops) == 0 {
		t.Fatalf("%s on %s drew nothing", name, dev.name)
	}
	for _, src := range d.Images {
		if src.URI != "" && imgs[src.URI] == nil {
			t.Errorf("%s on %s draws %s, which is not in resources/", name, dev.name, src.URI)
		}
	}
	img := gametest.RenderOps(int(dev.w), int(dev.h), d, gametest.RenderOptions{Images: imgs, Background: color.RGBA{0x10, 0x1a, 0x33, 0xff}})
	if colors := distinctColors(img); colors < 64 {
		t.Errorf("%s on %s renders only %d colours", name, dev.name, colors)
	}
	if err := os.MkdirAll(shotsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(shotsDir, name+"_"+dev.name+".png")
	if err := gametest.WritePNG(file, img); err != nil {
		t.Fatal(err)
	}
	for i, src := range d.Images {
		if data := raw[src.URI]; data != nil {
			d.Images[i] = core.ImageSource{Data: data}
		}
	}
	text, err := nsgotest.Render(d, size, 1)
	if errors.Is(err, nsgotest.ErrNoPlayer) {
		return
	}
	if err != nil {
		t.Logf("%s on %s: the platform renderer failed: %v", name, dev.name, err)
		return
	}
	if err := gametest.WritePNG(filepath.Join(shotsDir, name+"_"+dev.name+"_text.png"), text); err != nil {
		t.Fatal(err)
	}
}

// distinctColors counts the colours of a sample of img's pixels.
func distinctColors(img *image.RGBA) int {
	seen := map[[3]uint8]bool{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 7 {
		for x := b.Min.X; x < b.Max.X; x += 7 {
			c := img.RGBAAt(x, y)
			seen[[3]uint8{c.R, c.G, c.B}] = true
		}
	}
	return len(seen)
}

// midRunHero is a hero some minutes into a run, with several kinds of weapons, so the renders show the HUD's slots and every orbit.
func midRunHero(g *orbitGame) sim.PlayerSpec {
	spec := sim.HumanSpec(g.ui.t("you"))
	spec.Weapons = []sim.WeaponState{
		{Kind: sim.WeaponStar, Level: 5},
		{Kind: sim.WeaponBubble, Level: 3},
		{Kind: sim.WeaponYoyo, Level: 4},
		{Kind: sim.WeaponZap, Level: 2},
	}
	return spec
}

// walk holds each arrow key in turn for a while, so the hero circles.
func walk(app *nsgotest.App, total time.Duration) {
	keys := []string{"right", "down", "left", "up"}
	for i := 0; time.Duration(i)*1500*time.Millisecond < total; i++ {
		k := keys[i%len(keys)]
		app.KeyDown(k)
		app.Advance(1500 * time.Millisecond)
		app.KeyUp(k)
	}
}

// TestRenderScreens renders the title, play at the start, a busy fight, a clash, the pause menu and the result on a phone in landscape with a notch on the left, a tablet and a desktop, into PNGs under .game/shots for review.
func TestRenderScreens(t *testing.T) {
	for _, dev := range devices {
		t.Run(dev.name, func(t *testing.T) {
			app, g := startGame(t, dev)
			app.Advance(700 * time.Millisecond)
			shoot(t, app, g, dev, "title")

			g.startRun()
			app.Advance(1500 * time.Millisecond)
			shoot(t, app, g, dev, "play")

			// A busy fight: a hero well into a run, a minute of monsters gathering.
			g.beginRun(midRunHero(g))
			walk(app, 60*time.Second)
			if g.screen != screenPlay {
				t.Fatal("the hero fell before the fight could be drawn")
			}
			app.Advance(200 * time.Millisecond)
			if n := g.run.view.MonsterCount(); n < 25 {
				t.Errorf("the fight has only %d monsters", n)
			}
			shoot(t, app, g, dev, "fight")

			// Pause over the fight.
			g.setPaused(true)
			app.Advance(stepTime)
			shoot(t, app, g, dev, "pause")
			g.setPaused(false)

			// A clash: a rival student right beside the hero, until their weapons meet.
			g.beginRun(midRunHero(g))
			app.Advance(500 * time.Millisecond)
			h := hero(t, g)
			g.run.world.AddPlayer(sim.PlayerSpec{Name: "赛琳", Skin: "bear", Bot: true, Personality: 1, Pos: h.Pos.Add(sim.Vec{X: 70, Y: 10}),
				Weapons: []sim.WeaponState{{Kind: sim.WeaponStar, Level: 6}, {Kind: sim.WeaponLolly, Level: 3}}})
			clashed := false
			for range 600 {
				app.Advance(stepTime)
				for _, e := range g.run.view.Events() {
					if e.Kind == sim.EventClash && (e.Source == g.run.human || e.Other == g.run.human) {
						clashed = true
					}
				}
				if clashed {
					break
				}
			}
			if !clashed {
				t.Fatal("no clash in ten seconds")
			}
			app.Advance(3 * stepTime)
			shoot(t, app, g, dev, "clash")

			// The result after a fall.
			overwhelm(g)
			playToTheEnd(t, app, g)
			app.Advance(300 * time.Millisecond)
			shoot(t, app, g, dev, "result")
		})
	}
}
