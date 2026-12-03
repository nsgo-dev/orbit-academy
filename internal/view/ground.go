package view

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/sim"
)

// groundTexels is the side of a ground texture, in pixels.
const groundTexels = 512

// groundTile is the side of a ground texture tile in world units. A texture spread over a whole 512-unit chunk drew flagstones taller than a student; at this size a stone, a grass tuft or a ruin brick sits at a believable scale beside a 74-unit character.
const groundTile = 256

// groundTexel is the side of one ground texture pixel in world units.
const groundTexel = float64(groundTile) / groundTexels

// groundBlend is how wide, in world units, the band is where one area's ground fades into the next.
const groundBlend = 640

// groundBakesPerFrame is how many border tiles the ground bakes in one frame. A bake takes about a millisecond and a mebibyte, and a view that first meets a border on an ultrawide monitor needs a dozen of them, which baked at once stalled a frame for tens of milliseconds.
const groundBakesPerFrame = 1

// groundMargin is how many tiles beyond the view, all round, the ground bakes ahead, so a walking player finds the border tiles baked before they come into view.
const groundMargin = 1

// groundKeep is how long, in seconds of the view's clock, the ground keeps a baked tile it has neither drawn nor baked ahead, so walking back over a border soon after does not bake it again.
const groundKeep = 1.0

// groundFade is how long, in seconds, a border tile that came into view before it was baked takes to fade in over the plain ground drawn in its place.
const groundFade = 0.25

// groundAverage is the average colour of each area's ground texture, by area, as 0xRRGGBB: the ground draws an area's tiles in it until the texture has loaded with the world's asset set. TestGroundAveragesMatchFiles checks them against the files.
var groundAverage = [sim.NumAreas]uint32{0xf3eae3, 0xabc679, 0xc0c7df}

// ground draws the tiled ground of the three areas, with the tiles that an area border crosses baked into pixels that fade from one area into the next, a few a frame.
type ground struct {
	// asset is each area's texture file, which the world's asset set reads and decodes (loaded); tex is its pixels, nil until then; src is what a tile of the area draws, the texture or, until it has loaded, a pixel of its average colour.
	asset [sim.NumAreas]core.ImageSource
	tex   [sim.NumAreas]*image.RGBA
	src   [sim.NumAreas]core.ImageSource
	// edges are the distances from the origin where each area meets the next: the first tier of the next area (sim.Data.AreaStart).
	edges  [sim.NumAreas - 1]float64
	blends map[[2]int]*groundBlendTile
	// now is the view's clock, in seconds, of the frame being drawn; budget is how many tiles the frame may still bake.
	now    float64
	budget int
	// bakes counts every tile baked.
	bakes int
}

// groundBlendTile is one border tile: its baked pixels, empty until baked, and when it was wanted last.
type groundBlendTile struct {
	src  core.ImageSource
	used float64
	// late is set when the tile came into view before it was baked; it then fades in from baked, when it was.
	late  bool
	baked float64
	// area is the area the tile fades from into the next.
	area int
}

// newGround makes the ground for d's world, every area drawn in its average colour until its texture has loaded. The game decodes the textures itself, off the engine's goroutine as the world's asset set loads, so it can bake the tiles where one area fades into the next: the drawing API has no masks or image patterns, and a fade drawn as many translucent sub-rectangles leaves a visible grid.
func newGround(d *sim.Data) *ground {
	gr := &ground{blends: map[[2]int]*groundBlendTile{}}
	for i, area := range areas {
		gr.asset[i] = core.Src("asset:ground/" + area + ".jpg")
		gr.src[i] = core.ImageSource{Pixels: solidPixel(groundAverage[i])}
	}
	for i := range gr.edges {
		gr.edges[i] = float64(d.AreaStart(i+1)) * d.World.TierDistance
	}
	return gr
}

// solidPixel returns a one-pixel opaque image of the colour rgb, 0xRRGGBB.
func solidPixel(rgb uint32) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Pix[0], img.Pix[1], img.Pix[2], img.Pix[3] = uint8(rgb>>16), uint8(rgb>>8), uint8(rgb), 0xff
	return img
}

// area returns the area whose texture the file at uri is, or -1.
func (gr *ground) area(uri string) int {
	for i, src := range gr.asset {
		if src.URI == uri {
			return i
		}
	}
	return -1
}

// checkGround returns img, a decoded ground texture, after checking that it is groundTexels square.
func checkGround(img *image.RGBA) (*image.RGBA, error) {
	if b := img.Bounds(); b.Dx() != groundTexels || b.Dy() != groundTexels {
		return nil, fmt.Errorf("the ground texture is %dx%d, not %dx%d", b.Dx(), b.Dy(), groundTexels, groundTexels)
	}
	return img, nil
}

// loaded makes area a draw its decoded texture img.
func (gr *ground) loaded(a int, img *image.RGBA) {
	gr.tex[a] = img
	gr.src[a] = core.ImageSource{Pixels: img}
}

// unload makes area a draw its average colour again and drops the border tiles baked from its texture.
func (gr *ground) unload(a int) {
	gr.tex[a] = nil
	gr.src[a] = core.ImageSource{Pixels: solidPixel(groundAverage[a])}
	for k, bt := range gr.blends {
		if bt.area == a || bt.area+1 == a {
			delete(gr.blends, k)
		}
	}
}

// mix returns the area the ground at distance dist from the origin belongs to and how much of the next area shows over it: 0 away from a border, rising smoothly to 1 across the band centred on it.
func (gr *ground) mix(dist float64) (int, float64) {
	a := 0
	for a < len(gr.edges) && dist >= gr.edges[a]+groundBlend/2 {
		a++
	}
	if a == len(gr.edges) {
		return a, 0
	}
	t := min(max((dist-gr.edges[a]+groundBlend/2)/groundBlend, 0), 1)
	return a, t * t * (3 - 2*t)
}

// begin starts a frame drawn at now seconds of the view's clock, with a fresh budget of bakes.
func (gr *ground) begin(now float64) {
	gr.now = now
	gr.budget = groundBakesPerFrame
}

// span returns the area the tile whose top-left corner is (tx, ty) tiles from the origin lies in, or the one it fades from into the next when border is set.
func (gr *ground) span(tx, ty int) (a int, border bool) {
	wx, wy := float64(tx*groundTile), float64(ty*groundTile)
	// The nearest and farthest points of the tile from the origin tell whether a border band crosses it. A band is narrower than the gap between two borders, so a tile meets one band at most.
	near := math.Hypot(max(0, wx, -(wx+groundTile)), max(0, wy, -(wy+groundTile)))
	far := math.Hypot(max(math.Abs(wx), math.Abs(wx+groundTile)), max(math.Abs(wy), math.Abs(wy+groundTile)))
	a, wNear := gr.mix(near)
	b, wFar := gr.mix(far)
	return a, a != b || wNear != 0 || wFar != 0
}

// plain returns the texture that stands in for border tile (tx, ty) until it is baked: the area that most of the tile's centre shows.
func (gr *ground) plain(tx, ty int) core.ImageSource {
	a, w := gr.mix(math.Hypot((float64(tx)+0.5)*groundTile, (float64(ty)+0.5)*groundTile))
	if w >= 0.5 {
		a++
	}
	return gr.src[a]
}

// tile returns what the ground draws for the tile whose top-left corner is (tx, ty) tiles from the origin: base, and over it blend at alpha when blend is not empty. A tile no border crosses is its area's texture. A border tile is its baked blend; until that is baked it is the plain texture of the area most of it shows, and the blend then fades in over that.
func (gr *ground) tile(tx, ty int) (base, blend core.ImageSource, alpha float32) {
	a, border := gr.span(tx, ty)
	if !border {
		return gr.src[a], core.ImageSource{}, 0
	}
	bt := gr.want(tx, ty, a)
	if bt.src.Pixels == nil {
		bt.late = true
		return gr.plain(tx, ty), core.ImageSource{}, 0
	}
	if bt.late {
		if t := (gr.now - bt.baked) / groundFade; t < 1 {
			return gr.plain(tx, ty), bt.src, float32(max(t, 0))
		}
		bt.late = false
	}
	return bt.src, core.ImageSource{}, 0
}

// ahead bakes the tile whose top-left corner is (tx, ty) tiles from the origin ahead of its coming into view, when a border crosses it and the frame's budget allows, and keeps it as long as it is wanted.
func (gr *ground) ahead(tx, ty int) {
	if a, border := gr.span(tx, ty); border {
		gr.want(tx, ty, a)
	}
}

// want returns border tile (tx, ty), which fades from area a into the next, marked as wanted now, baked when it was not, both areas' textures have loaded and the frame's budget allows.
func (gr *ground) want(tx, ty, a int) *groundBlendTile {
	key := [2]int{tx, ty}
	bt := gr.blends[key]
	if bt == nil {
		bt = &groundBlendTile{area: a}
		gr.blends[key] = bt
	}
	bt.used = gr.now
	if bt.src.Pixels == nil && gr.budget > 0 && gr.tex[a] != nil && gr.tex[a+1] != nil {
		gr.budget--
		gr.bakes++
		bt.src = core.ImageSource{Pixels: gr.bake(a, float64(tx*groundTile), float64(ty*groundTile))}
		bt.baked = gr.now
	}
	return bt
}

// bake mixes area a's texture with the next area's for the tile at world (wx, wy), pixel by pixel by the distance of each pixel's centre from the origin, so neighbouring tiles meet without a seam.
func (gr *ground) bake(a int, wx, wy float64) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, groundTexels, groundTexels))
	from, to := gr.tex[a].Pix, gr.tex[a+1].Pix
	lo, hi := gr.edges[a]-groundBlend/2, gr.edges[a]+groundBlend/2
	for y := range groundTexels {
		py := wy + (float64(y)+0.5)*groundTexel
		for x := range groundTexels {
			px := wx + (float64(x)+0.5)*groundTexel
			i := y*out.Stride + x*4
			d2 := px*px + py*py
			switch {
			case d2 <= lo*lo:
				copy(out.Pix[i:i+4], from[i:i+4])
			case d2 >= hi*hi:
				copy(out.Pix[i:i+4], to[i:i+4])
			default:
				t := (math.Sqrt(d2) - lo) / groundBlend
				w := t * t * (3 - 2*t)
				for c := range 3 {
					out.Pix[i+c] = uint8(float64(from[i+c])*(1-w) + float64(to[i+c])*w + 0.5)
				}
				out.Pix[i+3] = 0xff
			}
		}
	}
	return out
}

// evict ends a frame: it drops the border tiles neither drawn nor baked ahead for groundKeep seconds, so the ground holds the view's working set and not every tile a walk along a border has passed.
func (gr *ground) evict() {
	for k, bt := range gr.blends {
		if gr.now-bt.used > groundKeep {
			delete(gr.blends, k)
		}
	}
}
