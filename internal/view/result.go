package view

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// countUpSteps is how long the result's numbers take to count up from zero, in steps.
const countUpSteps = 72

// recordStinger is the new record's stinger, after the count-up: the level-up chime as a quick climb above the victory's fanfare (fifth, octave, the octave's major third), as the steps after the count-up each note starts on and its playback rate. It borrows the chime until the game has a sound of its own for a record.
var recordStinger = [...]struct {
	step int
	rate float32
}{{2, 1.5}, {10, 2}, {18, 2.52}}

// fillResult writes the finished run into the result screen: the title, the rank, the furthest area, what felled the hero (or the final boss they felled) and how the run compares to the best; the numbers then count up step by step (countResult).
func (g *orbitGame) fillResult() {
	r := g.run
	s, ui, h := r.result, g.ui, r.hero
	title := ui.t("result.title")
	if s.Cleared {
		title = ui.t("result.cleared")
	}
	label(ui.result, "result_title").Text = title
	rank := label(ui.result, "result_rank")
	rank.Hidden = h.RankOf == 0
	rank.Text = ui.t("result.rank", l10n.Param("rank", h.Rank), l10n.Param("of", h.RankOf))
	label(ui.result, "result_tier").Text = ui.t("result.tier", l10n.Param("area", ui.areaName(s.Tier)), l10n.Param("tier", s.Tier+1))
	killer := ""
	switch {
	case s.Cleared:
		killer = ui.t("result.slain", l10n.Param("name", ui.monsterName(g.data, g.data.FinalBoss())))
	case h.KilledBy.Kind == sim.RefPlayer:
		killer = ui.t("result.killer", l10n.Param("name", ui.botName(h.KilledBy.Name)))
	case h.KilledBy.Kind == sim.RefMonster:
		killer = ui.t("result.killer", l10n.Param("name", ui.monsterName(g.data, h.KilledBy.Monster)))
	}
	label(ui.result, "result_killer").Text = killer
	if row, ok := ui.result.Widget("result_killer_row").(*gameui.HBox); ok {
		row.Hidden = killer == ""
	}
	label(ui.result, "result_best").Text = g.bestText()
	g.countResult()
}

// bestText says how the run compares to the best: a new record by how much it beat the last one, or the best and how far short of it the run fell.
func (g *orbitGame) bestText() string {
	r, ui := g.run, g.ui
	s, best := r.result, g.prof.Best[0]
	switch {
	case r.newBest && r.hadBest && s.Points > r.before.Points:
		return ui.t("result.newBestBy", l10n.Param("diff", ui.num(s.Points-r.before.Points)))
	case r.newBest:
		return ui.t("result.newBest")
	case best.Cleared && !s.Cleared:
		return ui.t("result.bestCleared", l10n.Param("score", ui.num(best.Points)))
	case best.Points > s.Points:
		return ui.t("result.best", l10n.Param("score", ui.num(best.Points)), l10n.Param("diff", ui.num(best.Points-s.Points)))
	}
	return ui.t("result.bestPlain", l10n.Param("score", ui.num(best.Points)))
}

// countShare returns how far the result's numbers have counted up, from 0 to 1, easing out; at once with reduced motion.
func (g *orbitGame) countShare() float64 {
	if g.reduceMotion() || g.run.resultSteps >= countUpSteps {
		return 1
	}
	t := float64(g.run.resultSteps) / countUpSteps
	return 1 - math.Pow(1-t, 3)
}

// countResult writes the result's numbers as far as they have counted up: the score, the time and the monsters and students defeated.
func (g *orbitGame) countResult() {
	s, ui := g.run.result, g.ui
	k := g.countShare()
	part := func(n int) string { return ui.num(int(math.Round(float64(n) * k))) }
	label(ui.result, "result_score").Text = ui.t("result.score", l10n.Param("score", part(s.Points)))
	timeKey := "result.time"
	if s.Cleared {
		timeKey = "result.clearTime"
	}
	label(ui.result, "result_time").Text = ui.t(timeKey, l10n.Param("time", formatClock(float64(s.Ticks)*k/stepRate)))
	label(ui.result, "result_kills").Text = ui.t("result.kills", l10n.Param("kills", part(s.Kills)))
	label(ui.result, "result_knockouts").Text = ui.t("result.knockouts", l10n.Param("knockouts", part(s.Knockouts)))
}

// stepResult moves the result on one step: the numbers count up, and a new record then plays its stinger.
func (g *orbitGame) stepResult() {
	r := g.run
	if r == nil {
		return
	}
	r.resultSteps++
	if r.resultSteps <= countUpSteps+1 {
		g.countResult()
	}
	if !r.newBest {
		return
	}
	start := countUpSteps
	if g.reduceMotion() {
		start = 0
	}
	for _, n := range recordStinger {
		if r.resultSteps == start+n.step {
			g.sounds.play(sfxWin, n.rate)
		}
	}
}

// buildEntry is one thing a hero's build holds: a weapon with its level, or a stack of something that raises every weapon, with its count.
type buildEntry struct {
	img imageRef
	// text is what shows on the tile ("Lv3", "x2"); name is what a screen reader says ("星刃 Lv3").
	text, name string
	// maxed is set once it can go no higher, which shows in gold.
	maxed bool
	// group starts a new row: weapons are one group, the player-wide stacks another.
	group int
}

// buildEntries lists what a hero holds: their weapons with their levels, then every player-wide stack held in PlayerState (the boosts, then the passive items), in their order. A new kind of player-wide stack in PlayerState shows by adding its entries here as a further group.
func (g *orbitGame) buildEntries(h sim.PlayerState) []buildEntry {
	var es []buildEntry
	for _, wp := range h.WeaponList() {
		es = append(es, buildEntry{
			img:   g.art.weapons[wp.Kind],
			text:  g.ui.t("hud.level", l10n.Param("level", wp.Level)),
			name:  g.ui.t("hud.weapon", l10n.Param("weapon", g.ui.weaponName(g.data, wp.Kind)), l10n.Param("level", wp.Level)),
			maxed: wp.Level >= sim.MaxLevel,
		})
	}
	for b := sim.BoostKind(0); b < sim.NumBoostKinds; b++ {
		n := h.Boosts[b]
		if n <= 0 {
			continue
		}
		es = append(es, buildEntry{
			img:   g.art.pickups[sim.PickupMight+sim.PickupKind(b)],
			text:  fmt.Sprintf("x%d", n),
			name:  g.boostText(b, n),
			maxed: n >= g.data.Pickups.Boosts.Boost(b).Max,
			group: 1,
		})
	}
	for p := sim.PassiveKind(0); p < sim.NumPassiveKinds; p++ {
		n := h.Passives[p]
		if n <= 0 {
			continue
		}
		es = append(es, buildEntry{
			img:   g.art.pickups[sim.PickupVigor+sim.PickupKind(p)],
			text:  fmt.Sprintf("x%d", n),
			name:  g.passiveText(p, n),
			maxed: n >= g.data.Pickups.Passives.Passive(p).Max,
			group: 2,
		})
	}
	return es
}

// buildTileMax and buildGap are the largest tile of a build and the gap between two tiles, in points.
const (
	buildTileMax = 48
	buildGap     = 6
)

// buildLayout picks the largest tile, at most buildTileMax points, at which the entries fit in a box w by h points, each group starting a row of its own, and returns it with the columns a row holds.
func buildLayout(es []buildEntry, w, h float32) (tile float32, cols int) {
	for tile = buildTileMax; tile > 12; tile-- {
		cols = max(1, int((w+buildGap)/(tile+buildGap)))
		rows, n, group := 0, 0, -1
		for _, e := range es {
			if e.group != group || n == cols {
				rows++
				n = 0
				group = e.group
			}
			n++
		}
		if float32(rows)*(tile+buildGap)-buildGap <= h {
			return tile, cols
		}
	}
	return tile, max(1, int((w+buildGap)/(tile+buildGap)))
}

// drawBuild draws a hero's build into the screen node id of b: a tile per weapon with its picture and level, then a row of tiles for the player-wide stacks, each named for screen readers.
func (g *orbitGame) drawBuild(d *core.Drawing, b *gameui.BuiltScreen, id string, h sim.PlayerState) {
	w := b.Widget(id)
	if w == nil || w.Bounds().Size.Width <= 0 {
		return
	}
	bb := w.Bounds()
	const inset = 8
	bx, by := float32(bb.Origin.X)+inset, float32(bb.Origin.Y)+inset
	bw, bh := float32(bb.Size.Width)-2*inset, float32(bb.Size.Height)-2*inset
	es := g.buildEntries(h)
	tile, cols := buildLayout(es, bw, bh)
	x, y, n, group := bx, by, 0, -1
	for i, e := range es {
		if group < 0 {
			group = e.group
		} else if e.group != group || n == cols {
			x, y, n, group = bx, y+tile+buildGap, 0, e.group
		}
		g.drawBuildTile(d, e, x, y, tile)
		node := fmt.Sprintf("%s-%d", id, i)
		d.Node(core.CanvasNode{ID: node, TestID: node, Role: core.RoleText, Label: e.name,
			Bounds: core.Bounds{Origin: core.Point{X: core.Points(x), Y: core.Points(y)}, Size: core.Size{Width: core.Points(tile), Height: core.Points(tile)}}})
		x += tile + buildGap
		n++
	}
}

// drawBuildTile draws one build entry on a navy tile sz points square at (x, y): its picture above and its level or count below, gold once it is at its most.
func (g *orbitGame) drawBuildTile(d *core.Drawing, e buildEntry, x, y, sz float32) {
	edge := colorGoldDeep
	if e.maxed {
		edge = colorGold
	}
	d.SetFillColor(colorNavyPanel).BeginPath().RoundRect(x, y, sz, sz, 8).Fill()
	d.SetStrokeColor(edge).SetLineWidth(1.25).BeginPath().RoundRect(x+0.6, y+0.6, sz-1.2, sz-1.2, 7.4).Stroke()
	icon := sz * 0.56
	iw := icon
	if e.img.h > e.img.w {
		iw = icon * e.img.w / e.img.h
	}
	drawImage(d, e.img, x+sz/2, y+sz*0.4, iw, 0, false)
	color := colorWhite
	if e.maxed {
		color = colorGold
	}
	font := core.Font{Size: core.Points(max(10, sz*0.26)), Weight: core.FontWeightBold}
	d.SetTextAlign(core.TextAlignCenter)
	d.SetTextBaseline(core.BaselineMiddle)
	textOutlined(d, e.text, x+sz/2, y+sz-float32(font.Size)*0.55-2, font, color, colorNavy, 3)
}

// drawKiller draws what the result names in its killer row's picture: the portrait of the student who felled the hero, or the monster that did, or for a clear the final boss the hero felled.
func (g *orbitGame) drawKiller(d *core.Drawing) {
	r := g.run
	w := g.ui.result.Widget("result_killer_pic")
	row, _ := g.ui.result.Widget("result_killer_row").(*gameui.HBox)
	if w == nil || row == nil || row.Hidden || w.Bounds().Size.Width <= 0 {
		return
	}
	b := w.Bounds()
	x, y, sz := float32(b.Origin.X), float32(b.Origin.Y), float32(b.Size.Width)
	cx, cy, rad := x+sz/2, y+sz/2, sz/2
	k := r.hero.KilledBy
	monster, student := sim.MonsterKind(0), ""
	switch {
	case r.result.Cleared:
		monster = g.data.FinalBoss()
	case k.Kind == sim.RefPlayer:
		student = k.Skin
	case k.Kind == sim.RefMonster:
		monster = k.Monster
	}
	d.Save()
	d.BeginPath().Ellipse(cx, cy, rad-1, rad-1).Clip()
	if student != "" {
		if img, ok := g.art.portraits[student]; ok {
			// The portrait's face sits in its upper half: show the head and shoulders, a little larger than the circle.
			s := sz * 1.25
			d.DrawImageIn(img.src, cx-s/2, y-sz*0.06, s, s)
		}
	} else {
		a := g.art.monsters[g.data.Monsters[monster].ID]
		if f := a.walk.at(0); f.Height > 0 {
			scale := min(sz*0.86/f.Width, sz*0.86/f.Height)
			drawArtFrame(d, a, f, cx, y+sz*0.93, scale, scale, 0)
		}
	}
	d.Restore()
	edge := colorGoldDeep
	if student == "" {
		edge = core.RGB(0xc0407a)
	}
	d.SetStrokeColor(edge).SetLineWidth(1.5).BeginPath().Ellipse(cx, cy, rad-0.75, rad-0.75).Stroke()
}
