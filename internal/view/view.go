package view

import (
	"image"
	"math"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// colorScrim dims the world under a menu.
var colorScrim = core.RGBA(0x070b1a, 0.5)

// titleShade is a navy shade fading out to the right, stretched over the left of the title's key art.
var titleShade = func() *image.RGBA {
	const w = 128
	img := image.NewRGBA(image.Rect(0, 0, w, 1))
	for x := range w {
		k := 1 - float64(x)/(w-1)
		a := 0.5 * k * k
		img.Pix[4*x], img.Pix[4*x+1], img.Pix[4*x+2], img.Pix[4*x+3] = uint8(0x0b*a+0.5), uint8(0x14*a+0.5), uint8(0x30*a+0.5), uint8(255*a+0.5)
	}
	return img
}()

// view is the game's view tree: one full-screen canvas that hears touches, the mouse and keys.
func (g *orbitGame) view() core.Node {
	gameView := core.View{
		TestID: "game-view",
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Background: colorNavy},
		// The view is no Tab stop: keys and controllers play through the actions.
		NoFocus: true,
		OnLayout: func(b core.Bounds) {
			g.setSize(b.Size)
		},
		OnPress:      g.onPress,
		OnMouseDown:  g.onMouseDown,
		OnMouseUp:    func(ev core.MouseButtonEvent) { g.mouse.walking = g.mouse.walking && ev.Button != core.MouseButtonLeft },
		OnMouseMove:  g.onMouseMove,
		OnMouseLeave: func(core.MouseEvent) { g.mouse.inside, g.mouse.walking = false, false },
		Children: []core.Node{
			core.Canvas{
				TestID: "game-canvas",
				Label:  g.project.Title(),
				Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)},
				Draw: func(d *core.Drawing, size core.Size) {
					_ = g.frame.Get()
					g.draw(d, size)
				},
			},
		},
	}
	g.actions.Attach(&gameView)
	g.touch.Attach(&gameView)
	return gameView
}

// onPress presses a button of the menu on show, or of the HUD; on a phone a press on the leaderboard opens or closes it.
func (g *orbitGame) onPress(ev core.PressEvent) {
	if ev.Keyboard {
		return
	}
	if m := g.activeMenu(); m != nil {
		if m.Root.OnPress(ev) {
			m.Root.ClearFocus()
		}
		return
	}
	if g.screen != screenPlay {
		return
	}
	if g.ui.hud.Root.OnPress(ev) {
		g.ui.hud.Root.ClearFocus()
		return
	}
	if g.class == gameui.DevicePhone {
		if b := g.ui.hud.Widget("board_phone"); b != nil && b.Bounds().Contains(ev.Position) {
			g.boardExpanded = !g.boardExpanded
			g.syncHUD()
		}
	}
}

// onMouseDown starts walking toward the cursor while the left button is held over the world.
func (g *orbitGame) onMouseDown(ev core.MouseButtonEvent) {
	g.mouse.pos = ev.Position
	if ev.Button != core.MouseButtonLeft || g.screen != screenPlay || g.activeMenu() != nil {
		return
	}
	if g.ui.hud.Root.HitTest(ev.Position) != nil {
		return
	}
	if g.class == gameui.DevicePhone {
		if b := g.ui.hud.Widget("board_phone"); b != nil && b.Bounds().Contains(ev.Position) {
			return
		}
	}
	g.mouse.walking = true
}

// onMouseMove follows the cursor for walking, hover highlights and tooltips.
func (g *orbitGame) onMouseMove(ev core.MouseEvent) {
	g.mouse.pos, g.mouse.inside = ev.Position, true
	if ev.PressedButton != core.MouseButtonLeft {
		g.mouse.walking = false
	}
	if m := g.activeMenu(); m != nil {
		m.Root.OnPointerMove(ev.Position)
	} else if g.screen == screenPlay {
		g.ui.hud.Root.OnPointerMove(ev.Position)
	}
}

// draw paints the frame into a view of size: the title, or the world with its HUD, and the menu on show.
func (g *orbitGame) draw(d *core.Drawing, size core.Size) {
	g.setSize(size)
	safe := g.cx.Env().SafeArea()
	bounds := core.Bounds{Size: size}
	g.touch.Resize(size, safe)
	if g.screen == screenTitle {
		g.drawTitle(d, size, safe)
	} else if g.run != nil {
		g.drawPlay(d, size, safe)
	}
	var m *gameui.BuiltScreen
	switch {
	case g.settingsOpen:
		m = g.ui.settings
	case g.screen == screenResult:
		m = g.ui.result
	case g.screen == screenPlay && g.paused:
		m = g.ui.pause
	}
	if m != nil {
		d.SetFillColor(colorScrim).FillRect(0, 0, float32(size.Width), float32(size.Height))
		m.SetSafeArea(safe)
		m.Draw(d, bounds)
		if m == g.ui.result {
			g.drawResultPortrait(d)
		}
		screenNodes(d, m)
	}
}

// drawResultPortrait draws the hero's portrait, faded at its cut edges, leaning in from the result panel's left edge.
func (g *orbitGame) drawResultPortrait(d *core.Drawing) {
	panel := g.ui.result.Widget("result_panel")
	if panel == nil || g.art.portraitFaded.Pixels == nil {
		return
	}
	b := panel.Bounds()
	x, y, h := float32(b.Origin.X), float32(b.Origin.Y), float32(b.Size.Height)
	size := min(h*0.9, 150, x-float32(g.cx.Env().SafeArea().Left))
	if size < 48 {
		return
	}
	// The portrait stands on the panel's bottom edge and just touches its frame, short of the panel's padding so it covers no text or button.
	d.DrawImageIn(g.art.portraitFaded, x-size+12, y+h-size, size, size)
}

// drawPlay draws the world, the labels over it and the HUD.
func (g *orbitGame) drawPlay(d *core.Drawing, size core.Size, safe core.Edges) {
	p := g.projection(size, g.alpha)
	if g.paused || g.screen != screenPlay || g.hitStop > 0 {
		// A still world draws where it stopped.
		p = g.projection(size, 1)
	}
	alpha := g.alpha
	if g.paused || g.screen != screenPlay || g.hitStop > 0 {
		alpha = 1
	}
	g.drawWorld(d, p, alpha)
	g.drawLabels(d, p, alpha)
	w, h := float32(size.Width), float32(size.Height)
	if g.hurt > 0 {
		// A red glow along the edges when the hero is hit.
		for i := range 4 {
			inset := float32(i) * 7
			d.SetStrokeColor(core.RGBA(0xff2a4d, float32(g.hurt)*0.22*float32(4-i)/4)).SetLineWidth(14)
			d.BeginPath().Rect(inset, inset, w-2*inset, h-2*inset).Stroke()
		}
	}
	if g.screen != screenPlay {
		return
	}
	g.drawBoxArrow(d, p, safe)
	if g.banner != "" && g.playClock.Seconds() < g.bannerUntil {
		k := float32(min(1, (g.bannerUntil-g.playClock.Seconds())*2))
		d.Save()
		d.SetAlpha(k)
		d.SetTextAlign(core.TextAlignCenter)
		d.SetTextBaseline(core.BaselineMiddle)
		textOutlined(d, g.banner, w/2, float32(safe.Top)+h*0.22, core.Font{Size: 26, Weight: core.FontWeightBold}, core.RGB(0xff7aa8), colorNavy, 5)
		d.Restore()
	}
	g.ui.hud.SetSafeArea(safe)
	g.ui.hud.Draw(d, core.Bounds{Size: size})
	g.drawSlots(d)
	g.drawTooltip(d)
	screenNodes(d, g.ui.hud)
	g.drawStick(d)
}

// drawStick draws the floating joystick where the thumb holds it; it shows nothing until a thumb lands.
func (g *orbitGame) drawStick(d *core.Drawing) {
	s := g.touch.Stick("move")
	if s == nil || !s.Active() || !g.touch.Visible() {
		return
	}
	base, knob := s.BasePosition(), s.KnobPosition()
	bx, by := float32(base.X), float32(base.Y)
	d.SetFillColor(core.RGBA(0x101a33, 0.35)).BeginPath().Ellipse(bx, by, s.Radius, s.Radius).Fill()
	d.SetStrokeColor(colorGold.Faded(0.7)).SetLineWidth(2).Stroke()
	kr := s.Radius * 0.42
	d.SetFillColor(core.RGBA(0xffd76a, 0.85)).BeginPath().Ellipse(float32(knob.X), float32(knob.Y), kr, kr).Fill()
	d.SetStrokeColor(colorWhite.Faded(0.9)).SetLineWidth(1.5).Stroke()
	d.Node(core.CanvasNode{ID: "touch-move", TestID: "touch-move", Role: core.RoleAdjustable, Label: "移动摇杆",
		Bounds: core.Bounds{Origin: core.Point{X: base.X - core.Points(s.Radius), Y: base.Y - core.Points(s.Radius)}, Size: core.Size{Width: core.Points(2 * s.Radius), Height: core.Points(2 * s.Radius)}}})
}

// drawTitle draws the key art, the name of the game with blades orbiting it, and the title menu.
func (g *orbitGame) drawTitle(d *core.Drawing, size core.Size, safe core.Edges) {
	w, h := float32(size.Width), float32(size.Height)
	art := g.art.title
	// Cover the view, keeping the hero on the right in sight.
	scale := max(w/art.w, h/art.h)
	iw, ih := art.w*scale, art.h*scale
	d.SetFillColor(colorNavy).FillRect(0, 0, w, h)
	d.DrawImageIn(art.src, w-iw, (h-ih)/2, iw, ih)
	// Deepen the sky on the left so the name and the menu read.
	d.DrawImageIn(core.ImageSource{Pixels: titleShade}, 0, 0, w*0.62, h)

	menu := g.ui.title
	menu.SetSafeArea(safe)
	menu.Layout(core.Bounds{Size: size})
	top := float32(safe.Top) + 12
	if start := menu.Widget("start"); start != nil {
		top = float32(start.Bounds().Origin.Y)
	}
	left := float32(safe.Left) + 36
	areaTop := float32(safe.Top) + 14
	logoSize := min(max((top-areaTop)*0.42, 34), 112, w*0.09)
	cx := left + logoSize*2.45
	cy := areaTop + (top-areaTop)*0.46
	g.drawLogo(d, cx, cy, logoSize)
	menu.Draw(d, core.Bounds{Size: size})
	screenNodes(d, menu)
}

// drawLogo draws 星环学院 at (cx, cy) with a ring of glowing blades orbiting it in perspective.
func (g *orbitGame) drawLogo(d *core.Drawing, cx, cy, size float32) {
	t := g.clock.Seconds()
	rx, ry := size*2.65, size*0.95
	const blades = 7
	type blade struct{ x, y, depth, angle float32 }
	var list [blades]blade
	for i := range blades {
		a := t*0.7 + float64(i)*2*math.Pi/blades
		x := cx + rx*float32(math.Cos(a))
		y := cy + size*0.1 + ry*float32(math.Sin(a))
		// The tangent of the ellipse, so each blade flies along the ring.
		tx, ty := -float64(rx)*math.Sin(a), float64(ry)*math.Cos(a)
		list[i] = blade{x, y, float32(math.Sin(a)), float32(math.Atan2(ty, tx))}
	}
	drawBlades := func(front bool) {
		for _, b := range list {
			if (b.depth > 0) != front {
				continue
			}
			s := size * (0.62 + 0.18*b.depth)
			d.Save()
			d.SetComposite(core.CompositeLighter)
			d.SetAlpha(0.55 + 0.25*b.depth)
			drawTinted(d, g.art.mote, colorCyan, b.x, b.y, s*1.7, 0)
			d.Restore()
			d.Save()
			d.SetAlpha(0.75 + 0.25*b.depth)
			drawImage(d, g.art.weapons[sim.WeaponStar], b.x, b.y, s, b.angle+math.Pi/4, false)
			d.Restore()
		}
	}
	// The ring's light trail.
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetStrokeColor(colorCyan.Faded(0.35)).SetLineWidth(2.2)
	d.BeginPath().Ellipse(cx, cy+size*0.1, rx, ry).Stroke()
	d.Restore()
	drawBlades(false)
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	font := core.Font{Size: core.Points(size), Weight: core.FontWeightBold}
	textOutlined(d, g.project.Name, cx, cy, font, colorGold, colorNavy, max(4, size/9))
	drawBlades(true)
	// The subtitle sits on the ring's front arc, so it goes over the front blades: a blade passing under it must not hide its letters.
	sub := core.Font{Size: core.Points(max(11, size*0.24)), Weight: core.FontWeightSemibold}
	textOutlined(d, g.ui.t("title.subtitle"), cx, cy+size*0.86, sub, colorWhite, colorNavy, 3)
}
