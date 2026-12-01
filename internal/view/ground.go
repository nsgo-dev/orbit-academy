package view

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	"io/fs"
	"math"

	"github.com/nsgo-dev/nsgo/core"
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

// ground draws the tiled ground of the three areas, with the tiles that an area border crosses baked into pixels that fade from one area into the next, a few a frame.
type ground struct {
	tex [len(areas)]*image.RGBA
	src [len(areas)]core.ImageSource
	// edges are the distances from the origin where each area meets the next.
	edges  [len(areas) - 1]float64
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
}

// loadGround decodes the three ground textures from files; tierDistance places the area borders, every second tier. The game decodes them itself so it can bake the tiles where one area fades into the next: the drawing API has no masks or image patterns, and a fade drawn as many translucent sub-rectangles leaves a visible grid.
func loadGround(files fs.FS, tierDistance float64) (*ground, error) {
	gr := &ground{blends: map[[2]int]*groundBlendTile{}}
	for i, area := range areas {
		name := "resources/ground/" + area + ".jpg"
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if b := img.Bounds(); b.Dx() != groundTexels || b.Dy() != groundTexels {
			return nil, fmt.Errorf("%s is %dx%d, not %dx%d", name, b.Dx(), b.Dy(), groundTexels, groundTexels)
		}
		rgba := image.NewRGBA(image.Rect(0, 0, groundTexels, groundTexels))
		draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
		gr.tex[i] = rgba
		gr.src[i] = core.ImageSource{Pixels: rgba}
	}
	for i := range gr.edges {
		gr.edges[i] = float64(2*(i+1)) * tierDistance
	}
	return gr, nil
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

// want returns border tile (tx, ty), which fades from area a into the next, marked as wanted now, baked when it was not and the frame's budget allows.
func (gr *ground) want(tx, ty, a int) *groundBlendTile {
	key := [2]int{tx, ty}
	bt := gr.blends[key]
	if bt == nil {
		bt = &groundBlendTile{}
		gr.blends[key] = bt
	}
	bt.used = gr.now
	if bt.src.Pixels == nil && gr.budget > 0 {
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
