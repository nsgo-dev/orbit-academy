package view

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

const (
	// offerGuard is how long after an offer opens its cards take no choice, so a key, a button or a tap meant for the run does not take a card unseen.
	offerGuard = 350 * time.Millisecond
	// offerIntro is how long the offer rises into place; with reduce motion it shows at once.
	offerIntro = 220 * time.Millisecond
	// offerTime is how long an offer waits for a choice once its guard is over before it takes its recommended card itself (sim.RecommendedCard), and offerWarn the last stretch of it, where the bar turns warm and ticks each second.
	offerTime = 8 * time.Second
	offerWarn = 3 * time.Second
)

// colorOfferWarm is the countdown bar's colour in its last offerWarn.
var colorOfferWarm = core.RGB(0xff8a5c)

// offerShowing reports whether the hero's first offer waits for a choice: the run stands still under the offer screen until they take a card. It does not show once the run is lost or won, nor in the step that carries the choice just made.
func (g *orbitGame) offerShowing() bool {
	if g.screen != screenPlay || g.run == nil || g.offerChoice != 0 || g.run.world.Over() || g.run.world.Won() {
		return false
	}
	h, ok := g.run.view.Player(g.run.human)
	return ok && h.Alive && h.NumOffers > 0
}

// followOffer notices an offer opening: it notes the time for the guard and the rise, fills in the cards for screen readers and drops the input held for the run.
func (g *orbitGame) followOffer() {
	if g.autoOffers && g.offerShowing() {
		g.offerChoice = 1
	}
	open := g.offerShowing()
	if open && !g.offerOpen {
		g.offerAt, g.offerShown = g.clock, 0
		g.offerUntimed = g.untimedOffers()
		g.ui.offer.Root.ClearFocus()
		g.syncOffer()
		g.clearInput()
	}
	g.offerOpen = open
}

// untimedOffers reports whether offers wait for a choice however long it takes: while a screen reader runs, as reading the cards out takes longer than any countdown would fairly give (WCAG 2.2.1).
func (g *orbitGame) untimedOffers() bool { return g.cx.Env().ScreenReader() }

// offerLeft is how long the offer on show waits before it takes its recommended card: the whole offerTime through the guard, then less for every step it shows with the run not paused.
func (g *orbitGame) offerLeft() time.Duration {
	return min(offerTime, max(0, offerTime+offerGuard-g.offerShown))
}

// offerSecondsLeft is offerLeft in whole seconds, rounded up, as the countdown shows it.
func offerSecondsLeft(left time.Duration) int { return int((left + time.Second - 1) / time.Second) }

// countOffer runs the countdown of the offer on show for one step dt while the run is not paused: a soft tick each second of its last offerWarn, and its recommended card taken, as a press would take it, when it runs out. Under a screen reader it does not run (untimedOffers).
func (g *orbitGame) countOffer(dt time.Duration) {
	if !g.offerShowing() || g.paused {
		return
	}
	if untimed := g.untimedOffers(); untimed != g.offerUntimed {
		g.offerUntimed = untimed
		g.syncOffer()
	}
	if g.offerUntimed {
		return
	}
	before := offerSecondsLeft(g.offerLeft())
	g.offerShown += dt
	left := g.offerLeft()
	if s := offerSecondsLeft(left); s < before && s > 0 && time.Duration(s)*time.Second <= offerWarn {
		g.sounds.play(sfxTick, 0.8)
	}
	if left == 0 {
		h, _ := g.run.view.Player(g.run.human)
		g.chooseOffer(sim.RecommendedCard(h))
	}
}

// chooseOffer takes card n (from 1) of the hero's first offer: the next step carries it to the world as Input.Choice.
func (g *orbitGame) chooseOffer(n int) {
	if !g.offerShowing() || g.paused || g.clock-g.offerAt < offerGuard {
		return
	}
	h, _ := g.run.view.Player(g.run.human)
	if n < 1 || n > h.Offers[0].NumCards {
		return
	}
	g.offerChoice = n
	g.offerOpen = false
	g.ui.offer.Root.ClearFocus()
	g.clearInput()
	g.touch.Wake()
}

// offerCardID is the id of card i (from 0) of the offer screen in the current device class.
func (g *orbitGame) offerCardID(i int) string { return g.ui.hudID(fmt.Sprintf("offer_%d", i+1)) }

// offerCard is what one card of an offer shows: its picture, its name, the change it makes (a new weapon, a level, a stack) and a line on what it does.
type offerCard struct {
	img                  imageRef
	name, change, effect string
}

// describeCard says what card c offers a hero h.
func (g *orbitGame) describeCard(h sim.PlayerState, c sim.OfferCard) offerCard {
	t := g.ui.t
	switch c.Kind {
	case sim.OfferWeapon:
		return offerCard{img: g.art.weapons[c.Weapon], name: g.ui.weaponName(g.data, c.Weapon), change: t("offer.new"), effect: t("offer.weapon." + c.Weapon.String())}
	case sim.OfferLevel:
		from := h.Level(c.Weapon)
		to := min(from+1, sim.MaxLevel)
		a, b := g.data.Stats(sim.WeaponState{Kind: c.Weapon, Level: from}, h.Boosts), g.data.Stats(sim.WeaponState{Kind: c.Weapon, Level: to}, h.Boosts)
		effect := t("offer.damage", l10n.Param("from", int(math.Round(a.Damage))), l10n.Param("to", int(math.Round(b.Damage))))
		if b.Count != a.Count {
			effect = t("offer.count", l10n.Param("from", a.Count), l10n.Param("to", b.Count))
		}
		return offerCard{img: g.art.weapons[c.Weapon], name: g.ui.weaponName(g.data, c.Weapon), change: t("offer.level", l10n.Param("from", from), l10n.Param("to", to)), effect: effect}
	case sim.OfferBoost, sim.OfferPassive:
		n := 0
		if b, ok := c.Pickup.Boost(); ok {
			n = h.Boosts[b]
		} else if k, ok := c.Pickup.Passive(); ok {
			n = h.Passives[k]
		}
		effect, _ := g.stackText(c.Pickup, n+1)
		return offerCard{img: g.art.pickups[c.Pickup], name: t("pickup." + c.Pickup.String()), change: t("offer.stack", l10n.Param("from", n), l10n.Param("to", n+1)), effect: effect}
	}
	return offerCard{img: g.art.pickups[sim.PickupHeart], name: t("offer.healName"), change: t("offer.heal", l10n.Param("hp", int(math.Round(g.data.Pickups.Offers.Heal)))), effect: t("offer.healEffect")}
}

// syncOffer fills the offer screen's cards from the hero's first offer: each card's text is what a screen reader says for it, and the cards the offer does not have hide.
func (g *orbitGame) syncOffer() {
	h, ok := g.run.view.Player(g.run.human)
	if !ok || h.NumOffers == 0 {
		return
	}
	o := h.Offers[0]
	rec := sim.RecommendedCard(h)
	for i := range sim.OfferCards {
		text := ""
		if i < o.NumCards {
			c := g.describeCard(h, o.Cards[i])
			text = g.ui.t("offer.card", l10n.Param("name", c.name), l10n.Param("change", c.change), l10n.Param("effect", c.effect))
			if i+1 == rec {
				text = g.ui.t("offer.recommendedCard", l10n.Param("card", text))
			}
		}
		// Every device class's copy, so a window resized across classes while the offer shows reads the same cards.
		for _, class := range offerClasses {
			if b := button(g.ui.offer, fmt.Sprintf("offer_%s_%d", class, i+1)); b != nil {
				b.Hidden, b.Text = i >= o.NumCards, text
			}
		}
	}
	// The countdown's row draws its bar and says nothing, or says the offer waits where it does not count down.
	timer := ""
	if g.offerUntimed {
		timer = g.ui.t("offer.untimed")
	}
	for _, class := range offerClasses {
		if l := label(g.ui.offer, "offer_"+class+"_timer"); l != nil {
			l.Text = timer
		}
	}
}

// offerClasses are the suffixes of the offer screen's per-class nodes.
var offerClasses = [...]string{"phone", "tablet", "desktop"}

// setupOffer makes the offer screen's buttons draw their cards and steps its focus round the cards with the arrows, the D-pad and the stick.
func (g *orbitGame) setupOffer() {
	for _, class := range offerClasses {
		var cards []gameui.Widget
		for i := range sim.OfferCards {
			b := button(g.ui.offer, fmt.Sprintf("offer_%s_%d", class, i+1))
			if b == nil {
				continue
			}
			b.TextDrawer = func(d *core.Drawing, p gameui.TextDrawParams) { g.drawOfferCard(d, p.Bounds, i) }
			b.FrameDrawer = func(d *core.Drawing, bounds core.Bounds, st gameui.WidgetState) {
				fill, edge := core.RGBA(0x1a2650, 0.96), colorGoldDeep.Faded(0.85)
				if st.Hovered || st.Focused {
					fill, edge = core.RGBA(0x243466, 0.98), colorGold
				}
				if st.Pressed {
					fill = mix(fill, colorNavy, 0.3)
				}
				x, y, w, h := float32(bounds.Origin.X), float32(bounds.Origin.Y), float32(bounds.Size.Width), float32(bounds.Size.Height)
				d.SetFillColor(fill).BeginPath().RoundRect(x, y, w, h, 14).Fill()
				d.SetStrokeColor(edge).SetLineWidth(1.5).BeginPath().RoundRect(x+0.75, y+0.75, w-1.5, h-1.5, 13.25).Stroke()
			}
			cards = append(cards, b)
		}
		if l := label(g.ui.offer, "offer_"+class+"_timer"); l != nil {
			l.TextAlign = core.TextAlignCenter
			l.DrawBackground = g.drawOfferTimer
		}
		n := len(cards)
		for i, w := range cards {
			prev, next := cards[(i-1+n)%n], cards[(i+1)%n]
			g.ui.offer.Navigator.SetOverrides(w, gameui.NavOverrides{Left: prev, Right: next, Up: prev, Down: next})
		}
	}
}

// drawOfferCard draws card i of the hero's first offer in bounds: its picture, its name, the change in gold and what it does, with the key that takes it in a corner where there are keys.
func (g *orbitGame) drawOfferCard(d *core.Drawing, bounds core.Bounds, i int) {
	h, ok := g.run.view.Player(g.run.human)
	if !ok || h.NumOffers == 0 || i >= h.Offers[0].NumCards {
		return
	}
	c := g.describeCard(h, h.Offers[0].Cards[i])
	x, y, w, ht := float32(bounds.Origin.X), float32(bounds.Origin.Y), float32(bounds.Size.Width), float32(bounds.Size.Height)
	cx := x + w/2
	scale := ht / 220
	icon := 70 * scale
	iw := icon
	if c.img.h > c.img.w {
		iw = icon * c.img.w / c.img.h
	}
	d.SetFillColor(core.RGBA(0x6ee7ff, 0.12)).BeginPath().Ellipse(cx, y+ht*0.27, icon*0.62, icon*0.62).Fill()
	drawImage(d, c.img, cx, y+ht*0.27, iw, 0, false)
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	textOutlined(d, c.name, cx, y+ht*0.56, core.Font{Size: core.Points(18 * scale), Weight: core.FontWeightBold}, colorWhite, colorNavy, 3)
	textOutlined(d, c.change, cx, y+ht*0.71, core.Font{Size: core.Points(15 * scale), Weight: core.FontWeightBold}, colorGold, colorNavy, 3)
	d.SetFillColor(core.RGB(0xc7d0e8))
	d.FillText(c.effect, cx, y+ht*0.85, core.Font{Size: core.Points(13 * scale), Weight: core.FontWeightSemibold})
	if i+1 == sim.RecommendedCard(h) {
		// The card the offer takes when its time runs out, marked from the start.
		text := g.ui.t("offer.recommended")
		font := core.Font{Size: core.Points(11 * scale), Weight: core.FontWeightBold}
		bh := 18 * scale
		bw := min(d.MeasureText(text, font)+12*scale, w-40*scale)
		font = fitFont(d, text, font, bw-12*scale)
		bx, by := x+w-8-bw, y+8
		d.SetFillColor(colorGold).BeginPath().RoundRect(bx, by, bw, bh, bh/2).Fill()
		d.SetFillColor(colorNavy)
		d.FillText(text, bx+bw/2, by+bh/2, font)
	}
	if !g.touchDevice() {
		// The key that takes the card, for keyboards.
		k := float32(20 * scale)
		d.SetStrokeColor(colorGoldDeep.Faded(0.7)).SetLineWidth(1).BeginPath().RoundRect(x+8, y+8, k, k, 5).Stroke()
		d.SetFillColor(colorGold)
		d.FillText(slotKeys[i], x+8+k/2, y+8+k/2, core.Font{Size: core.Points(12 * scale), Weight: core.FontWeightBold})
	}
}

// drawOfferTimer draws the countdown's row in bounds: a bar that drains from full to empty over offerTime with the seconds left at its end, gold and then warm for the last offerWarn. With reduce motion the bar stands still between whole seconds. Nothing shows where offers do not count down; the row's label says so instead.
func (g *orbitGame) drawOfferTimer(d *core.Drawing, bounds core.Bounds) {
	if g.offerUntimed || !g.offerShowing() {
		return
	}
	left := g.offerLeft()
	secs := offerSecondsLeft(left)
	frac := float32(left) / float32(offerTime)
	if g.reduceMotion() {
		frac = float32(time.Duration(secs)*time.Second) / float32(offerTime)
	}
	fill := colorGold
	if left <= offerWarn {
		fill = colorOfferWarm
	}
	x, y, w, h := float32(bounds.Origin.X), float32(bounds.Origin.Y), float32(bounds.Size.Width), float32(bounds.Size.Height)
	num := h * 1.6
	bar := min(6, h/2)
	bw := w - num
	by := y + (h-bar)/2
	d.SetFillColor(core.RGBA(0xffffff, 0.12)).BeginPath().RoundRect(x, by, bw, bar, bar/2).Fill()
	if fw := bw * frac; fw > 0 {
		d.SetFillColor(fill).BeginPath().RoundRect(x, by, max(fw, bar), bar, bar/2).Fill()
	}
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(fill)
	d.FillText(strconv.Itoa(secs), x+bw+num/2, y+h/2, core.Font{Size: core.Points(h * 0.85), Weight: core.FontWeightBold})
}

// drawOffer draws the offer screen over the still run, rising into place as it opens unless motion is reduced.
func (g *orbitGame) drawOffer(d *core.Drawing, bounds core.Bounds) {
	m := g.ui.offer
	k := float32(1)
	if !g.reduceMotion() {
		k = float32(min(1, float64(g.clock-g.offerAt)/float64(offerIntro)))
		k = 1 - (1-k)*(1-k)
	}
	d.Save()
	d.SetAlpha(k)
	d.Translate(0, (1-k)*18)
	m.Draw(d, bounds)
	d.Restore()
}
