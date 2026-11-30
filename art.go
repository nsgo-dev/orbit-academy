package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	_ "image/png"
	"time"

	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// atlasFS holds the Aseprite JSON of every animated atlas; the images themselves stay in resources/ and load as "asset:" URIs, so the binary does not carry them twice.
//
//go:embed resources/sprites/chars/*.json resources/sprites/monsters/*.json
var atlasFS embed.FS

// fxFS holds the three small white effect images, which the game tints itself: see fxImage.
//
//go:embed resources/sprites/fx/*.png
var fxFS embed.FS

// fxImage is a white effect image the game draws in many colours. Each colour is tinted once into pixels of its own and drawn untinted from then on, so a frame of hundreds of coloured sparks does not ask the platform to tint an image per draw.
type fxImage struct {
	white *image.RGBA
	w, h  float32
	tints map[core.Color]imageRef
}

// loadFx decodes the effect image at path under resources/.
func loadFx(path string) (*fxImage, error) {
	data, err := fxFS.ReadFile("resources/" + path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b := img.Bounds()
	white := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(white, white.Bounds(), img, b.Min, draw.Src)
	return &fxImage{white: white, w: float32(b.Dx()), h: float32(b.Dy()), tints: map[core.Color]imageRef{}}, nil
}

// tinted returns the image in colour c.
func (f *fxImage) tinted(c core.Color) imageRef {
	if ref, ok := f.tints[c]; ok {
		return ref
	}
	r, g, b, a := c.Components()
	out := image.NewRGBA(f.white.Rect)
	for i := 0; i+3 < len(out.Pix); i += 4 {
		// The source is premultiplied white, so its alpha is every channel's coverage.
		cov := float64(f.white.Pix[i+3]) * a
		out.Pix[i] = uint8(cov*r + 0.5)
		out.Pix[i+1] = uint8(cov*g + 0.5)
		out.Pix[i+2] = uint8(cov*b + 0.5)
		out.Pix[i+3] = uint8(cov + 0.5)
	}
	ref := imageRef{src: core.ImageSource{Pixels: out}, w: f.w, h: f.h}
	f.tints[c] = ref
	return ref
}

// imageRef is one image in resources/ with its size in pixels.
type imageRef struct {
	src  core.ImageSource
	w, h float32
}

// staticSizes are the pixel sizes of the single-image sprites, ground tiles and key art DESIGN.md lists, keyed by their path under resources/. TestStaticSizesMatchFiles checks them against the files.
var staticSizes = map[string][2]float32{
	"sprites/weapons/star.png":             {189, 192},
	"sprites/weapons/bubble.png":           {163, 192},
	"sprites/weapons/yoyo.png":             {191, 192},
	"sprites/weapons/lolly.png":            {192, 157},
	"sprites/weapons/zap.png":              {106, 192},
	"sprites/pickups/candy.png":            {97, 160},
	"sprites/pickups/box.png":              {160, 132},
	"sprites/pickups/heart.png":            {121, 160},
	"sprites/pickups/magnet.png":           {121, 160},
	"sprites/fx/spark.png":                 {81, 96},
	"sprites/fx/mote.png":                  {61, 64},
	"sprites/fx/ring.png":                  {128, 128},
	"sprites/decor/flowers_courtyard.png":  {384, 331},
	"sprites/decor/flowers_forest.png":     {384, 207},
	"sprites/decor/flowers_ruins.png":      {384, 230},
	"sprites/decor/rock_courtyard.png":     {375, 384},
	"sprites/decor/rock_forest.png":        {384, 319},
	"sprites/decor/rock_ruins.png":         {315, 384},
	"sprites/decor/mushroom_courtyard.png": {109, 384},
	"sprites/decor/mushroom_forest.png":    {384, 352},
	"sprites/decor/mushroom_ruins.png":     {178, 384},
	"sprites/decor/puddle_courtyard.png":   {384, 364},
	"sprites/decor/puddle_forest.png":      {384, 264},
	"sprites/decor/puddle_ruins.png":       {383, 384},
	"sprites/decor/tree_courtyard.png":     {325, 384},
	"sprites/decor/tree_forest.png":        {344, 384},
	"sprites/decor/tree_ruins.png":         {283, 384},
	"ground/courtyard.jpg":                 {512, 512},
	"sprites/chars/hero_portrait.png":      {256, 256},
	"ground/forest.jpg":                    {512, 512},
	"ground/ruins.jpg":                     {512, 512},
	"ui/title.jpg":                         {1920, 1080},
}

// areas are the three map areas, in the order of danger tiers: tiers 0-1 are the academy courtyard, 2-3 the enchanted forest, 4-5 the crystal ruins.
var areas = [3]string{"courtyard", "forest", "ruins"}

// areaOf returns the index in areas of the area a danger tier belongs to.
func areaOf(tier int) int { return min(max(tier, 0)/2, len(areas)-1) }

// decorKinds are the decoration ids of sim/data.yaml's chunk kinds that have art, each with its height in world units at scale 1 and whether it lies flat on the ground.
var decorKinds = map[string]struct {
	height float32
	flat   bool
}{
	"flowers":  {58, false},
	"rock":     {78, false},
	"mushroom": {96, false},
	"puddle":   {96, true},
	"tree":     {190, false},
}

// clip is one looping animation: its frames, all of one size, and how long each shows.
type clip struct {
	frames []sprite.Frame
	step   time.Duration
}

// at returns the frame the clip shows t into its loop.
func (c *clip) at(t time.Duration) sprite.Frame {
	if len(c.frames) == 0 {
		return sprite.Frame{}
	}
	return c.frames[int(t/c.step)%len(c.frames)]
}

// animated is an atlas with the clips the game plays from it.
type animated struct {
	src        core.ImageSource
	walk, idle clip
	// height is how tall the art is drawn, in world units, at the size the data gives the body.
	height float32
}

// art is every picture the game draws.
type art struct {
	chars    map[string]*animated
	monsters map[string]*animated
	weapons  [sim.NumWeaponKinds]imageRef
	pickups  [sim.NumPickupKinds]imageRef
	spark    *fxImage
	mote     *fxImage
	ring     *fxImage
	decor    map[string][3]imageRef
	ground   *ground
	title    imageRef
	portrait imageRef
}

// Frame pacing. The source videos play at their own speeds, and two walks (bot_frog and bot_bunny) step every 81 ms, which reads as frantic next to the others; every clip plays at a pace inside these bounds.
const (
	minWalkStep = 110 * time.Millisecond
	maxWalkStep = 150 * time.Millisecond
	minIdleStep = 110 * time.Millisecond
	maxIdleStep = 160 * time.Millisecond
	minMoveStep = 100 * time.Millisecond
	maxMoveStep = 170 * time.Millisecond
)

// charHeight is how tall a student is drawn, in world units: about two and a half body diameters, so a hero reads at phone zoom and the blades orbit close around them.
const charHeight = 74

// monsterHeights are how tall each monster is drawn, in world units, at its data radius.
var monsterHeights = map[string]float32{
	"blob":    58,
	"jelly":   54,
	"shroom":  68,
	"puff":    62,
	"bigblob": 170,
}

// loadImage returns the image at path under resources/ with its size from staticSizes.
func loadImage(path string) imageRef {
	size, ok := staticSizes[path]
	if !ok {
		panic(fmt.Sprintf("art: no size for %s", path))
	}
	return imageRef{src: core.Src("asset:" + path), w: size[0], h: size[1]}
}

// loadClip reads the frames of tag from an atlas and paces them between lo and hi.
func loadClip(a *sprite.Atlas, tag string, lo, hi time.Duration) (clip, error) {
	anim, ok := a.Animations[tag]
	if !ok || len(anim.Frames) == 0 {
		return clip{}, fmt.Errorf("no %q clip", tag)
	}
	c := clip{frames: make([]sprite.Frame, len(anim.Frames))}
	var total time.Duration
	for i, f := range anim.Frames {
		c.frames[i] = f.Frame
		total += f.Duration
	}
	c.step = min(max(total/time.Duration(len(anim.Frames)), lo), hi)
	return c, nil
}

// loadAnimated reads the atlas at path (under resources/, without its extension).
func loadAnimated(path string) (*sprite.Atlas, core.ImageSource, error) {
	data, err := atlasFS.ReadFile("resources/" + path + ".json")
	if err != nil {
		return nil, core.ImageSource{}, err
	}
	src := core.Src("asset:" + path + ".png")
	a, err := sprite.LoadAtlas(src, data)
	if err != nil {
		return nil, core.ImageSource{}, fmt.Errorf("%s: %w", path, err)
	}
	return a, src, nil
}

// loadArt loads every atlas and names every image the game draws, checking that each monster and decoration the data defines has art.
func loadArt(d *sim.Data) (*art, error) {
	a := &art{chars: map[string]*animated{}, monsters: map[string]*animated{}, decor: map[string][3]imageRef{}}
	skins := append([]string{"hero"}, d.Bots.Skins...)
	for _, skin := range skins {
		file := "sprites/chars/" + skin
		if skin != "hero" {
			file = "sprites/chars/bot_" + skin
		}
		atlas, src, err := loadAnimated(file)
		if err != nil {
			return nil, err
		}
		walk, err := loadClip(atlas, "walk", minWalkStep, maxWalkStep)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		idle, err := loadClip(atlas, "idle", minIdleStep, maxIdleStep)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		a.chars[skin] = &animated{src: src, walk: walk, idle: idle, height: charHeight}
	}
	for _, m := range d.Monsters {
		atlas, src, err := loadAnimated("sprites/monsters/" + m.ID)
		if err != nil {
			return nil, err
		}
		move, err := loadClip(atlas, "move", minMoveStep, maxMoveStep)
		if err != nil {
			return nil, fmt.Errorf("monster %s: %w", m.ID, err)
		}
		h, ok := monsterHeights[m.ID]
		if !ok {
			return nil, fmt.Errorf("monster %s has no drawn height", m.ID)
		}
		a.monsters[m.ID] = &animated{src: src, walk: move, idle: move, height: h}
	}
	for k := range sim.NumWeaponKinds {
		a.weapons[k] = loadImage("sprites/weapons/" + k.String() + ".png")
	}
	for k := range sim.NumPickupKinds {
		if k == sim.PickupWeapon {
			continue
		}
		a.pickups[k] = loadImage("sprites/pickups/" + k.String() + ".png")
	}
	for _, fx := range []struct {
		dst  **fxImage
		path string
	}{{&a.spark, "sprites/fx/spark.png"}, {&a.mote, "sprites/fx/mote.png"}, {&a.ring, "sprites/fx/ring.png"}} {
		f, err := loadFx(fx.path)
		if err != nil {
			return nil, err
		}
		*fx.dst = f
	}
	for _, k := range d.Chunks.Kinds {
		if _, ok := decorKinds[k.ID]; !ok {
			return nil, fmt.Errorf("decoration %s has no art", k.ID)
		}
		var set [3]imageRef
		for i, area := range areas {
			set[i] = loadImage("sprites/decor/" + k.ID + "_" + area + ".png")
		}
		a.decor[k.ID] = set
	}
	gr, err := loadGround(d.World.TierDistance)
	if err != nil {
		return nil, err
	}
	a.ground = gr
	a.title = loadImage("ui/title.jpg")
	a.portrait = loadImage("sprites/chars/hero_portrait.png")
	return a, nil
}
