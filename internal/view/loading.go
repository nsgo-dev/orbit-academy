package view

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io/fs"
	"log"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// loadState is how far an asset set has loaded.
type loadState uint8

const (
	// loadIdle is a set that has not started loading, or has been released.
	loadIdle loadState = iota
	loadPending
	loadReady
	loadFailed
)

// assetSet is images that load, stay and are released together. On the web every "asset:" image is fetched the first time it is drawn, so the game loads a set before it draws from it rather than show bodies, decorations and ground popping in. The images the platform loads are kept from its caches' eviction (Scope.KeepImage) while the set is loaded; the ground textures are read and decoded by the game itself (ground).
type assetSet struct {
	name string
	// lead load first, alone, and may fail without failing the set: the title's own images, so its art has the whole connection. images and grounds load after them, and the set is ready once every one has loaded; grounds are the areas whose ground textures the set holds.
	lead, images []core.ImageSource
	grounds      []int
	state        loadState
	// pending counts the files still loading in the current attempt; failed lists the required ones that did not load.
	pending int
	failed  []string
	// attempt numbers the attempts, so an answer from an earlier one, or one from before a release, is ignored.
	attempt int
	// done and total weigh the set's files loaded so far and all of them, in KiB (loadKiB), for the start button's progress.
	done, total int
	// readyAt is when the set came in, on the view clock.
	readyAt time.Duration
	// in is every file of the set, by its "asset:" URI, that has loaded, so another attempt loads only the rest; keeps release their pins.
	in    map[string]bool
	keeps []func()
	// loaded, when not nil, is told of each file that answers, whether it loaded; finished, when not nil, of the end of each attempt.
	loaded   func(src core.ImageSource, ok bool)
	finished func()
}

// uris returns the "asset:" URI of every file in the set, in the order they load.
func (s *assetSet) uris(gr *ground) []string {
	var out []string
	for _, src := range append(slices.Clone(s.lead), s.images...) {
		out = append(out, src.URI)
	}
	for _, a := range s.grounds {
		out = append(out, gr.asset[a].URI)
	}
	return out
}

// progress returns how much of the set has loaded, from 0 to 1.
func (s *assetSet) progress() float64 {
	if s.total == 0 {
		return 1
	}
	return min(1, float64(s.done)/float64(s.total))
}

// titleLoad follows the loading of the title's asset sets: shared, which the title waits for before its start button starts a run, and world, which it loads behind the title once shared is in. On the web the title fetches its own art first, then the rest of shared, about 2 MB, and keeps its start button showing their progress, disabled, until they are in, rather than opening a run of invisible students. A start pressed before world is in waits for it, the button showing its progress, and starts the run once it is.
type titleLoad struct {
	// shared holds what the title and every run draw: the title art, the students, the weapons, the pickups and the effects. world holds what a run's map draws: the monsters, the decorations, the landmarks and the ground textures.
	shared, world assetSet
	// waitWorld is whether a start was pressed before world was in, or before the hit flashes were baked: startWaited starts the run once they are.
	waitWorld bool
	// startedAt is when the first attempt began on the view clock. titleIn and bladeIn are whether the title art and the star blade's sprite have loaded, and titleAt and bladeAt when. They time the fades from the stand-ins to the art and the start button's highlight.
	startedAt        time.Duration
	titleIn, bladeIn bool
	titleAt, bladeAt time.Duration
	// styled is whether the start button draws its progress (styleStart).
	styled bool
	// portraitBaked and restStarted are whether the portrait's fade and what the title does not wait for have started (loadRest).
	portraitBaked, restStarted bool
}

// Loading fades: the title art and the blade sprites fade in over artFade from their stand-ins, and the start button glows for readyGlow once the shared asset set is in. What comes in within instantLoad of the title's first frame, as from a disk or a warm cache, shows at once without either.
const (
	artFade     = 600 * time.Millisecond
	readyGlow   = 900 * time.Millisecond
	instantLoad = 150 * time.Millisecond
)

// titleSmallFile is a 64x36 thumbnail of the title art, blurred, which the binary embeds: the title shows it under a navy veil from its first frame until the art itself has loaded.
const titleSmallFile = "resources/ui/title_small.jpg"

// titleSmallScale is how many times larger than the thumbnail loadTitleSmall makes the stand-in: stretched over a whole view, 64 pixels show the platform's bilinear filtering as a grid of soft squares, which a stand-in this size, upscaled and blurred once here, does not.
const titleSmallScale = 5

// loadTitleSmall decodes the embedded thumbnail of the title art and makes the stand-in from it: titleSmallScale times larger, upscaled bilinearly and blurred.
func loadTitleSmall(files fs.FS) (*image.RGBA, error) {
	data, err := fs.ReadFile(files, titleSmallFile)
	if err != nil {
		return nil, err
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", titleSmallFile, err)
	}
	b := img.Bounds()
	src := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*titleSmallScale, b.Dy()*titleSmallScale))
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	for y := range out.Rect.Dy() {
		fy := min(max((float64(y)+0.5)/titleSmallScale-0.5, 0), float64(sh-1))
		y0 := int(fy)
		y1, ty := min(y0+1, sh-1), fy-float64(y0)
		for x := range out.Rect.Dx() {
			fx := min(max((float64(x)+0.5)/titleSmallScale-0.5, 0), float64(sw-1))
			x0 := int(fx)
			x1, tx := min(x0+1, sw-1), fx-float64(x0)
			for c := range 3 {
				at := func(x, y int) float64 { return float64(src.Pix[y*src.Stride+4*x+c]) }
				top := at(x0, y0)*(1-tx) + at(x1, y0)*tx
				bottom := at(x0, y1)*(1-tx) + at(x1, y1)*tx
				out.Pix[y*out.Stride+4*x+c] = uint8(top*(1-ty) + bottom*ty + 0.5)
			}
			out.Pix[y*out.Stride+4*x+3] = 255
		}
	}
	// Two passes of a box blur each way come close to a Gaussian.
	for range 2 {
		boxBlur(out, titleSmallScale/2+1, true)
		boxBlur(out, titleSmallScale/2+1, false)
	}
	return out, nil
}

// boxBlur averages each colour of the opaque img over the 2r+1 pixels around it along a row, or a column when horizontal is false, the edge pixels repeated beyond the edge.
func boxBlur(img *image.RGBA, r int, horizontal bool) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	lines, length, step := h, w, 4
	if !horizontal {
		lines, length, step = w, h, img.Stride
	}
	line := make([]int, length)
	for l := range lines {
		base := l * img.Stride
		if !horizontal {
			base = 4 * l
		}
		for c := range 3 {
			for i := range length {
				line[i] = int(img.Pix[base+i*step+c])
			}
			sum := 0
			for i := -r; i <= r; i++ {
				sum += line[min(max(i, 0), length-1)]
			}
			for i := range length {
				img.Pix[base+i*step+c] = uint8((sum + r) / (2*r + 1))
				sum += line[min(i+r+1, length-1)] - line[max(i-r, 0)]
			}
		}
	}
}

// loadKiB is the size in KiB of each file an asset set loads, by its path under resources/, so the start button's progress follows the bytes: the platform reports only whether an image has loaded, and the files range from 2 KiB to 1.3 MiB. TestLoadWeightsMatchFiles checks them against the files.
var loadKiB = map[string]int{
	"ui/title.jpg":                         442,
	"sprites/fx/mote.png":                  2,
	"sprites/fx/spark.png":                 3,
	"sprites/fx/ring.png":                  14,
	"sprites/chars/hero.png":               250,
	"sprites/chars/bot_bear.png":           184,
	"sprites/chars/bot_bunny.png":          132,
	"sprites/chars/bot_cat.png":            143,
	"sprites/chars/bot_frog.png":           157,
	"sprites/monsters/bigblob.png":         1316,
	"sprites/monsters/blob.png":            527,
	"sprites/monsters/jelly.png":           687,
	"sprites/monsters/puff.png":            649,
	"sprites/monsters/shroom.png":          872,
	"sprites/weapons/bubble.png":           47,
	"sprites/weapons/lolly.png":            54,
	"sprites/weapons/star.png":             28,
	"sprites/weapons/yoyo.png":             56,
	"sprites/weapons/zap.png":              31,
	"sprites/weapons/comet.png":            36,
	"sprites/weapons/tide.png":             57,
	"sprites/weapons/vortex.png":           71,
	"sprites/weapons/meteor.png":           63,
	"sprites/weapons/tempest.png":          38,
	"sprites/pickups/box.png":              43,
	"sprites/pickups/candy.png":            26,
	"sprites/pickups/haste.png":            35,
	"sprites/pickups/heart.png":            34,
	"sprites/pickups/magnet.png":           33,
	"sprites/pickups/might.png":            28,
	"sprites/pickups/multi.png":            29,
	"sprites/pickups/vigor.png":            33,
	"sprites/pickups/swift.png":            33,
	"sprites/pickups/guard.png":            36,
	"sprites/pickups/regen.png":            24,
	"sprites/pickups/reach.png":            29,
	"sprites/landmarks/altar.png":          159,
	"sprites/landmarks/vault.png":          211,
	"sprites/landmarks/vault_open.png":     199,
	"sprites/decor/flowers_courtyard.png":  213,
	"sprites/decor/flowers_forest.png":     133,
	"sprites/decor/flowers_ruins.png":      135,
	"sprites/decor/mushroom_courtyard.png": 47,
	"sprites/decor/mushroom_forest.png":    196,
	"sprites/decor/mushroom_ruins.png":     98,
	"sprites/decor/puddle_courtyard.png":   198,
	"sprites/decor/puddle_forest.png":      142,
	"sprites/decor/puddle_ruins.png":       190,
	"sprites/decor/rock_courtyard.png":     217,
	"sprites/decor/rock_forest.png":        182,
	"sprites/decor/rock_ruins.png":         171,
	"sprites/decor/tree_courtyard.png":     184,
	"sprites/decor/tree_forest.png":        183,
	"sprites/decor/tree_ruins.png":         155,
	"ground/courtyard.jpg":                 42,
	"ground/forest.jpg":                    50,
	"ground/ruins.jpg":                     44,
}

// defaultLoadKiB weighs a file loadKiB does not list, about the size of a weapon or pickup.
const defaultLoadKiB = 48

// loadWeight returns the weight of the file at uri in the start button's progress.
func loadWeight(uri string) int {
	if kib, ok := loadKiB[strings.TrimPrefix(uri, "asset:")]; ok {
		return kib
	}
	return defaultLoadKiB
}

// sharedSet returns the asset set the title waits for: its own art and the glow of the logo's blades first, then what every run draws from its first frame, the weapons and their evolved forms first (the star blade is also the title logo's), the students, the pickups and the effects. The portraits load when the result screen first draws them.
func (a *art) sharedSet() assetSet {
	s := assetSet{name: "shared", lead: []core.ImageSource{a.title.src, a.mote.src}}
	add := func(src core.ImageSource) {
		if src.URI != "" && !slices.ContainsFunc(append(slices.Clone(s.lead), s.images...), func(o core.ImageSource) bool { return o.URI == src.URI }) {
			s.images = append(s.images, src)
		}
	}
	for _, w := range a.weapons {
		add(w.src)
	}
	// The evolved forms show from the first offer that leads to one, which may come early, and the other students may hold them.
	for _, w := range a.evolved {
		add(w.src)
	}
	for _, id := range slices.Sorted(maps.Keys(a.chars)) {
		add(a.chars[id].src)
	}
	for _, p := range a.pickups {
		add(p.src)
	}
	add(a.spark.src)
	add(a.ring.src)
	return s
}

// worldSet returns the asset set a run's map draws from: every monster's atlas, every decoration, the landmarks and the ground textures. The title loads it behind itself once the shared set is in.
func (a *art) worldSet() assetSet {
	s := assetSet{name: "world"}
	seen := map[string]bool{}
	add := func(src core.ImageSource) {
		if !seen[src.URI] {
			seen[src.URI] = true
			s.images = append(s.images, src)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(a.monsters)) {
		add(a.monsters[id].src)
	}
	for _, id := range slices.Sorted(maps.Keys(a.decor)) {
		for _, img := range a.decor[id] {
			add(img.src)
		}
	}
	for _, img := range [...]imageRef{a.altar, a.vault, a.vaultOpen} {
		add(img.src)
	}
	for i := range a.ground.asset {
		s.grounds = append(s.grounds, i)
	}
	return s
}

// loadSet starts an attempt at loading what of s has not loaded: the lead images alone first, then the others. Each image the platform loads is kept until the set is released; each ground texture is read and decoded. Once every file has answered the set is ready, or failed when a file other than a lead did not load, and s.finished is told.
func (g *orbitGame) loadSet(s *assetSet) {
	s.attempt++
	attempt := s.attempt
	if s.in == nil {
		s.in = map[string]bool{}
	}
	s.state, s.failed = loadPending, nil
	s.done, s.total = 0, 0
	for _, uri := range s.uris(g.art.ground) {
		s.total += loadWeight(uri)
		if s.in[uri] {
			s.done += loadWeight(uri)
		}
	}
	var lead, rest []core.ImageSource
	for _, src := range s.lead {
		if !s.in[src.URI] {
			lead = append(lead, src)
		}
	}
	for _, src := range s.images {
		if !s.in[src.URI] {
			rest = append(rest, src)
		}
	}
	for _, a := range s.grounds {
		if src := g.art.ground.asset[a]; !s.in[src.URI] {
			rest = append(rest, src)
		}
	}
	s.pending = len(rest)
	g.fillStart()
	// answer counts the file src in, or not; it returns false for an answer from an earlier attempt.
	answer := func(src core.ImageSource, ok bool) bool {
		if attempt != s.attempt {
			return false
		}
		s.done += loadWeight(src.URI)
		if ok {
			s.in[src.URI] = true
		}
		if s.loaded != nil {
			s.loaded(src, ok)
		}
		return true
	}
	finish := func() {
		s.state, s.readyAt = loadReady, g.clock
		if len(s.failed) > 0 {
			s.state = loadFailed
			log.Printf("orbitacademy: %d images of the %s asset set did not load: %s", len(s.failed), s.name, strings.Join(s.failed, ", "))
		}
		g.fillStart()
		if s.finished != nil {
			s.finished()
		}
	}
	loadRest := func() {
		if len(rest) == 0 {
			finish()
			return
		}
		for _, src := range rest {
			g.fetch(s, src, func(ok bool) {
				if !answer(src, ok) {
					return
				}
				if !ok {
					s.failed = append(s.failed, src.URI)
				}
				if s.pending--; s.pending == 0 {
					finish()
					return
				}
				g.fillStart()
			})
		}
	}
	g.cx.Run(func() {
		if len(lead) == 0 {
			loadRest()
			return
		}
		left := len(lead)
		for _, src := range lead {
			g.fetch(s, src, func(ok bool) {
				if !answer(src, ok) {
					return
				}
				if !ok {
					log.Printf("orbitacademy: the title image %s did not load", src.URI)
				}
				g.fillStart()
				if left--; left == 0 {
					loadRest()
				}
			})
		}
	})
}

// fetch loads one file of s and tells done, on the engine's goroutine, whether it loaded: a ground texture is read and decoded into the ground, and any other image is prefetched by the platform and kept while s is loaded.
func (g *orbitGame) fetch(s *assetSet, src core.ImageSource, done func(ok bool)) {
	attempt := s.attempt
	if a := g.art.ground.area(src.URI); a >= 0 {
		decodeAsset(g.cx, src.URI, checkGround, func(img *image.RGBA, err error) {
			if err != nil {
				log.Printf("orbitacademy: %s: %v", src.URI, err)
			} else if attempt == s.attempt {
				g.art.ground.loaded(a, img)
			}
			done(err == nil)
		})
		return
	}
	g.cx.PrefetchImage(src, func(ok bool) {
		if ok && attempt == s.attempt {
			s.keeps = append(s.keeps, g.cx.KeepImage(src))
		}
		done(ok)
	})
}

// releaseSet lets the platform evict s's images again, drops its ground textures and its atlases' silhouettes, and ignores the answers of an attempt under way: the set is idle until loaded again.
func (g *orbitGame) releaseSet(s *assetSet) {
	s.attempt++
	for _, release := range s.keeps {
		release()
	}
	for _, a := range s.grounds {
		g.art.ground.unload(a)
	}
	g.art.unbake(s.uris(g.art.ground))
	s.keeps, s.in, s.failed = nil, nil, nil
	s.state, s.pending, s.done = loadIdle, 0, 0
	g.fillStart()
}

// loadTitle starts loading the shared set, the title's own art first, and, once it is in, the world set behind the title.
func (g *orbitGame) loadTitle() {
	l := &g.load
	l.startedAt = g.clock
	l.shared = g.art.sharedSet()
	l.world = g.art.worldSet()
	blade := g.art.weapons[sim.WeaponStar].src.URI
	l.shared.loaded = func(src core.ImageSource, ok bool) {
		switch {
		case !ok:
		case src.URI == g.art.title.src.URI && !l.titleIn:
			l.titleIn, l.titleAt = true, g.clock
		case src.URI == blade && !l.bladeIn:
			l.bladeIn, l.bladeAt = true, g.clock
		}
	}
	l.shared.finished = func() {
		g.art.bake(g.cx, l.shared.in)
		if !l.portraitBaked {
			l.portraitBaked = true
			g.art.bakePortrait(g.cx)
		}
		switch {
		case l.shared.state == loadFailed:
			g.loadRest()
		case l.world.state == loadIdle:
			g.loadSet(&l.world)
		}
	}
	l.world.finished = func() {
		g.art.bake(g.cx, l.world.in)
		g.loadRest()
		if l.world.state != loadReady {
			l.waitWorld = false
		}
		g.fillStart()
		g.startWaited()
	}
	g.styleStart()
	g.loadSet(&l.shared)
}

// loadRest starts loading what the title does not wait for, the sound effects, once, after the first attempt at the world set has finished, or one at the shared set has failed, so it does not slow them.
func (g *orbitGame) loadRest() {
	if g.load.restStarted {
		return
	}
	g.load.restStarted = true
	g.sounds.loadEffects(g.cx)
}

// startSet returns the asset set the title's start button is waiting on, or nil when it starts a run: the shared set until it is in, then the world set after a start pressed before it was in or when it failed.
func (g *orbitGame) startSet() *assetSet {
	l := &g.load
	switch {
	case l.shared.state != loadReady:
		return &l.shared
	case l.world.state == loadFailed || l.waitWorld:
		return &l.world
	}
	return nil
}

// startLoading reports whether the start button shows a set's progress: it waits on one (startSet) that has not failed.
func (g *orbitGame) startLoading() bool {
	s := g.startSet()
	return s != nil && s.state != loadFailed
}

// progress returns how much of the set the start button waits on has loaded, from 0 to 1.
func (g *orbitGame) progress() float64 {
	if s := g.startSet(); s != nil {
		return s.progress()
	}
	return 1
}

// percent returns the progress as the whole percent the start button shows, which reaches 100 only once everything has loaded.
func (g *orbitGame) percent() int {
	p := int(g.progress() * 100)
	if g.startLoading() {
		p = min(p, 99)
	}
	return p
}

// fillStart shows the title's start button for the asset sets' state: disabled and reading the progress while the set it waits on loads, offering to try again when that failed.
func (g *orbitGame) fillStart() {
	b := button(g.ui.title, "start")
	s := g.startSet()
	switch {
	case s == nil:
		b.Text, b.Disabled = g.ui.t("title.start"), false
	case s.state == loadFailed:
		b.Text, b.Disabled = g.ui.t("title.retry"), false
	default:
		b.Text, b.Disabled = g.ui.t("title.loading", l10n.Param("percent", g.percent())), true
	}
}

// startFromTitle starts a run from the title once both asset sets are in and their hit flashes are baked. Before then it waits for them (startWaited), loading the world set again after a failure; after a failure of the shared set it loads that again; while the shared set loads it does nothing.
func (g *orbitGame) startFromTitle() {
	l := &g.load
	switch {
	case l.shared.state == loadFailed:
		g.loadSet(&l.shared)
	case l.shared.state != loadReady:
	case l.world.state == loadReady && g.art.baking == 0:
		g.startRun()
	default:
		l.waitWorld = true
		if l.world.state != loadPending && l.world.state != loadReady {
			g.loadSet(&l.world)
		}
		g.fillStart()
	}
}

// startWaited starts the run a start press is waiting for once the world set is in and every hit flash is baked, so the first hits of the run flash and no decoding competes with its first frames. A settings, language, leaderboard or name overlay opened over the waiting title ends the wait instead, and the button reads Start again: a run never starts under a menu the player opened.
func (g *orbitGame) startWaited() {
	l := &g.load
	switch {
	case !l.waitWorld:
		return
	case g.screen != screenTitle || g.settingsOpen || g.languageOpen || g.online.board.open || g.online.prompt.open:
		l.waitWorld = false
	case l.world.state != loadReady || g.art.baking > 0:
		return
	default:
		l.waitWorld = false
		g.startRun()
	}
	g.fillStart()
}

// fade returns how far the fade of something that came in at `at` has gone, from 0 to 1: 0 while it is not in, and 1 at once for what came in within instantLoad of the title's first frame.
func (g *orbitGame) fade(in bool, at, length time.Duration) float32 {
	switch {
	case !in:
		return 0
	case at-g.load.startedAt < instantLoad:
		return 1
	}
	return float32(min(1, max(0, float64(g.clock-at)/float64(length))))
}

// titleFade and bladeFade are how far the title art and the blade sprites have faded in over their stand-ins.
func (g *orbitGame) titleFade() float32 { return g.fade(g.load.titleIn, g.load.titleAt, artFade) }
func (g *orbitGame) bladeFade() float32 { return g.fade(g.load.bladeIn, g.load.bladeAt, artFade) }

// loadingVeil is the navy veil over the blurred stand-in of the title art: deep at the top, where the logo sits, and at the bottom, under the menu, lighter across the middle.
var loadingVeil = func() *image.RGBA {
	const h = 64
	img := image.NewRGBA(image.Rect(0, 0, 1, h))
	for y := range h {
		k := float64(y) / (h - 1)
		a := 0.38 + 0.32*math.Pow(2*math.Abs(k-0.45), 2)
		img.Pix[4*y], img.Pix[4*y+1], img.Pix[4*y+2], img.Pix[4*y+3] = uint8(0x0b*a+0.5), uint8(0x14*a+0.5), uint8(0x30*a+0.5), uint8(255*a+0.5)
	}
	return img
}()

// logoGlow is a soft round glow, white at its centre and clear at its edge, drawn tinted behind the logo while the art loads.
var logoGlow = func() *image.RGBA {
	const n = 64
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			dx, dy := (float64(x)+0.5)/n*2-1, (float64(y)+0.5)/n*2-1
			k := max(0, 1-math.Hypot(dx, dy))
			c := uint8(255*k*k + 0.5)
			i := y*img.Stride + 4*x
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c, c, c, c
		}
	}
	return img
}()

// drawTitleArt covers the view with the title art, keeping the hero on the right in sight. Until the art has loaded it shows the embedded thumbnail under a navy veil, and the art fades in over it.
func (g *orbitGame) drawTitleArt(d *core.Drawing, w, h float32) {
	art := g.art.title
	scale := max(w/art.w, h/art.h)
	iw, ih := art.w*scale, art.h*scale
	x, y := w-iw, (h-ih)/2
	a := g.titleFade()
	if a < 1 {
		d.DrawImageIn(core.ImageSource{Pixels: g.art.titleSmall}, x, y, iw, ih)
	}
	if a > 0 {
		d.Save()
		d.SetAlpha(a)
		d.DrawImageIn(art.src, x, y, iw, ih)
		d.Restore()
	}
	if a < 1 {
		d.Save()
		d.SetAlpha(1 - a)
		d.DrawImageIn(core.ImageSource{Pixels: loadingVeil}, 0, 0, w, h)
		d.Restore()
	}
}

// drawRuneRing draws the logo's ring as a magic circle while the title art loads, the circle under the hero's feet in the art: a gold rim and a cyan inner ring in perspective, with ticks and gold diamonds between them and a warm glow behind the name. turn is the circle's slow rotation, in radians.
func drawRuneRing(d *core.Drawing, cx, cy, rx, ry, turn, alpha float32) {
	d.Save()
	d.SetAlpha(alpha)
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(alpha * 0.5)
	d.DrawTintedImageIn(core.ImageSource{Pixels: logoGlow}, colorGoldDeep, cx-rx*0.9, cy-ry*1.9, rx*1.8, ry*3.8)
	d.SetComposite(core.CompositeSourceOver)
	d.SetAlpha(alpha)
	d.SetStrokeColor(colorGold.Faded(0.8)).SetLineWidth(1.6)
	d.BeginPath().Ellipse(cx, cy, rx*1.06, ry*1.06).Stroke()
	d.SetStrokeColor(colorGold.Faded(0.45)).SetLineWidth(1)
	d.BeginPath().Ellipse(cx, cy, rx*1.12, ry*1.12).Stroke()
	d.SetStrokeColor(colorCyan.Faded(0.6)).SetLineWidth(1.2)
	d.BeginPath().Ellipse(cx, cy, rx*0.9, ry*0.9).Stroke()
	// Ticks between the rings, every fourth one longer.
	const ticks = 48
	d.SetStrokeColor(colorGold.Faded(0.55)).SetLineWidth(1)
	d.BeginPath()
	for i := range ticks {
		a := float64(turn) + float64(i)*2*math.Pi/ticks
		c, s := float32(math.Cos(a)), float32(math.Sin(a))
		in := float32(0.95)
		if i%4 == 0 {
			in = 0.91
		}
		d.MoveTo(cx+rx*in*c, cy+ry*in*s).LineTo(cx+rx*1.03*c, cy+ry*1.03*s)
	}
	d.Stroke()
	// Gold diamonds on the rim at the eight points of the compass.
	d.SetFillColor(colorGold)
	for i := range 8 {
		a := float64(turn) + float64(i)*math.Pi/4
		x, y := cx+rx*1.06*float32(math.Cos(a)), cy+ry*1.06*float32(math.Sin(a))
		r := max(2.5, ry*0.07)
		d.BeginPath().MoveTo(x, y-r*1.6).LineTo(x+r, y).LineTo(x, y+r*1.6).LineTo(x-r, y).ClosePath().Fill()
	}
	d.Restore()
}

// drawCodeBlade draws a blade of the logo in shapes, for until its sprite has loaded: a cyan crystal blade with a gold star guard, centred at (x, y), about size points long, pointing along angle.
func drawCodeBlade(d *core.Drawing, x, y, size, angle float32) {
	d.Save()
	d.Translate(x, y)
	d.Rotate(angle)
	l := size * 0.62
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(0.5)
	d.DrawTintedImageIn(core.ImageSource{Pixels: logoGlow}, colorCyan, -l*0.9, -l*0.45, l*2.1, l*0.9)
	d.Restore()
	// The blade, from the guard to the tip, with a pale edge down its middle.
	d.SetFillColor(core.RGB(0x8fe9ff))
	d.BeginPath().MoveTo(l, 0).LineTo(-l*0.05, -l*0.15).LineTo(-l*0.3, -l*0.09).LineTo(-l*0.3, l*0.09).LineTo(-l*0.05, l*0.15).ClosePath().Fill()
	d.SetFillColor(core.RGBA(0xffffff, 0.85))
	d.BeginPath().MoveTo(l*0.92, 0).LineTo(-l*0.05, -l*0.05).LineTo(-l*0.28, 0).LineTo(-l*0.05, l*0.05).ClosePath().Fill()
	// The grip and the four-pointed gold guard.
	d.SetStrokeColor(colorGoldDeep).SetLineWidth(max(1.5, l*0.07)).SetLineCap(core.CapRound)
	d.BeginPath().MoveTo(-l*0.36, 0).LineTo(-l*0.62, 0).Stroke()
	gx, r := -l*0.34, l*0.2
	d.SetFillColor(colorGold)
	d.BeginPath().MoveTo(gx, -r).LineTo(gx+r*0.25, -r*0.25).LineTo(gx+r, 0).LineTo(gx+r*0.25, r*0.25).
		LineTo(gx, r).LineTo(gx-r*0.25, r*0.25).LineTo(gx-r, 0).LineTo(gx-r*0.25, -r*0.25).ClosePath().Fill()
	d.Restore()
}

// styleStart makes the title's start button draw the progress of the asset set it waits on (startSet), and glow for a moment when the shared set is in.
func (g *orbitGame) styleStart() {
	if g.load.styled {
		return
	}
	g.load.styled = true
	b := button(g.ui.title, "start")
	frame, textColor := b.FrameDrawer, b.TextColor
	b.FrameDrawer = func(d *core.Drawing, bounds core.Bounds, st gameui.WidgetState) {
		if g.startLoading() {
			g.drawStartProgress(d, bounds, b.CornerRadius)
			return
		}
		frame(d, bounds, st)
		if g.startSet() == nil {
			g.drawReadyGlow(d, bounds, b.CornerRadius)
		}
	}
	b.TextDrawer = func(d *core.Drawing, p gameui.TextDrawParams) {
		d.SetTextAlign(p.Align).SetTextBaseline(p.Baseline)
		if !g.startLoading() {
			d.SetFillColor(textColor).FillText(p.Text, p.X, p.Y, p.Font)
			return
		}
		// The text reads navy over the gold fill and gold over the track beyond it.
		x, y, w, h := float32(p.Bounds.Origin.X), float32(p.Bounds.Origin.Y), float32(p.Bounds.Size.Width), float32(p.Bounds.Size.Height)
		fw := w * float32(g.progress())
		d.Save()
		d.BeginPath().Rect(x, y, fw, h).Clip()
		d.SetFillColor(textColor).FillText(p.Text, p.X, p.Y, p.Font)
		d.Restore()
		d.Save()
		d.BeginPath().Rect(x+fw, y, w-fw, h).Clip()
		d.SetFillColor(colorGold).FillText(p.Text, p.X, p.Y, p.Font)
		d.Restore()
	}
}

// drawStartProgress draws the start button as a progress bar: a navy track with a gold edge, filled with gold from the left as far as the images have loaded.
func (g *orbitGame) drawStartProgress(d *core.Drawing, b core.Bounds, radius float32) {
	x, y, w, h := float32(b.Origin.X), float32(b.Origin.Y), float32(b.Size.Width), float32(b.Size.Height)
	if w <= 0 || h <= 0 {
		return
	}
	r := min(radius, w/2, h/2)
	drawPanel(d, b, colorNavyPanel, r)
	fw := w * float32(g.progress())
	if fw <= 0 {
		return
	}
	d.Save()
	d.BeginPath().RoundRect(x, y, w, h, r).Clip()
	d.SetFillColor(core.RGB(0xf2c14e)).FillRect(x, y, fw, h)
	// A lighter band along the top gives the fill some depth, and a bright edge marks where it has reached.
	d.SetFillColor(colorGold.Faded(0.55)).FillRect(x, y, fw, h*0.42)
	if fw < w {
		d.SetFillColor(core.RGBA(0xffffff, 0.75)).FillRect(x+fw-1.5, y, 1.5, h)
	}
	d.Restore()
}

// drawReadyGlow lights the start button up for a moment once the shared asset set is in: a gold halo that fades, and, unless motion is reduced, a sheen sweeping across it.
func (g *orbitGame) drawReadyGlow(d *core.Drawing, b core.Bounds, radius float32) {
	readyAt := g.load.shared.readyAt
	if readyAt-g.load.startedAt < instantLoad {
		return
	}
	t := float32(g.clock-readyAt) / float32(readyGlow)
	if t < 0 || t >= 1 {
		return
	}
	x, y, w, h := float32(b.Origin.X), float32(b.Origin.Y), float32(b.Size.Width), float32(b.Size.Height)
	r := min(radius, w/2, h/2)
	d.Save()
	d.SetStrokeColor(colorGold.Faded(0.9 * (1 - t))).SetLineWidth(3)
	d.BeginPath().RoundRect(x-3, y-3, w+6, h+6, r+3).Stroke()
	if !g.reduceMotion() {
		d.BeginPath().RoundRect(x, y, w, h, r).Clip()
		sx := x - w*0.3 + (w*1.6)*t
		d.SetFillColor(core.RGBA(0xffffff, 0.6*(1-t)))
		d.BeginPath().MoveTo(sx, y).LineTo(sx+h*0.5, y).LineTo(sx+h*0.1, y+h).LineTo(sx-h*0.4, y+h).ClosePath().Fill()
	}
	d.Restore()
}

// startNode names the start button for screen readers as a progress bar while the asset set it waits on loads.
func (g *orbitGame) startNode(d *core.Drawing) {
	if !g.startLoading() {
		return
	}
	for i := range d.Nodes {
		n := &d.Nodes[i]
		if n.ID != "start" {
			continue
		}
		p := g.percent()
		n.Role, n.Label, n.Busy, n.Disabled = core.RoleProgressBar, g.ui.t("title.loadingName"), true, true
		n.Value, n.Min, n.Max, n.ValueText = float32(p), 0, 100, fmt.Sprintf("%d%%", p)
	}
}
