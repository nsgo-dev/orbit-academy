package view

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io/fs"
	"log"
	"math"
	"strings"
	"time"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// loadState is how far the images a run cannot start without have loaded.
type loadState uint8

const (
	loadPending loadState = iota
	loadReady
	loadFailed
)

// coreLoad follows the loading of the title art and of the core images: every student's and monster's atlas, the weapons, their evolved forms and the pickups, which a run draws from its first frame. On the web every "asset:" image is fetched the first time it is drawn, about 6 MB for these, so the title fetches its own art first, then the core images, and keeps its start button showing their progress, disabled, until they are in, rather than opening a run of invisible bodies.
type coreLoad struct {
	state loadState
	// pending counts the core images still loading in the current attempt; failed lists the ones that did not load.
	pending int
	failed  []string
	// attempt numbers the attempts, so an answer from an earlier one is ignored.
	attempt int
	// done and total weigh the images answered so far in this attempt and all of them, in KiB (loadKiB), for the start button's progress.
	done, total int
	// startedAt is when the first attempt began on the view clock. titleIn and bladeIn are whether the title art and the star blade's sprite have loaded, and titleAt and bladeAt when; readyAt is when the core images came in. They time the fades from the stand-ins to the art and the start button's highlight.
	startedAt        time.Duration
	titleIn, bladeIn bool
	titleAt, bladeAt time.Duration
	readyAt          time.Duration
	// styled is whether the start button draws its progress (styleStart).
	styled bool
	// restStarted is whether what the title does not wait for has started loading (loadRest).
	restStarted bool
}

// Loading fades: the title art and the blade sprites fade in over artFade from their stand-ins, and the start button glows for readyGlow once the core images are in. What comes in within instantLoad of the title's first frame, as from a disk or a warm cache, shows at once without either.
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

// loadKiB is the size in KiB of each image the title loads, by its path under resources/, so the start button's progress follows the bytes: the platform reports only whether an image has loaded, and the core images range from 2 KiB to 1.3 MiB. TestLoadWeightsMatchFiles checks them against the files.
var loadKiB = map[string]int{
	"ui/title.jpg":                 442,
	"sprites/fx/mote.png":          2,
	"sprites/chars/hero.png":       250,
	"sprites/chars/bot_bear.png":   184,
	"sprites/chars/bot_bunny.png":  132,
	"sprites/chars/bot_cat.png":    143,
	"sprites/chars/bot_frog.png":   157,
	"sprites/monsters/bigblob.png": 1316,
	"sprites/monsters/blob.png":    527,
	"sprites/monsters/jelly.png":   687,
	"sprites/monsters/puff.png":    649,
	"sprites/monsters/shroom.png":  872,
	"sprites/weapons/bubble.png":   47,
	"sprites/weapons/lolly.png":    54,
	"sprites/weapons/star.png":     28,
	"sprites/weapons/yoyo.png":     56,
	"sprites/weapons/zap.png":      31,
	"sprites/weapons/comet.png":    36,
	"sprites/weapons/tide.png":     57,
	"sprites/weapons/vortex.png":   71,
	"sprites/weapons/meteor.png":   63,
	"sprites/weapons/tempest.png":  38,
	"sprites/pickups/box.png":      43,
	"sprites/pickups/candy.png":    26,
	"sprites/pickups/haste.png":    35,
	"sprites/pickups/heart.png":    34,
	"sprites/pickups/magnet.png":   33,
	"sprites/pickups/might.png":    28,
	"sprites/pickups/multi.png":    29,
	"sprites/pickups/vigor.png":    33,
	"sprites/pickups/swift.png":    33,
	"sprites/pickups/guard.png":    36,
	"sprites/pickups/regen.png":    24,
	"sprites/pickups/reach.png":    29,
}

// defaultLoadKiB weighs an image loadKiB does not list, about the size of a weapon or pickup.
const defaultLoadKiB = 48

// loadWeight returns the weight of src in the start button's progress.
func loadWeight(src core.ImageSource) int {
	if kib, ok := loadKiB[strings.TrimPrefix(src.URI, "asset:")]; ok {
		return kib
	}
	return defaultLoadKiB
}

// titleImages returns the images the title draws itself, which load before the core images: its art and the glow of the logo's blades.
func (a *art) titleImages() []core.ImageSource {
	return []core.ImageSource{a.title.src, a.mote.src}
}

// coreImages returns the images a run draws from its first frame, each once, the weapons and their evolved forms first: the star blade is also the title logo's.
func (a *art) coreImages() []core.ImageSource {
	var out []core.ImageSource
	seen := map[string]bool{}
	add := func(src core.ImageSource) {
		if src.URI != "" && !seen[src.URI] {
			seen[src.URI] = true
			out = append(out, src)
		}
	}
	for _, w := range a.weapons {
		add(w.src)
	}
	// The evolved forms show from the first offer that leads to one, which may come early, and the other students may hold them.
	for _, w := range a.evolved {
		add(w.src)
	}
	for _, set := range [...]map[string]*animated{a.chars, a.monsters} {
		for _, an := range set {
			add(an.src)
		}
	}
	for _, p := range a.pickups {
		add(p.src)
	}
	return out
}

// loadCore loads the title art, unless it is already in, then the core images, and shows the start button's progress until they are in; then it starts loading the rest (loadRest). A failed core image is logged and leaves the start button offering to try again; a title art that fails is logged and leaves its stand-in.
func (g *orbitGame) loadCore() {
	g.core.attempt++
	attempt := g.core.attempt
	if attempt == 1 {
		g.core.startedAt = g.clock
	}
	g.styleStart()
	var first []core.ImageSource
	if !g.core.titleIn {
		first = g.art.titleImages()
	}
	images := g.art.coreImages()
	g.core.state, g.core.pending, g.core.failed = loadPending, len(images), nil
	g.core.done, g.core.total = 0, 0
	for _, src := range append(first, images...) {
		g.core.total += loadWeight(src)
	}
	g.fillStart()
	blade := g.art.weapons[sim.WeaponStar].src.URI
	loadImages := func() {
		for _, src := range images {
			g.cx.PrefetchImage(src, func(ok bool) {
				if attempt != g.core.attempt {
					return
				}
				g.core.done += loadWeight(src)
				g.core.pending--
				if !ok {
					g.core.failed = append(g.core.failed, src.URI)
				} else if src.URI == blade && !g.core.bladeIn {
					g.core.bladeIn, g.core.bladeAt = true, g.clock
				}
				if g.core.pending == 0 {
					g.core.state = loadReady
					g.core.readyAt = g.clock
					if len(g.core.failed) > 0 {
						g.core.state = loadFailed
						log.Printf("orbitacademy: %d core images did not load: %s", len(g.core.failed), strings.Join(g.core.failed, ", "))
					}
					g.loadRest()
				}
				g.fillStart()
			})
		}
	}
	g.cx.Run(func() {
		if len(first) == 0 {
			loadImages()
			return
		}
		// The title's own images load alone first, so the art has the whole connection; the core images follow once they have answered.
		left := len(first)
		for _, src := range first {
			g.cx.PrefetchImage(src, func(ok bool) {
				if attempt != g.core.attempt {
					return
				}
				g.core.done += loadWeight(src)
				switch {
				case !ok:
					log.Printf("orbitacademy: the title image %s did not load", src.URI)
				case src.URI == g.art.title.src.URI:
					g.core.titleIn, g.core.titleAt = true, g.clock
				}
				g.fillStart()
				if left--; left == 0 {
					loadImages()
				}
			})
		}
	})
}

// loadRest starts loading what the title does not wait for, once the first attempt at the core images has finished, so it does not slow them: the sound effects, and the atlases and the portrait bake reads, which the platform's cache then mostly has.
func (g *orbitGame) loadRest() {
	if g.core.restStarted {
		return
	}
	g.core.restStarted = true
	g.art.bake(g.cx)
	g.sounds.loadEffects(g.cx)
}

// progress returns how much of the current attempt has loaded, from 0 to 1.
func (g *orbitGame) progress() float64 {
	if g.core.total == 0 {
		return 1
	}
	return min(1, float64(g.core.done)/float64(g.core.total))
}

// percent returns the progress as the whole percent the start button shows, which reaches 100 only once everything has loaded.
func (g *orbitGame) percent() int {
	p := int(g.progress() * 100)
	if g.core.state == loadPending {
		p = min(p, 99)
	}
	return p
}

// fillStart shows the title's start button for the core images' state: disabled and reading the progress while they load, offering to try again when they failed.
func (g *orbitGame) fillStart() {
	b := button(g.ui.title, "start")
	switch g.core.state {
	case loadPending:
		b.Text, b.Disabled = g.ui.t("title.loading", l10n.Param("percent", g.percent())), true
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

// fade returns how far the fade of something that came in at `at` has gone, from 0 to 1: 0 while it is not in, and 1 at once for what came in within instantLoad of the title's first frame.
func (g *orbitGame) fade(in bool, at, length time.Duration) float32 {
	switch {
	case !in:
		return 0
	case at-g.core.startedAt < instantLoad:
		return 1
	}
	return float32(min(1, max(0, float64(g.clock-at)/float64(length))))
}

// titleFade and bladeFade are how far the title art and the blade sprites have faded in over their stand-ins.
func (g *orbitGame) titleFade() float32 { return g.fade(g.core.titleIn, g.core.titleAt, artFade) }
func (g *orbitGame) bladeFade() float32 { return g.fade(g.core.bladeIn, g.core.bladeAt, artFade) }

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

// styleStart makes the title's start button draw the loading's progress while the core images load, and glow for a moment when they are in.
func (g *orbitGame) styleStart() {
	if g.core.styled {
		return
	}
	g.core.styled = true
	b := button(g.ui.title, "start")
	frame, textColor := b.FrameDrawer, b.TextColor
	b.FrameDrawer = func(d *core.Drawing, bounds core.Bounds, st gameui.WidgetState) {
		if g.core.state == loadPending {
			g.drawStartProgress(d, bounds, b.CornerRadius)
			return
		}
		frame(d, bounds, st)
		if g.core.state == loadReady {
			g.drawReadyGlow(d, bounds, b.CornerRadius)
		}
	}
	b.TextDrawer = func(d *core.Drawing, p gameui.TextDrawParams) {
		d.SetTextAlign(p.Align).SetTextBaseline(p.Baseline)
		if g.core.state != loadPending {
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

// drawReadyGlow lights the start button up for a moment once the core images are in: a gold halo that fades, and, unless motion is reduced, a sheen sweeping across it.
func (g *orbitGame) drawReadyGlow(d *core.Drawing, b core.Bounds, radius float32) {
	if g.core.readyAt-g.core.startedAt < instantLoad {
		return
	}
	t := float32(g.clock-g.core.readyAt) / float32(readyGlow)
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

// startNode names the start button for screen readers as a progress bar while the core images load.
func (g *orbitGame) startNode(d *core.Drawing) {
	if g.core.state != loadPending {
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
