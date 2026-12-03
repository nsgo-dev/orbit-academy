package view

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
)

// loadout is what a run starts with: for now, the chapter it plays. Retry starts the next run with the same one.
type loadout struct {
	Chapter int
}

// chapterCardID is the node id of chapter ch's card on the chapter menu.
func chapterCardID(ch int) string { return fmt.Sprintf("chapter_%d", ch+1) }

// chapterMenus returns both layouts of the chapter menu: side by side, and stacked for a phone held upright.
func (s *screens) chapterMenus() [2]*gameui.BuiltScreen { return s.layouts("chapter") }

// setupChapters makes the chapter menus' cards draw their chapter and steps the focus along the cards with the arrows, the D-pad and the stick, in the order they show. Side by side, left and right go round from the last card to the first, and up and down leave the cards for the buttons below them; stacked, up and down step from card to card, and down from the last card goes on to the buttons.
func (g *orbitGame) setupChapters() {
	for layout, m := range g.ui.chapterMenus() {
		var cards []gameui.Widget
		for ch := range g.data.Chapters {
			b := button(m, chapterCardID(ch))
			if b == nil {
				continue
			}
			b.TextDrawer = func(d *core.Drawing, p gameui.TextDrawParams) { g.drawChapterCard(d, p.Bounds, ch) }
			b.FrameDrawer = func(d *core.Drawing, bounds core.Bounds, st gameui.WidgetState) {
				g.drawChapterFrame(d, bounds, ch, st)
			}
			cards = append(cards, b)
		}
		n := len(cards)
		for i, w := range cards {
			if layout == 0 {
				m.Navigator.SetOverrides(w, gameui.NavOverrides{Left: cards[(i-1+n)%n], Right: cards[(i+1)%n]})
				continue
			}
			var o gameui.NavOverrides
			if i > 0 {
				o.Up = cards[i-1]
			}
			if i < n-1 {
				o.Down = cards[i+1]
			}
			m.Navigator.SetOverrides(w, o)
		}
	}
}

// openChapters shows the chapter menu over the title, the chosen chapter's set loading behind it and, the first time, the cards' grounds, and the hint about a chapter just opened the first time one is.
func (g *orbitGame) openChapters() {
	g.chapterOpen = true
	g.chapterHint = false
	for ch := 1; ch < len(g.data.Chapters); ch++ {
		if g.prof.unlocked(g.data, ch) && !g.prof.Hints.has(hintChapterUnlocked) {
			g.chapterHint = true
			g.prof.Hints |= 1 << hintChapterUnlocked
			g.saveProfile()
			break
		}
	}
	g.prefetchChapter(g.pick)
	if c := &g.load.cards; c.state == loadIdle && g.load.shared.state == loadReady {
		g.loadSet(c)
	}
	g.fillChapters()
	for _, m := range g.ui.chapterMenus() {
		m.Root.ClearFocus()
	}
	g.clearInput()
}

// closeChapters goes back from the chapter menu to the title, ending a start that waits.
func (g *orbitGame) closeChapters() {
	g.chapterOpen = false
	g.load.waitWorld = false
	g.fillStart()
	g.fillBest()
	g.ui.title.Root.ClearFocus()
	g.clearInput()
}

// chooseChapter chooses chapter ch on the chapter menu and starts loading its art; choosing the chosen chapter again starts it. A locked chapter cannot be chosen.
func (g *orbitGame) chooseChapter(ch int) {
	if ch < 0 || ch >= len(g.data.Chapters) || !g.prof.unlocked(g.data, ch) {
		return
	}
	if ch == g.pick {
		g.goChapter()
		return
	}
	g.pick = ch
	g.load.waitWorld = false
	g.prof.Chapter = g.data.ChapterIDs[ch]
	g.saveProfile()
	g.prefetchChapter(ch)
	g.fillChapters()
	g.fillBest()
	g.haptics.Selection()
}

// startChapter starts a run of the chosen chapter.
func (g *orbitGame) startChapter() {
	g.loadout = loadout{Chapter: g.pick}
	g.startRun()
}

// chapterLockedText says what opens chapter ch: clearing the chapter before it.
func (g *orbitGame) chapterLockedText(ch int) string {
	return g.ui.t("chapter.locked", l10n.Param("name", g.ui.chapterName(g.data, ch-1)))
}

// fillChapters writes the chapter menus: each card's name for screen readers, the hint about a chapter just opened, and the start button for the chosen chapter's set, disabled and reading its progress while it loads after a start, offering to try again when it failed.
func (g *orbitGame) fillChapters() {
	if g.ui.chapters == nil || len(g.load.chapters) == 0 {
		return
	}
	s := g.goSet()
	for _, m := range g.ui.chapterMenus() {
		for ch := range g.data.Chapters {
			b := button(m, chapterCardID(ch))
			if b == nil {
				continue
			}
			text := g.ui.t("chapter.number", l10n.Param("n", ch+1)) + " · " + g.ui.chapterName(g.data, ch) + " · " + g.ui.t("chapter.boss", l10n.Param("name", g.ui.monsterName(g.data, g.data.FinalBoss(ch))))
			if !g.prof.unlocked(g.data, ch) {
				text = g.ui.t("chapter.number", l10n.Param("n", ch+1)) + " · " + g.ui.chapterName(g.data, ch) + " · " + g.chapterLockedText(ch)
			}
			b.Text = text
		}
		if l := label(m, "chapter_hint"); l != nil {
			l.Hidden = !g.chapterHint
		}
		b := button(m, "chapter_go")
		switch {
		case !g.prof.unlocked(g.data, g.pick):
			b.Text, b.Disabled = g.chapterLockedText(g.pick), true
		case s.state == loadFailed:
			b.Text, b.Disabled = g.ui.t("title.retry"), false
		case g.load.waitWorld:
			b.Text, b.Disabled = g.ui.t("title.loading", l10n.Param("percent", setPercent(s))), true
		default:
			b.Text, b.Disabled = g.ui.t("title.start"), false
		}
	}
}

// chapterNodes marks the chapter cards for screen readers as the gold frame and the veil show them: the chosen chapter's card selected, with the hint that activating it again starts the run, and a locked chapter's card disabled.
func (g *orbitGame) chapterNodes(d *core.Drawing, start int) {
	for i := start; i < len(d.Nodes); i++ {
		n := &d.Nodes[i]
		for ch := range g.data.Chapters {
			if n.ID != chapterCardID(ch) {
				continue
			}
			n.Selected = ch == g.pick
			n.Disabled = !g.prof.unlocked(g.data, ch)
			if n.Selected && !n.Disabled {
				n.Hint = g.ui.t("title.start")
			}
		}
	}
}

// drawChapterFrame draws chapter ch's card: its ground as the background under a veil that keeps the words readable, dimmed when the chapter is locked, framed in gold when it is the chosen chapter and brighter under the focus or the pointer.
func (g *orbitGame) drawChapterFrame(d *core.Drawing, bounds core.Bounds, ch int, st gameui.WidgetState) {
	x, y, w, h := float32(bounds.Origin.X), float32(bounds.Origin.Y), float32(bounds.Size.Width), float32(bounds.Size.Height)
	const radius = 14
	d.Save()
	d.BeginPath().RoundRect(x, y, w, h, radius).Clip()
	side := max(w, h)
	d.DrawImageIn(g.art.ground.tile(ch), x+(w-side)/2, y+(h-side)/2, side, side)
	veil := core.RGBA(0x101a33, 0.55)
	switch {
	case !g.prof.unlocked(g.data, ch):
		veil = core.RGBA(0x070b1a, 0.82)
	case st.Hovered || st.Focused:
		veil = core.RGBA(0x101a33, 0.4)
	}
	if st.Pressed {
		veil = mix(veil, colorNavy, 0.3)
	}
	d.SetFillColor(veil).FillRect(x, y, w, h)
	d.Restore()
	edge, width := colorGoldDeep.Faded(0.6), float32(1.5)
	switch {
	case ch == g.pick:
		edge, width = colorGold, 3
	case st.Hovered || st.Focused:
		edge, width = colorGold, 2
	}
	d.SetStrokeColor(edge).SetLineWidth(width).BeginPath().RoundRect(x+width/2, y+width/2, w-width, h-width, radius-width/2).Stroke()
}

// drawChapterCard draws the words of chapter ch's card in bounds: its number, its name and its final boss, and its best run or that it is cleared; a locked chapter shows a lock and what opens it instead. A wide card (the stacked menu's) sets them a little smaller.
func (g *orbitGame) drawChapterCard(d *core.Drawing, bounds core.Bounds, ch int) {
	x, y, w, h := float32(bounds.Origin.X), float32(bounds.Origin.Y), float32(bounds.Size.Width), float32(bounds.Size.Height)
	cx := x + w/2
	scale := min(h/172, w/180)
	if w > h*1.5 {
		scale = h / 128
	}
	tw := w - 20*scale
	ui := g.ui
	font := func(size float32, weight core.FontWeight, text string) core.Font {
		return fitFont(d, text, core.Font{Size: core.Points(size * scale), Weight: weight}, tw)
	}
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	number := ui.t("chapter.number", l10n.Param("n", ch+1))
	name := ui.chapterName(g.data, ch)
	textOutlined(d, number, cx, y+h*0.17, font(13, core.FontWeightBold, number), colorGold, colorNavy, 3)
	textOutlined(d, name, cx, y+h*0.36, font(19, core.FontWeightBold, name), colorWhite, colorNavy, 3)
	if !g.prof.unlocked(g.data, ch) {
		drawLock(d, cx, y+h*0.6, 22*scale)
		locked := g.chapterLockedText(ch)
		cardLines(d, locked, cx, y+h*0.83, tw, core.Font{Size: core.Points(12 * scale), Weight: core.FontWeightSemibold}, core.RGB(0xc7d0e8))
		return
	}
	boss := ui.t("chapter.boss", l10n.Param("name", ui.monsterName(g.data, g.data.FinalBoss(ch))))
	cardLines(d, boss, cx, y+h*0.58, tw, core.Font{Size: core.Points(13 * scale), Weight: core.FontWeightSemibold}, core.RGB(0xe6ebf7))
	var line string
	color := core.RGB(0xc7d0e8)
	id := g.data.ChapterIDs[ch]
	switch best := g.prof.bestOf(id); {
	case g.prof.cleared(id):
		line, color = ui.t("chapter.cleared"), colorGold
		if len(best) > 0 {
			line += " · " + ui.t("result.bestPlain", l10n.Param("score", ui.num(best[0].Points)))
		}
	case len(best) > 0:
		line = ui.t("result.bestPlain", l10n.Param("score", ui.num(best[0].Points)))
	}
	if line != "" {
		textOutlined(d, line, cx, y+h*0.8, font(12, core.FontWeightSemibold, line), color, colorNavy, 3)
	}
}

// cardLines draws text centred on (x, y) in font, outlined, within width: on one line when it fits, else broken over two lines centred on y as the text engine breaks it, so a long translation keeps most of its size instead of shrinking to half of it on a small card.
func cardLines(d *core.Drawing, text string, x, y, width float32, font core.Font, color core.Color) {
	if d.MeasureText(text, font) <= width {
		textOutlined(d, text, x, y, font, color, colorNavy, 3)
		return
	}
	var lines []string
	// Text too long even for two lines is set a tenth smaller at a time, at most three times, before it falls back to one line made to fit.
	for range 4 {
		lines = lines[:0]
		for _, l := range d.WrapText(text, width, font) {
			if s := strings.TrimSpace(l.Text); s != "" {
				lines = append(lines, s)
			}
		}
		if len(lines) <= 2 {
			break
		}
		font.Size *= 0.9
	}
	if len(lines) != 2 {
		textOutlined(d, text, x, y, fitFont(d, text, font, width), color, colorNavy, 3)
		return
	}
	step := float32(font.Size) * 1.2
	for i, l := range lines {
		textOutlined(d, l, x, y+(float32(i)-0.5)*step, fitFont(d, l, font, width), color, colorNavy, 3)
	}
}

// drawLock draws a padlock centred at (x, y), size points tall.
func drawLock(d *core.Drawing, x, y, size float32) {
	bw, bh := size*0.78, size*0.58
	top := y - size/2 + size*0.42
	d.SetStrokeColor(colorGold).SetLineWidth(size*0.11).BeginPath().Arc(x, top, size*0.24, 3.14159, 0, false).Stroke()
	d.SetFillColor(colorGold).BeginPath().RoundRect(x-bw/2, top, bw, bh, size*0.1).Fill()
	d.SetFillColor(colorNavy).BeginPath().Ellipse(x, top+bh*0.45, size*0.07, size*0.07).Fill()
}
