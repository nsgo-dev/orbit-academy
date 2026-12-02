package view

import (
	"math"

	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// The evolved weapons (sim.Data.Evolutions) are drawn in code over the weapons' own pictures: an evolved weapon's icon stands on a gold halo with a four-pointed star at its top right, and its pattern's effects (sim.View.EffectAt) are light drawn on the world. The player side's colours stay blue, white and gold, so a meteor's mark never reads as a sigil's crimson disc and gold rune.
var (
	// colorMeteorMark is the pale blue of the ring a meteor marks where it will land.
	colorMeteorMark = core.RGB(0xbfe9ff)
	// colorMeteor is the meteor's head as it falls.
	colorMeteor = core.RGB(0xffb36b)
)

const (
	// meteorDrop is how high above its mark a meteor shows as its mark is made, in world units; it falls to the mark as the mark fills.
	meteorDrop = 320
	// evolveShake is the screen's kick as the hero's weapon evolves, unless motion is reduced.
	evolveShake = 7
)

// drawWeaponIcon draws weapon ws's picture centred at (x, y) inside a box size points square: the weapon's own picture, on a gold halo with a star at its top right once it has evolved.
func (g *orbitGame) drawWeaponIcon(d *core.Drawing, ws sim.WeaponState, x, y, size float32) {
	img := g.art.weapons[ws.Kind]
	w := size
	if img.h > img.w {
		w = size * img.w / img.h
	}
	if ws.Evolved {
		d.Save()
		d.SetComposite(core.CompositeLighter)
		d.SetAlpha(0.8)
		drawTinted(d, g.art.mote, colorGold, x, y, size*1.55, 0)
		d.Restore()
	}
	drawImage(d, img, x, y, w, 0, false)
	if ws.Evolved {
		drawEvolvedStar(d, x+size*0.36, y-size*0.36, size*0.2)
	}
}

// drawEvolvedStar draws the evolutions' mark, a gold four-pointed star of radius r outlined in navy, centred at (x, y): it marks an evolved weapon and, on an offer's cards, a card that leads to an evolution.
func drawEvolvedStar(d *core.Drawing, x, y, r float32) {
	d.BeginPath()
	for i := range 8 {
		a := float64(i)*math.Pi/4 - math.Pi/2
		rr := r
		if i%2 == 1 {
			rr = r * 0.42
		}
		px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
		if i == 0 {
			d.MoveTo(px, py)
		} else {
			d.LineTo(px, py)
		}
	}
	d.ClosePath()
	d.SetStrokeColor(colorNavy).SetLineWidth(max(1, r*0.3)).SetLineJoin(core.JoinRound).Stroke()
	d.SetFillColor(colorGold).Fill()
}

// effectProgress is how far effect ef has run from its Start to its Tick at the step being drawn, from 0 to 1.
func effectProgress(v sim.View, ef sim.EffectState, alpha float64) float32 {
	span := float64(ef.Tick - ef.Start)
	if span <= 0 {
		return 1
	}
	return float32(min(1, max(0, (float64(v.Tick()-ef.Start)+alpha)/span)))
}

// drawEffectGround draws the effects that lie on the ground under everything standing: a tide's waves and the marks where meteors will land.
func (g *orbitGame) drawEffectGround(d *core.Drawing, p projection, alpha float64) {
	v := g.run.view
	view := p.worldRect()
	z := float32(p.zoom)
	for i := range v.EffectCount() {
		ef := v.EffectAt(i)
		if !contains(view, ef.Pos.X, ef.Pos.Y, ef.Radius+40) {
			continue
		}
		k := effectProgress(v, ef, alpha)
		vx, vy := p.toView(ef.Pos.X, ef.Pos.Y)
		r := float32(ef.Radius) * z
		switch ef.Kind {
		case sim.EffectWave:
			// A ring of water light swelling to the wave's reach and fading as it goes.
			c := weaponColors[sim.WeaponBubble]
			rr := r * (0.15 + 0.85*k)
			d.SetFillColor(c.Faded(0.18*(1-k))).BeginPath().Ellipse(vx, vy, rr, rr*0.8).Fill()
			d.SetStrokeColor(c.Faded(0.85*(1-0.6*k))).SetLineWidth(5*z*(1-0.5*k)).BeginPath().Ellipse(vx, vy, rr, rr*0.8).Stroke()
			d.SetStrokeColor(colorWhite.Faded(0.6*(1-k))).SetLineWidth(1.5*z).BeginPath().Ellipse(vx, vy, rr*0.92, rr*0.74).Stroke()
		case sim.EffectMeteor:
			// The mark: a pale blue ring with four ticks closing in on its centre as the meteor falls.
			d.SetFillColor(colorMeteorMark.Faded(0.08+0.14*k)).BeginPath().Ellipse(vx, vy, r, r*0.8).Fill()
			d.SetStrokeColor(colorMeteorMark.Faded(0.5+0.4*k)).SetLineWidth(2*z).BeginPath().Ellipse(vx, vy, r, r*0.8).Stroke()
			in := r * (1 - 0.75*k)
			d.SetStrokeColor(colorWhite.Faded(0.8)).SetLineWidth(2.5 * z).SetLineCap(core.CapRound)
			d.BeginPath()
			for j := range 4 {
				a := float64(j)*math.Pi/2 + math.Pi/4
				cx, cy := float32(math.Cos(a)), float32(math.Sin(a))*0.8
				d.MoveTo(vx+cx*in, vy+cy*in)
				d.LineTo(vx+cx*(in+10*z), vy+cy*(in+10*z))
			}
			d.Stroke()
		}
	}
}

// drawEffectLight draws the effects made of light, added onto what is under them: comets' streaks, the gravity wheels' spirals, the tempest's fields and the meteors falling. Motion stands still with reduced motion, but every effect still shows where it is.
func (g *orbitGame) drawEffectLight(d *core.Drawing, p projection, alpha float64) {
	v := g.run.view
	view := p.worldRect()
	z := float32(p.zoom)
	t := g.playClock.Seconds()
	if g.reduceMotion() {
		t = 0
	}
	for i := range v.EffectCount() {
		ef := v.EffectAt(i)
		if !contains(view, ef.Pos.X, ef.Pos.Y, ef.Radius+meteorDrop) {
			continue
		}
		k := effectProgress(v, ef, alpha)
		x, y := lerp(ef.Prev, ef.Pos, alpha)
		vx, vy := p.toView(x, y)
		r := float32(ef.Radius) * z
		switch ef.Kind {
		case sim.EffectComet:
			// A tail of light behind the blade along its flight, gold on its way back.
			c := weaponColors[sim.WeaponStar]
			if ef.Returning {
				c = colorGold
			}
			tx, ty := p.toView(x-ef.Dir.X*float64(ef.Radius)*4, y-ef.Dir.Y*float64(ef.Radius)*4)
			d.SetLineCap(core.CapRound)
			d.SetStrokeColor(c.Faded(0.55)).SetLineWidth(r*1.1).BeginPath().MoveTo(tx, ty).LineTo(vx, vy).Stroke()
			d.SetStrokeColor(colorWhite.Faded(0.8)).SetLineWidth(r*0.35).BeginPath().MoveTo(tx, ty).LineTo(vx, vy).Stroke()
			drawTinted(d, g.art.mote, c, vx, vy, r*3, 0)
		case sim.EffectVortex:
			// Three arms of light winding in on the wheel, turning as they pull.
			c := weaponColors[sim.WeaponYoyo]
			fade := min(1, 4*k, 4*(1-k)) * 0.8
			d.SetStrokeColor(c.Faded(fade)).SetLineWidth(2.5 * z).SetLineCap(core.CapRound)
			for arm := range 3 {
				base := float64(arm)*2*math.Pi/3 - t*5
				d.BeginPath()
				for s := 0; s <= 12; s++ {
					f := float64(s) / 12
					a := base + f*2.4
					rr := float64(r) * (1 - 0.8*f)
					px, py := vx+float32(rr*math.Cos(a)), vy+float32(rr*math.Sin(a))*0.8
					if s == 0 {
						d.MoveTo(px, py)
					} else {
						d.LineTo(px, py)
					}
				}
				d.Stroke()
			}
			drawTinted(d, g.art.mote, c, vx, vy, r*0.9*fade, 0)
		case sim.EffectField:
			// A crackling disc of the crystal's light, flickering out over its life.
			c := weaponColors[sim.WeaponZap]
			flicker := float32(0.75 + 0.25*math.Sin(t*40+float64(ef.Start)))
			fade := (1 - k) * flicker
			drawTinted(d, g.art.mote, c, vx, vy, r*2.6, 0)
			d.SetStrokeColor(colorWhite.Faded(0.7 * fade)).SetLineWidth(1.5 * z).BeginPath()
			for s := range 6 {
				a := float64(s)*math.Pi/3 + t*7 + float64(ef.Start)
				rr := float64(r) * (0.55 + 0.4*math.Abs(math.Sin(a*3)))
				px, py := vx+float32(rr*math.Cos(a)), vy+float32(rr*math.Sin(a))*0.8
				if s == 0 {
					d.MoveTo(px, py)
				} else {
					d.LineTo(px, py)
				}
			}
			d.ClosePath()
			d.Stroke()
		case sim.EffectMeteor:
			// The meteor falls onto its mark as the mark fills, a hot head with a tail above it.
			my := vy - meteorDrop*z*(1-k)
			d.SetLineCap(core.CapRound)
			d.SetStrokeColor(colorMeteor.Faded(0.6*k+0.2)).SetLineWidth(r*0.35).BeginPath().MoveTo(vx+r*0.4, my-r*1.3).LineTo(vx, my).Stroke()
			drawTinted(d, g.art.mote, colorMeteor, vx, my, r*1.2, 0)
			drawTinted(d, g.art.mote, colorWhite, vx, my, r*0.45, 0)
		}
	}
}

// evolveEvent shows weapon e.Weapon of student e.Source evolving: a burst of gold where it stands, and for the hero the banner naming the evolved weapon, a rising chime, a kick and the slot's glow.
func (g *orbitGame) evolveEvent(e *sim.Event, seen, byHero bool) {
	r := g.run
	if p, ok := r.view.Player(e.Source); ok && (seen || byHero) {
		g.fx.rings = append(g.fx.rings, ring{player: e.Source, x: p.Pos.X, y: p.Pos.Y, color: colorGold})
		g.fx.burst(p.Pos.X, p.Pos.Y, 70, 0.6, colorGold)
		g.fx.motes(p.Pos.X, p.Pos.Y, 18, colorGold, 40, 16, true)
		g.fx.sparks(p.Pos.X, p.Pos.Y, 16, weaponColors[e.Weapon], 260, 18)
	}
	if !byHero {
		return
	}
	h, ok := r.view.Player(r.human)
	if !ok {
		return
	}
	for slot, w := range h.WeaponList() {
		if w.Kind == e.Weapon {
			g.slotPulse[slot] = g.playClock.Seconds() + slotPulseTime*2
			g.banner = g.ui.t("hud.evolved", l10n.Param("weapon", g.ui.evolvedName(g.data, w)))
			g.bannerUntil = g.playClock.Seconds() + bannerTime
		}
	}
	g.sounds.play(sfxLevelUp, 1.3)
	g.sounds.play(sfxChest, 1.15)
	g.haptics.Success()
	g.kick(evolveShake)
}

// meteorEvent shows a meteor landing: a flash and a ring of its reach where it lands, sparks, and a kick of the screen for the hero's own.
func (g *orbitGame) meteorEvent(e *sim.Event, seen, byHero bool) {
	if seen {
		g.fx.burst(e.Pos.X, e.Pos.Y, e.Amount, 0.4, colorMeteor)
		g.fx.sparks(e.Pos.X, e.Pos.Y, 12, colorMeteor, 240, 16)
	}
	if byHero {
		g.sounds.play(sfxHeavy, 0.8)
		g.kick(shakeHeavy)
	}
}

// drawComets draws the blades flying as comets over their streaks: the blade's own picture spinning along its flight, on its gold glow.
func (g *orbitGame) drawComets(d *core.Drawing, p projection, alpha float64) {
	v := g.run.view
	view := p.worldRect()
	z := float32(p.zoom)
	spin := g.playClock.Seconds() * 14
	if g.reduceMotion() {
		spin = 0
	}
	for i := range v.EffectCount() {
		ef := v.EffectAt(i)
		if ef.Kind != sim.EffectComet || !contains(view, ef.Pos.X, ef.Pos.Y, 60) {
			continue
		}
		x, y := lerp(ef.Prev, ef.Pos, alpha)
		vx, vy := p.toView(x, y)
		img := g.art.weapons[ef.Weapon]
		size := float32(ef.Radius*weaponArt[ef.Weapon].size) * z
		w := size
		if img.h > img.w {
			w = size * img.w / img.h
		}
		g.drawGlow(d, colorGold, x, y, vx, vy, size*1.9, 0.8)
		drawImage(d, img, vx, vy, w, float32(spin), false)
	}
}
