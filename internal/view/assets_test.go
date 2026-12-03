package view

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// decodeResource decodes the image at uri, an "asset:" URI, from the project's resources/ into RGBA pixels.
func decodeResource(files fs.FS, uri string) (*image.RGBA, error) {
	data, err := fs.ReadFile(files, "resources/"+strings.TrimPrefix(uri, "asset:"))
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", uri, err)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return rgba, nil
}

// loadGround makes the ground for a world whose tiers lie tierDistance apart, with every area's texture decoded from files, as the world's asset set leaves it.
func loadGround(files fs.FS, tierDistance float64) (*ground, error) {
	d := sim.DefaultData()
	d.World.TierDistance = tierDistance
	gr := newGround(d)
	for a, src := range gr.asset {
		img, err := decodeResource(files, src.URI)
		if err != nil {
			return nil, err
		}
		if img, err = checkGround(img); err != nil {
			return nil, err
		}
		gr.loaded(a, img)
	}
	return gr, nil
}

// artImages returns the "asset:" URI of every image in a, found by walking its fields, so an image added to the art is found without listing it here.
func artImages(a *art) map[string]bool {
	out := map[string]bool{}
	srcType := reflect.TypeFor[core.ImageSource]()
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.Type() == srcType {
				if uri := v.FieldByName("URI").String(); strings.HasPrefix(uri, "asset:") {
					out[uri] = true
				}
				return
			}
			for i := range v.NumField() {
				walk(v.Field(i))
			}
		case reflect.Array, reflect.Slice:
			for i := range v.Len() {
				walk(v.Index(i))
			}
		case reflect.Map:
			for it := v.MapRange(); it.Next(); {
				walk(it.Value())
			}
		}
	}
	walk(reflect.ValueOf(a))
	return out
}

// TestEveryImageBelongsToOneSet checks that every image the art can draw belongs to exactly one asset set, but the portraits, which load when the result screen first draws them: an image in no set pops in the first time it is drawn on the web.
func TestEveryImageBelongsToOneSet(t *testing.T) {
	_, g := startGame(t, phone)
	lazy := map[string]bool{}
	for _, img := range g.art.portraits {
		lazy[img.src.URI] = true
	}
	in := map[string][]string{}
	for _, s := range []*assetSet{&g.load.shared, &g.load.world} {
		for _, uri := range s.uris(g.art.ground) {
			in[uri] = append(in[uri], s.name)
		}
	}
	images := artImages(g.art)
	for _, want := range []string{g.art.ground.asset[0].URI, g.art.decor["tree"][2].src.URI, g.art.monsters["blob"].src.URI, g.art.weapons[sim.WeaponStar].src.URI} {
		if !images[want] {
			t.Fatalf("the art's images do not include %s", want)
		}
	}
	for uri := range images {
		switch sets := in[uri]; {
		case lazy[uri] && len(sets) > 0:
			t.Errorf("the portrait %s is in the %v set; portraits load lazily", uri, sets)
		case lazy[uri]:
		case len(sets) != 1:
			t.Errorf("%s is in the sets %v, want exactly one", uri, sets)
		}
	}
	for uri, sets := range in {
		if !images[uri] {
			t.Errorf("the %v set loads %s, which the art does not draw", sets, uri)
		}
	}
	for _, src := range g.load.world.images {
		if strings.HasPrefix(src.URI, "asset:sprites/chars/") || strings.HasPrefix(src.URI, "asset:sprites/weapons/") {
			t.Errorf("the world set holds %s, which the title and every run draw", src.URI)
		}
	}
}

// TestLoadWeightsMatchFiles checks that loadKiB lists every file of every asset set within a quarter of its size.
func TestLoadWeightsMatchFiles(t *testing.T) {
	files := projectFS(t)
	_, g := startGame(t, desktopDev)
	for _, s := range []*assetSet{&g.load.shared, &g.load.world} {
		total := 0
		for _, uri := range s.uris(g.art.ground) {
			p := strings.TrimPrefix(uri, "asset:")
			info, err := fs.Stat(files, "resources/"+p)
			if err != nil {
				t.Error(err)
				continue
			}
			total += int(info.Size())
			kib, ok := loadKiB[p]
			want := int((info.Size() + 512) / 1024)
			switch {
			case !ok:
				t.Errorf("loadKiB does not list %s, %d KiB", p, want)
			case kib < want*3/4 || kib > want*5/4:
				t.Errorf("loadKiB lists %s at %d KiB; the file is %d KiB", p, kib, want)
			}
		}
		t.Logf("the %s set: %d files, %d KiB", s.name, len(s.uris(g.art.ground)), (total+512)/1024)
	}
}

// TestGroundAveragesMatchFiles checks each area's average colour, which its ground shows until the texture has loaded, against the texture.
func TestGroundAveragesMatchFiles(t *testing.T) {
	files := projectFS(t)
	gr := newGround(sim.DefaultData())
	for a, src := range gr.asset {
		img, err := decodeResource(files, src.URI)
		if err != nil {
			t.Fatal(err)
		}
		var sum [3]int
		for i := 0; i < len(img.Pix); i += 4 {
			for c := range 3 {
				sum[c] += int(img.Pix[i+c])
			}
		}
		n := len(img.Pix) / 4
		want := uint32(0)
		for c := range 3 {
			want = want<<8 | uint32((sum[c]+n/2)/n)
		}
		got := groundAverage[a]
		for shift := 0; shift < 24; shift += 8 {
			if d := int(got>>shift&0xff) - int(want>>shift&0xff); d < -2 || d > 2 {
				t.Errorf("groundAverage lists %s as %#06x; its average is %#06x", areas[a], got, want)
				break
			}
		}
		if px := gr.src[a].Pixels; px == nil || px.Pix[0] != uint8(got>>16) || px.Pix[1] != uint8(got>>8) || px.Pix[2] != uint8(got) {
			t.Errorf("before its texture loads the %s ground does not draw its average colour", areas[a])
		}
	}
}

// TestGroundWaitsForItsTextures checks that a ground whose textures have not loaded draws every tile in its area's colour and bakes no border tile, and bakes them once they have.
func TestGroundWaitsForItsTextures(t *testing.T) {
	files := projectFS(t)
	d := sim.DefaultData()
	gr := newGround(d)
	if gr.edges[0] != float64(d.AreaStart(1))*d.World.TierDistance || gr.edges[1] != float64(d.AreaStart(2))*d.World.TierDistance {
		t.Fatalf("the area borders lie at %v", gr.edges)
	}
	tx := int(gr.edges[0]) / groundTile
	gr.begin(0)
	base, blend, _ := gr.tile(tx, 0)
	if base.Pixels != gr.src[0].Pixels && base.Pixels != gr.src[1].Pixels || blend.Pixels != nil || gr.bakes != 0 {
		t.Fatalf("before the textures load a border tile draws %p over %p and %d tiles were baked", blend.Pixels, base.Pixels, gr.bakes)
	}
	for a, src := range gr.asset {
		img, err := decodeResource(files, src.URI)
		if err != nil {
			t.Fatal(err)
		}
		gr.loaded(a, img)
	}
	gr.begin(1)
	gr.tile(tx, 0)
	if gr.bakes != 1 {
		t.Fatalf("once the textures load the border tile is baked %d times", gr.bakes)
	}
	gr.unload(1)
	if gr.tex[1] != nil || len(gr.blends) != 0 {
		t.Fatal("unloading the forest keeps its texture or the border tiles baked from it")
	}
}

// TestStartWaitsForTheWorld presses start before the world set is in: the run waits for it with the start button showing its progress, and starts once it is in. A world that failed offers to try again.
func TestStartWaitsForTheWorld(t *testing.T) {
	files := projectFS(t)
	app, g := startGame(t, desktopDev, func(a *nsgotest.App) {
		imagesLoad(t, files)(a)
		delete(a.ImageSizes, "asset:sprites/monsters/blob.png")
	})
	start := button(g.ui.title, "start")
	if g.load.shared.state != loadReady || g.load.world.state != loadFailed {
		t.Fatalf("without a monster atlas the shared set is %v and the world %v", g.load.shared.state, g.load.world.state)
	}
	if start.Text != g.ui.t("title.retry") || start.Disabled {
		t.Fatalf("with the world set failed the start button reads %q, disabled %v", start.Text, start.Disabled)
	}
	if len(g.load.world.failed) != 1 {
		t.Errorf("the world set lists %v as failed", g.load.world.failed)
	}
	for _, src := range g.load.shared.images {
		if !app.KeptImage(src) {
			t.Errorf("the shared set's %s is not kept", src.URI)
		}
	}
	if g.art.monsters["jelly"].white.Pixels == nil || g.art.chars["hero"].white.Pixels == nil || g.art.monsters["blob"].white.Pixels != nil {
		t.Error("the hit flashes are not baked for the atlases that loaded, and only those")
	}

	// Trying again with the atlas there, the button shows the world's progress, the files already in counted, and the run starts once it is in.
	imagesLoad(t, files)(app)
	var text, want string
	var disabled, waiting bool
	app.Post(func() {
		g.startFromTitle()
		text, disabled, waiting = start.Text, start.Disabled, g.load.waitWorld
		want = g.ui.t("title.loading", l10n.Param("percent", g.percent()))
	})
	app.Settle()
	if text != want || !disabled || !waiting || g.load.world.done == 0 {
		t.Errorf("while the world loads again the start button reads %q (want %q), disabled %v, waiting %v, from %d KiB", text, want, disabled, waiting, g.load.world.done)
	}
	waitBaked(t, app, g)
	app.Advance(stepTime)
	if g.load.world.state != loadReady || g.run == nil || g.screen != screenPlay {
		t.Fatalf("once the world came in the world set is %v and the run did not start", g.load.world.state)
	}
	if g.art.monsters["blob"].white.Pixels == nil {
		t.Error("the atlas that came in late has no hit flash")
	}
	for _, src := range g.load.world.images {
		if !app.KeptImage(src) {
			t.Errorf("the world set's %s is not kept", src.URI)
		}
	}
	for a := range areas {
		if g.art.ground.tex[a] == nil {
			t.Errorf("the %s ground texture has not loaded", areas[a])
		}
	}

	// Releasing the world lets its images go and leaves its ground and monsters as they were before it loaded.
	app.Post(func() { g.releaseSet(&g.load.world) })
	app.Settle()
	for _, src := range g.load.world.images {
		if app.KeptImage(src) {
			t.Errorf("the released world set still keeps %s", src.URI)
		}
	}
	if g.load.world.state != loadIdle || g.art.ground.tex[0] != nil || g.art.monsters["blob"].white.Pixels != nil || g.art.chars["hero"].white.Pixels == nil {
		t.Error("releasing the world set keeps its ground or silhouettes, or drops the shared set's")
	}
}

// TestWaitedStartNeedsAnIdleTitle checks the run a start press waits for: it waits for the hit flashes to bake as well as for the world set, and a menu opened over the waiting title ends the wait rather than letting the run start under it.
func TestWaitedStartNeedsAnIdleTitle(t *testing.T) {
	app, g := startGame(t, desktopDev, imagesLoad(t, projectFS(t)))
	waitBaked(t, app, g)
	start := button(g.ui.title, "start")
	// state reads, on the app's graph, whether the start waits, the button's text and whether it is disabled.
	state := func(f func()) (waiting bool, text string, disabled bool) {
		app.Post(func() {
			if f != nil {
				f()
			}
			waiting, text, disabled = g.load.waitWorld, start.Text, start.Disabled
		})
		app.Settle()
		return
	}
	// A bake still running stands in for the world's atlases being baked as the set comes in.
	if waiting, text, disabled := state(func() { g.art.baking++; g.startFromTitle() }); !waiting || !disabled || text == g.ui.t("title.start") {
		t.Fatalf("a start pressed while the hit flashes bake: waiting %v, the button reads %q, disabled %v", waiting, text, disabled)
	}
	app.Advance(4 * stepTime)
	if g.run != nil || g.screen != screenTitle {
		t.Fatal("the run started before the hit flashes were baked")
	}
	state(func() { g.art.baking-- })
	app.Advance(stepTime)
	if g.run == nil || g.screen != screenPlay || g.load.waitWorld {
		t.Fatal("the run did not start once the hit flashes were baked")
	}

	for _, menu := range []struct {
		name string
		open func()
	}{
		{"settings", g.openSettings},
		{"leaderboard", g.openBoard},
		{"name prompt", func() { g.online.prompt.open = true }},
	} {
		state(func() {
			g.online.prompt.open = false
			g.showTitle()
			g.art.baking++
			g.startFromTitle()
			menu.open()
		})
		app.Advance(stepTime)
		state(func() { g.art.baking-- })
		app.Advance(4 * stepTime)
		waiting, text, disabled := state(nil)
		if g.screen != screenTitle || waiting || text != g.ui.t("title.start") || disabled {
			t.Errorf("with the %s opened over a waiting title the screen is %v, waiting %v, and the button reads %q, disabled %v", menu.name, g.screen, waiting, text, disabled)
		}
	}
}
