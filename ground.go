package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// groundFS holds the three ground textures. The game decodes them itself so it can bake the tiles where one area fades into the next: the drawing API has no masks or image patterns, and a fade drawn as many translucent sub-rectangles leaves a visible grid.
//
//go:embed resources/ground/*.jpg
var groundFS embed.FS

// groundTexels is the side of a ground texture, in pixels.
const groundTexels = 512

// groundTile is the side of a ground texture tile in world units. A texture spread over a whole 512-unit chunk drew flagstones taller than a student; at this size a stone, a grass tuft or a ruin brick sits at a believable scale beside a 74-unit character.
const groundTile = 256

// groundTexel is the side of one ground texture pixel in world units.
const groundTexel = float64(groundTile) / groundTexels

// groundBlend is how wide, in world units, the band is where one area's ground fades into the next.
const groundBlend = 640

// maxGroundBlends is how many baked border tiles the ground keeps; more than a screen's worth, so walking along a border does not bake the same tiles twice.
const maxGroundBlends = 48

// ground draws the tiled ground of the three areas, with the tiles that an area border crosses baked once into pixels that fade from one area into the next.
type ground struct {
	tex [len(areas)]*image.RGBA
	src [len(areas)]core.ImageSource
	// edges are the distances from the origin where each area meets the next.
	edges  [len(areas) - 1]float64
	blends map[[2]int]*groundBlendTile
	frame  uint64
}

// groundBlendTile is one baked border tile and the frame it was last drawn in.
type groundBlendTile struct {
	src   core.ImageSource
	drawn uint64
}

// loadGround decodes the ground textures; tierDistance places the area borders, every second tier.
func loadGround(tierDistance float64) (*ground, error) {
	gr := &ground{blends: map[[2]int]*groundBlendTile{}}
	for i, area := range areas {
		name := "resources/ground/" + area + ".jpg"
		data, err := groundFS.ReadFile(name)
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

// tile returns the image of the ground tile whose top-left corner is (tx, ty) tiles from the origin.
func (gr *ground) tile(tx, ty int) core.ImageSource {
	wx, wy := float64(tx*groundTile), float64(ty*groundTile)
	// The nearest and farthest points of the tile from the origin tell whether a border band crosses it. A band is narrower than the gap between two borders, so a tile meets one band at most.
	near := math.Hypot(max(0, wx, -(wx+groundTile)), max(0, wy, -(wy+groundTile)))
	far := math.Hypot(max(math.Abs(wx), math.Abs(wx+groundTile)), max(math.Abs(wy), math.Abs(wy+groundTile)))
	a, wNear := gr.mix(near)
	b, wFar := gr.mix(far)
	if a == b && wNear == 0 && wFar == 0 {
		return gr.src[a]
	}
	key := [2]int{tx, ty}
	bt, ok := gr.blends[key]
	if !ok {
		bt = &groundBlendTile{src: core.ImageSource{Pixels: gr.bake(a, wx, wy)}}
		gr.blends[key] = bt
	}
	bt.drawn = gr.frame
	return bt.src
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

// evict drops the baked tiles not drawn this frame once there are more than maxGroundBlends of them, then starts the next frame.
func (gr *ground) evict() {
	if len(gr.blends) > maxGroundBlends {
		for k, bt := range gr.blends {
			if bt.drawn != gr.frame {
				delete(gr.blends, k)
			}
		}
	}
	gr.frame++
}
