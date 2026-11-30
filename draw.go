package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/spinlings/sim"
)

// groundTile is the size of a ground texture tile in world units: one texture pixel per unit, the same as a chunk.
const groundTile = 512

// weaponArt is how a weapon kind's item is drawn: its largest side as a multiple of the item's hit radius, and how it turns.
var weaponArt = [sim.NumWeaponKinds]struct {
	size float64
	turn func(angle, clock float64) float64
}{
	// The blade points up and to the right in its image; it is turned to point along its flight.
	sim.WeaponStar:   {4.6, func(a, _ float64) float64 { return a + 3*math.Pi/4 }},
	sim.WeaponBubble: {2.5, func(_, _ float64) float64 { return 0 }},
	sim.WeaponYoyo:   {2.7, func(_, c float64) float64 { return c * 11 }},
	sim.WeaponLolly:  {3.1, func(a, c float64) float64 { return 0.18 * math.Sin(c*3+a) }},
	sim.WeaponZap:    {3.3, func(_, _ float64) float64 { return 0 }},
}

// pickupHeights are how large each pickup kind is drawn, in world units of its larger side.
var pickupHeights = [sim.NumPickupKinds]float64{
	sim.PickupCandy:  26,
	sim.PickupBox:    32,
	sim.PickupWeapon: 30,
	sim.PickupHeart:  26,
	sim.PickupMagnet: 26,
}

// pickupGlow is the light under each pickup kind: gold for growth, cyan for the rest.
var pickupGlow = [sim.NumPickupKinds]core.Color{
	sim.PickupCandy:  colorGold,
	sim.PickupBox:    colorGold,
	sim.PickupWeapon: colorCyan,
	sim.PickupHeart:  core.RGB(0xff8fb1),
	sim.PickupMagnet: colorCyan,
}

// drawable is one thing of the y-sorted world layer.
type drawable struct {
	y    float64
	kind uint8
	i    int32
	j    int32
}

const (
	drawDecor uint8 = iota
	drawPlayer
	drawMonster
	drawPickup
	drawItem
	drawGhost
)

// drawImage draws img with its centre at (x, y) in the view, w points wide, turned by rot and mirrored when flip is set.
func drawImage(d *core.Drawing, img imageRef, x, y, w float32, rot float32, flip bool) {
	h := w * img.h / img.w
	d.Save()
	d.Translate(x, y)
	if rot != 0 {
		d.Rotate(rot)
	}
	if flip {
		d.Scale(-1, 1)
	}
	d.DrawImageIn(img.src, -w/2, -h/2, w, h)
	d.Restore()
}

// drawTinted draws a white effect image in colour c, centred at (x, y), size points wide.
func drawTinted(d *core.Drawing, f *fxImage, c core.Color, x, y, size, rot float32) {
	drawImage(d, f.tinted(c), x, y, size, rot, false)
}

// drawFrame draws an atlas frame with its pivot at (x, y), scaled by sx and sy (a negative sx mirrors it) and turned by rot about the pivot.
func drawFrame(d *core.Drawing, src core.ImageSource, f sprite.Frame, x, y, sx, sy, rot float32) {
	d.Save()
	d.Translate(x, y)
	if rot != 0 {
		d.Rotate(rot)
	}
	d.Scale(sx, sy)
	d.DrawImageFrom(src, f.X, f.Y, f.W, f.H, f.OffsetX-f.PivotX, f.OffsetY-f.PivotY, f.W, f.H)
	d.Restore()
}

// flash brightens what draw draws toward white by adding it over itself three times, for the white hit flash: an added copy is the only brightening a canvas offers for an image it does not hold the pixels of, and three take even the dark crimson of a monster close to white.
func flash(d *core.Drawing, strength float32, draw func()) {
	if strength <= 0 {
		return
	}
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(min(1, strength))
	draw()
	draw()
	draw()
	d.Restore()
}

func lerp(a, b sim.Vec, t float64) (float64, float64) {
	return a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t
}

// drawWorld draws the world as projection p shows it, alpha of the way between the last two steps.
func (g *orbitGame) drawWorld(d *core.Drawing, p projection, alpha float64) {
	r := g.run
	v := r.view
	view := p.worldRect()
	z := float32(p.zoom)

	g.drawGround(d, p, view)

	// Flat decorations lie on the ground under everything.
	for i := range v.ChunkCount() {
		c := v.ChunkAt(i)
		area := areaOf(c.Tier)
		for _, dec := range c.DecorationList() {
			id := g.data.Chunks.Kinds[dec.Kind].ID
			look := decorKinds[id]
			if !look.flat || !contains(view, dec.Pos.X, dec.Pos.Y, 120) {
				continue
			}
			img := g.art.decor[id][area]
			x, y := p.toView(dec.Pos.X, dec.Pos.Y)
			w := float32(float64(look.height)*dec.Scale) * z * img.w / max(img.w, img.h)
			d.SetAlpha(0.85)
			drawImage(d, img, x, y, w, 0, dec.Flip)
			d.SetAlpha(1)
		}
	}

	// Level-up rune circles glow on the ground under their player.
	for _, rg := range g.fx.rings {
		g.drawRing(d, p, rg)
	}

	// Contact shadows.
	d.SetFillColor(colorShadow)
	for i := range v.PlayerCount() {
		pl := v.PlayerAt(i)
		if !pl.Alive {
			continue
		}
		x, y := lerp(pl.Prev, pl.Pos, alpha)
		vx, vy := p.toView(x, y+pl.Radius*0.55)
		d.BeginPath().Ellipse(vx, vy, float32(pl.Radius)*1.15*z, float32(pl.Radius)*0.42*z).Fill()
	}
	for i := range v.MonsterCount() {
		m := v.MonsterAt(i)
		if !contains(view, m.Pos.X, m.Pos.Y, 80) {
			continue
		}
		x, y := lerp(m.Prev, m.Pos, alpha)
		vx, vy := p.toView(x, y+m.Radius*0.6)
		d.BeginPath().Ellipse(vx, vy, float32(m.Radius)*1.1*z, float32(m.Radius)*0.4*z).Fill()
	}

	// The y-sorted layer.
	list := g.drawables[:0]
	for i := range v.ChunkCount() {
		c := v.ChunkAt(i)
		for j, dec := range c.DecorationList() {
			if decorKinds[g.data.Chunks.Kinds[dec.Kind].ID].flat || !contains(view, dec.Pos.X, dec.Pos.Y, 220) {
				continue
			}
			list = append(list, drawable{y: dec.Pos.Y, kind: drawDecor, i: int32(i), j: int32(j)})
		}
	}
	for i := range v.PlayerCount() {
		pl := v.PlayerAt(i)
		if pl.Alive && contains(view, pl.Pos.X, pl.Pos.Y, 90) {
			list = append(list, drawable{y: pl.Pos.Y + pl.Radius*0.55, kind: drawPlayer, i: int32(i)})
		}
	}
	for i := range v.MonsterCount() {
		m := v.MonsterAt(i)
		if contains(view, m.Pos.X, m.Pos.Y, 150) {
			list = append(list, drawable{y: m.Pos.Y + m.Radius*0.6, kind: drawMonster, i: int32(i)})
		}
	}
	for i := range v.PickupCount() {
		pk := v.PickupAt(i)
		if contains(view, pk.Pos.X, pk.Pos.Y, 40) {
			list = append(list, drawable{y: pk.Pos.Y + pk.Radius, kind: drawPickup, i: int32(i)})
		}
	}
	for i := range v.ItemCount() {
		it := v.ItemAt(i)
		if contains(view, it.Pos.X, it.Pos.Y, 60) {
			list = append(list, drawable{y: it.Pos.Y + it.Radius, kind: drawItem, i: int32(i)})
		}
	}
	for i, gh := range g.fx.ghosts {
		list = append(list, drawable{y: gh.y, kind: drawGhost, i: int32(i)})
	}
	slices.SortStableFunc(list, func(a, b drawable) int { return cmp.Compare(a.y, b.y) })
	g.drawables = list
	for _, it := range list {
		switch it.kind {
		case drawDecor:
			c := v.ChunkAt(int(it.i))
			g.drawDecor(d, p, c.Tier, c.DecorationList()[it.j])
		case drawPlayer:
			g.drawPlayer(d, p, v.PlayerAt(int(it.i)), alpha)
		case drawMonster:
			g.drawMonster(d, p, v.MonsterAt(int(it.i)), alpha)
		case drawPickup:
			g.drawPickup(d, p, v.PickupAt(int(it.i)), alpha)
		case drawItem:
			g.drawItem(d, p, v.ItemAt(int(it.i)), alpha)
		case drawGhost:
			g.drawGhost(d, p, g.fx.ghosts[it.i])
		}
	}

	// Light: weapon trails and zaps add onto what is under them; bursts flash over it.
	d.Save()
	d.SetComposite(core.CompositeLighter)
	g.drawTrails(d, p, alpha)
	for _, bl := range g.fx.bolts {
		g.drawBolt(d, p, bl)
	}
	d.Restore()
	for _, b := range g.fx.bursts {
		t := b.age / b.life
		x, y := p.toView(b.x, b.y)
		size := float32(b.radius*(0.6+0.9*t)) * z * 2
		d.SetAlpha(float32(1-t) * 0.75)
		drawTinted(d, g.art.mote, b.color, x, y, size, 0)
		d.SetStrokeColor(b.color).SetLineWidth(2.5 * z * float32(1-t)).BeginPath().Ellipse(x, y, size*0.42, size*0.42).Stroke()
	}
	d.SetAlpha(1)
	g.drawParticles(d, p)
}

// groundBlend is how wide, in world units, the band is where one area's ground fades into the next.
const groundBlend = 640

// groundCell is the side of the squares a tile near an area's edge is drawn in, so the fade steps finely.
const groundCell = groundTile / 16

// areaWeight returns how much of the area after area a shows at distance dist from the origin: 0 inside a, 1 past the band around their border.
func (g *orbitGame) areaWeight(a int, dist float64) float64 {
	if a >= len(areas)-1 {
		return 0
	}
	edge := float64(2*(a+1)) * g.data.World.TierDistance
	t := min(max((dist-edge+groundBlend/2)/groundBlend, 0), 1)
	return t * t * (3 - 2*t)
}

// drawGround tiles the ground textures over the view, each area where its tiers are, fading into the next across their border.
func (g *orbitGame) drawGround(d *core.Drawing, p projection, view sim.Rect) {
	z := float32(p.zoom)
	x0, y0 := math.Floor(view.Min.X/groundTile), math.Floor(view.Min.Y/groundTile)
	for ty := y0; ty*groundTile < view.Max.Y; ty++ {
		for tx := x0; tx*groundTile < view.Max.X; tx++ {
			wx, wy := tx*groundTile, ty*groundTile
			// The nearest and farthest points of the tile from the origin tell whether an area border crosses it.
			near := math.Hypot(max(0, max(wx, -(wx+groundTile))), max(0, max(wy, -(wy+groundTile))))
			far := math.Hypot(max(math.Abs(wx), math.Abs(wx+groundTile)), max(math.Abs(wy), math.Abs(wy+groundTile)))
			a := areaOf(g.run.view.TierAt(sim.Vec{X: near, Y: 0}))
			vx, vy := p.toView(wx, wy)
			size := groundTile*z + 0.75
			d.DrawImageIn(g.art.ground[a].src, vx, vy, size, size)
			if g.areaWeight(a, far) <= 0 {
				continue
			}
			next := g.art.ground[a+1].src
			if g.areaWeight(a, near) >= 0.99 {
				d.DrawImageIn(next, vx, vy, size, size)
				continue
			}
			cell := float32(groundCell) * z
			for cy := range groundTile / groundCell {
				for cx := range groundTile / groundCell {
					mx, my := wx+(float64(cx)+0.5)*groundCell, wy+(float64(cy)+0.5)*groundCell
					w := g.areaWeight(a, math.Hypot(mx, my))
					if w <= 0.01 {
						continue
					}
					d.SetAlpha(float32(w))
					sx, sy := float32(cx*groundCell), float32(cy*groundCell)
					d.DrawImageFrom(next, sx, sy, groundCell, groundCell, vx+float32(cx)*cell, vy+float32(cy)*cell, cell+0.75, cell+0.75)
				}
			}
			d.SetAlpha(1)
		}
	}
}

// drawDecor draws one upright decoration standing on its position.
func (g *orbitGame) drawDecor(d *core.Drawing, p projection, tier int, dec sim.Decoration) {
	id := g.data.Chunks.Kinds[dec.Kind].ID
	img := g.art.decor[id][areaOf(tier)]
	h := float32(float64(decorKinds[id].height)*dec.Scale) * float32(p.zoom)
	w := h * img.w / img.h
	x, y := p.toView(dec.Pos.X, dec.Pos.Y)
	d.SetFillColor(colorShadow).BeginPath().Ellipse(x, y-h*0.02, w*0.36, w*0.1).Fill()
	d.Save()
	d.Translate(x, y)
	if dec.Flip {
		d.Scale(-1, 1)
	}
	d.DrawImageIn(img.src, -w/2, -h*0.97, w, h)
	d.Restore()
}

// drawPlayer draws a student: the walk or idle clip facing where they go, with a step bob, a lean, a squash and a white flash when hit, and a blink while protected.
func (g *orbitGame) drawPlayer(d *core.Drawing, p projection, pl sim.PlayerState, alpha float64) {
	a := g.art.chars[pl.Skin]
	if a == nil {
		a = g.art.chars["hero"]
	}
	lk := g.looks.players[pl.ID]
	var t float64
	moving, right := false, false
	c := &a.idle
	if lk != nil {
		t = lk.t.Seconds()
		moving, right = lk.moving, lk.right
		if moving {
			c = &a.walk
		}
	}
	f := c.at(secondsDuration(t))
	x, y := lerp(pl.Prev, pl.Pos, alpha)
	vx, vy := p.toView(x, y+pl.Radius*0.55)
	z := float32(p.zoom)
	scale := a.height / f.Height * z
	var bob, lean float32
	if moving {
		bob = float32(math.Abs(math.Sin(t*math.Pi*2.6))) * 2.2 * z
		lean = float32(min(max(pl.Vel.X/g.data.Player.Speed, -1), 1)) * 0.07
	}
	sqx, sqy := float32(1), float32(1)
	if pl.HitFlashTicks > 0 {
		sqx, sqy = 1.08, 0.92
	}
	sx := scale * sqx
	if right {
		sx = -sx
	}
	d.Save()
	if pl.InvulnTicks > 0 && (pl.InvulnTicks/5)%2 == 0 {
		d.SetAlpha(0.45)
	}
	draw := func() { drawFrame(d, a.src, f, vx, vy-bob, sx, scale*sqy, lean) }
	draw()
	if pl.HitFlashTicks > 0 {
		flash(d, 0.85, draw)
	}
	d.Restore()
}

// drawMonster draws a monster's move clip, shaking through a wind-up, stretched in a charge, flashing white when hit.
func (g *orbitGame) drawMonster(d *core.Drawing, p projection, m sim.MonsterState, alpha float64) {
	md := &g.data.Monsters[m.Kind]
	a := g.art.monsters[md.ID]
	lk := g.looks.monsters[m.ID]
	var t float64
	right := false
	if lk != nil {
		t, right = lk.t.Seconds(), lk.right
	}
	f := a.walk.at(secondsDuration(t))
	x, y := lerp(m.Prev, m.Pos, alpha)
	vx, vy := p.toView(x, y+m.Radius*0.6)
	z := float32(p.zoom)
	scale := a.height * float32(m.Radius/md.Radius) / f.Height * z
	sqx, sqy := float32(1), float32(1)
	switch m.Mode {
	case sim.ModeWindup:
		vx += float32(math.Sin(t*60)) * 1.6 * z
		sqx, sqy = 1.06, 0.94
	case sim.ModeCharge:
		sqx, sqy = 1.12, 0.92
	}
	if m.HitFlashTicks > 0 {
		sqx, sqy = sqx*1.1, sqy*0.9
	}
	sx := scale * sqx
	if right {
		sx = -sx
	}
	draw := func() { drawFrame(d, a.src, f, vx, vy, sx, scale*sqy, 0) }
	draw()
	if m.HitFlashTicks > 0 {
		flash(d, 0.9, draw)
	}
}

// drawGhost draws a defeated monster shrinking and fading as it dissolves.
func (g *orbitGame) drawGhost(d *core.Drawing, p projection, gh ghost) {
	a := g.art.monsters[gh.monster]
	if a == nil {
		return
	}
	k := gh.age / ghostLife
	f := a.walk.at(secondsDuration(gh.t))
	x, y := p.toView(gh.x, gh.y-k*10)
	z := float32(p.zoom)
	scale := a.height * float32(gh.scale*(1-0.35*k)) / f.Height * z
	sx := scale
	if gh.flip {
		sx = -sx
	}
	d.Save()
	d.SetAlpha(float32(1 - k))
	draw := func() { drawFrame(d, a.src, f, x, y, sx, scale*float32(1+0.15*k), 0) }
	draw()
	flash(d, float32(1-k)*0.8, draw)
	d.Restore()
}

// drawPickup draws a pickup floating over a soft glow; one a magnet pulls flies to its player along an arc.
func (g *orbitGame) drawPickup(d *core.Drawing, p projection, pk sim.PickupState, alpha float64) {
	x, y := lerp(pk.Prev, pk.Pos, alpha)
	if a := g.looks.arcs[pk.ID]; a != nil {
		if to, ok := g.run.view.Player(a.to); ok {
			total := a.from.Dist(to.Pos)
			if total > 1 {
				left := math.Hypot(to.Pos.X-x, to.Pos.Y-y)
				k := min(max(1-left/total, 0), 1)
				n := to.Pos.Sub(a.from).Perp().Normalize()
				bend := math.Sin(k*math.Pi) * total * 0.22
				x += n.X * bend
				y += n.Y * bend
			}
		}
	}
	z := float32(p.zoom)
	clock := g.clock.Seconds()
	phase := float64(pk.ID%97) * 0.37
	float := math.Sin(clock*3.2+phase) * 3
	scale := float32(1)
	if !pk.Ready {
		scale = 0.75
	}
	vx, vy := p.toView(x, y)
	gx, gy := p.toView(x, y+4)
	pulse := float32(0.8 + 0.2*math.Sin(clock*4+phase))
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(0.55 * pulse)
	drawTinted(d, g.art.mote, pickupGlow[pk.Kind], gx, gy, float32(pickupHeights[pk.Kind])*1.8*z*scale, 0)
	d.Restore()
	img := g.art.pickups[pk.Kind]
	if pk.Kind == sim.PickupWeapon {
		img = g.art.weapons[pk.Weapon]
		d.SetStrokeColor(colorCyan.Faded(0.8)).SetLineWidth(1.5*z).BeginPath().
			Ellipse(gx, gy, 15*z*scale, 15*z*scale).Stroke()
	}
	size := float32(pickupHeights[pk.Kind]) * z * scale
	w := size
	if img.h > img.w {
		w = size * img.w / img.h
	}
	drawImage(d, img, vx, vy-float32(float)*z-size*0.25, w, 0, false)
}

// drawItem draws an orbiting weapon over its own glow.
func (g *orbitGame) drawItem(d *core.Drawing, p projection, it sim.ItemState, alpha float64) {
	x, y := lerp(it.Prev, it.Pos, alpha)
	vx, vy := p.toView(x, y)
	z := float32(p.zoom)
	look := weaponArt[it.Kind]
	img := g.art.weapons[it.Kind]
	size := float32(it.Radius*look.size) * z
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(0.5)
	drawTinted(d, g.art.mote, weaponColors[it.Kind], vx, vy, size*1.3, 0)
	d.Restore()
	w := size
	if img.h > img.w {
		w = size * img.w / img.h
	}
	if it.Kind == sim.WeaponLolly {
		vy += float32(math.Sin(g.clock.Seconds()*4+float64(it.Index))) * 2 * z
	}
	drawImage(d, img, vx, vy, w, float32(look.turn(it.Angle, g.clock.Seconds())), false)
}

// drawTrails draws each orbiting item's light trail: a fading ribbon along its recent orbit.
func (g *orbitGame) drawTrails(d *core.Drawing, p projection, alpha float64) {
	v := g.run.view
	z := float32(p.zoom)
	for k, tr := range g.looks.trails {
		if tr.n < 2 {
			continue
		}
		owner, ok := v.Player(k.owner)
		if !ok || !owner.Alive {
			continue
		}
		ox, oy := lerp(owner.Prev, owner.Pos, alpha)
		if !contains(p.worldRect(), ox, oy, 160) {
			continue
		}
		c := weaponColors[tr.kind]
		width := float32(5) * z
		if tr.kind == sim.WeaponBubble || tr.kind == sim.WeaponLolly {
			width = 7 * z
		}
		for i := 0; i+1 < tr.n; i++ {
			a := tr.off[i]
			b := tr.off[i+1]
			// A jump between two steps (an orbit change after a level-up) is no trail.
			if a.Sub(b).LenSq() > 60*60 {
				break
			}
			ax, ay := p.toView(ox+a.X, oy+a.Y)
			bx, by := p.toView(ox+b.X, oy+b.Y)
			fade := 1 - float32(i)/float32(tr.n-1)
			d.SetAlpha(0.55 * fade)
			d.SetStrokeColor(c).SetLineWidth(width*fade + 1).SetLineCap(core.CapRound)
			d.BeginPath().MoveTo(ax, ay).LineTo(bx, by).Stroke()
		}
	}
	d.SetAlpha(1)
}

// drawRing draws a level-up's radial glow and turning rune circle under its player.
func (g *orbitGame) drawRing(d *core.Drawing, p projection, rg ring) {
	x, y := rg.x, rg.y
	if pl, ok := g.run.view.Player(rg.player); ok && pl.Alive {
		x, y = pl.Pos.X, pl.Pos.Y+pl.Radius*0.55
	}
	k := rg.age / ringLife
	vx, vy := p.toView(x, y)
	z := float32(p.zoom)
	size := float32(46+40*k) * z
	d.Save()
	d.SetComposite(core.CompositeLighter)
	d.SetAlpha(float32(1-k) * 0.7)
	drawTinted(d, g.art.mote, rg.color, vx, vy-14*z, size*2.2, 0)
	d.SetAlpha(float32(1 - k))
	d.Translate(vx, vy)
	d.Scale(1, 0.45)
	drawTinted(d, g.art.ring, rg.color, 0, 0, size*2, float32(k*2.5))
	d.Restore()
}

// drawBolt draws a zap's lightning as a jagged line from point to point.
func (g *orbitGame) drawBolt(d *core.Drawing, p projection, b bolt) {
	k := b.age / boltLife
	seed := b.seed
	jitter := func() float64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return float64(seed>>11)/(1<<53)*2 - 1
	}
	z := float32(p.zoom)
	for pass := range 2 {
		w := float32(4) * z
		c := weaponColors[sim.WeaponZap]
		if pass == 1 {
			w, c = 1.6*z, colorWhite
		}
		d.SetAlpha(float32(1 - k))
		d.SetStrokeColor(c).SetLineWidth(w).SetLineJoin(core.JoinRound)
		d.BeginPath()
		for i := 0; i+1 < len(b.points); i++ {
			a, e := b.points[i], b.points[i+1]
			ax, ay := p.toView(a.X, a.Y)
			if i == 0 {
				d.MoveTo(ax, ay)
			}
			n := e.Sub(a).Perp().Normalize()
			for s := 1; s < 4; s++ {
				t := float64(s) / 4
				j := jitter() * 10
				mx, my := p.toView(a.X+(e.X-a.X)*t+n.X*j, a.Y+(e.Y-a.Y)*t+n.Y*j)
				d.LineTo(mx, my)
			}
			ex, ey := p.toView(e.X, e.Y)
			d.LineTo(ex, ey)
		}
		d.Stroke()
		seed = b.seed
	}
	d.SetAlpha(1)
}

// drawParticles draws sparks, motes and confetti.
func (g *orbitGame) drawParticles(d *core.Drawing, p projection) {
	z := float32(p.zoom)
	for _, pt := range g.fx.particles {
		k := pt.age / pt.life
		x, y := p.toView(pt.x, pt.y)
		d.Save()
		if pt.additive {
			d.SetComposite(core.CompositeLighter)
		}
		switch pt.kind {
		case particleSpark:
			d.SetAlpha(float32(1 - k))
			drawTinted(d, g.art.spark, pt.color, x, y, float32(pt.size)*z*float32(1-0.5*k), float32(pt.rot))
		case particleMote:
			d.SetAlpha(float32(1-k) * 0.9)
			drawTinted(d, g.art.mote, pt.color, x, y, float32(pt.size)*z, 0)
		case particleConfetti:
			d.SetAlpha(float32(min(1, (1-k)*2)))
			d.Translate(x, y)
			d.Rotate(float32(pt.rot))
			s := float32(pt.size) * z
			d.SetFillColor(pt.color).FillRect(-s, -s*0.5, 2*s, s)
		}
		d.Restore()
	}
}

// drawLabels draws, in view points, a name tag and health bar over every student and the floating numbers and labels.
func (g *orbitGame) drawLabels(d *core.Drawing, p projection, alpha float64) {
	v := g.run.view
	view := p.worldRect()
	z := float32(p.zoom)
	nameFont := core.Font{Size: 11, Weight: core.FontWeightBold}
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	for i := range v.PlayerCount() {
		pl := v.PlayerAt(i)
		if !pl.Alive || !contains(view, pl.Pos.X, pl.Pos.Y, 60) {
			continue
		}
		x, y := lerp(pl.Prev, pl.Pos, alpha)
		vx, vy := p.toView(x, y+pl.Radius*0.55)
		top := vy - charHeight*z - 4
		barW, barH := float32(36), float32(4.5)
		frac := float32(pl.HP / max(pl.MaxHP, 1))
		d.SetFillColor(core.RGBA(0x0b1226, 0.75)).BeginPath().RoundRect(vx-barW/2-1, top-1, barW+2, barH+2, 3).Fill()
		hp := core.RGB(0x5fe08a)
		if frac < 0.35 {
			hp = core.RGB(0xff5d73)
		}
		d.SetFillColor(hp).BeginPath().RoundRect(vx-barW/2, top, barW*frac, barH, 2).Fill()
		name := pl.Name
		col := colorWhite
		if !pl.Bot {
			col = colorGold
		}
		textOutlined(d, name, vx, top-8, nameFont, col, colorNavy, 3)
	}
	for _, pp := range g.fx.popups {
		k := pp.age / pp.life
		x, y := p.toView(pp.x, pp.y)
		y -= float32(18*k+6*math.Sin(min(k*4, 1)*math.Pi/2)) * 1.4
		size := pp.size
		if k < 0.15 {
			size *= float32(0.6 + 0.4*k/0.15*1.25)
		}
		d.Save()
		d.SetAlpha(float32(min(1, (1-k)*2.5)))
		font := core.Font{Size: core.Points(size), Weight: core.FontWeightBold}
		if pp.icon != nil {
			drawImage(d, *pp.icon, x-size*0.9, y, size*1.1, 0, false)
			x += size * 0.35
		}
		textOutlined(d, pp.text, x, y, font, pp.color, colorNavy, max(2.5, size/6))
		d.Restore()
	}
}

// textOutlined draws text with a dark outline so it reads over any ground.
func textOutlined(d *core.Drawing, text string, x, y float32, font core.Font, fill, outline core.Color, width float32) {
	d.SetStrokeColor(outline).SetLineWidth(width).SetLineJoin(core.JoinRound)
	d.StrokeText(text, x, y, font)
	d.SetFillColor(fill)
	d.FillText(text, x, y, font)
}

// drawBoxArrow points from the edge of the view to the nearest treasure chest when it is off screen.
func (g *orbitGame) drawBoxArrow(d *core.Drawing, p projection, safe core.Edges) {
	v := g.run.view
	h, ok := v.Player(g.run.human)
	if !ok || !h.Alive {
		return
	}
	best, bestD := sim.Vec{}, math.Inf(1)
	for i := range v.PickupCount() {
		pk := v.PickupAt(i)
		if pk.Kind != sim.PickupBox {
			continue
		}
		if dd := pk.Pos.DistSq(h.Pos); dd < bestD {
			best, bestD = pk.Pos, dd
		}
	}
	if math.IsInf(bestD, 1) || contains(p.worldRect(), best.X, best.Y, -24) {
		return
	}
	cx, cy := float32(p.w/2), float32(p.h/2)
	tx, ty := p.toView(best.X, best.Y)
	dx, dy := tx-cx, ty-cy
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l < 1 {
		return
	}
	dx, dy = dx/l, dy/l
	// Keep to the edges, clear of the HUD's top row and, outside phones, the hotbar along the bottom.
	margin := float32(30)
	left, right := float32(safe.Left)+margin, float32(p.w)-float32(safe.Right)-margin
	top, bottom := float32(safe.Top)+margin+40, float32(p.h)-float32(safe.Bottom)-margin
	if g.class != gameui.DevicePhone {
		bottom -= 70
	}
	// Walk out from the centre to the inset rectangle.
	s := float32(math.Inf(1))
	if dx > 0 {
		s = min(s, (right-cx)/dx)
	} else if dx < 0 {
		s = min(s, (left-cx)/dx)
	}
	if dy > 0 {
		s = min(s, (bottom-cy)/dy)
	} else if dy < 0 {
		s = min(s, (top-cy)/dy)
	}
	ax, ay := cx+dx*s, cy+dy*s
	pulse := float32(1 + 0.08*math.Sin(g.clock.Seconds()*6))
	d.Save()
	d.Translate(ax, ay)
	d.SetFillColor(colorNavyPanel).BeginPath().Ellipse(0, 0, 19*pulse, 19*pulse).Fill()
	d.SetStrokeColor(colorGold).SetLineWidth(1.5).Stroke()
	drawImage(d, g.art.pickups[sim.PickupBox], 0, 0, 24, 0, false)
	d.Rotate(float32(math.Atan2(float64(dy), float64(dx))))
	d.SetFillColor(colorGold).BeginPath().MoveTo(31*pulse, 0).LineTo(22*pulse, -7).LineTo(22*pulse, 7).ClosePath().Fill()
	d.Restore()
}

// formatClock formats seconds as m:ss.
func formatClock(seconds float64) string {
	s := int(seconds)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
