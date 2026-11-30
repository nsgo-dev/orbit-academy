# 墨灵 Moling — design contract

An original portrait puzzle-action game in Chinese ink-wash style. A small traveller with a lantern walks a hand scroll from left to right on their own. Obstacles block the path and ink demons come the other way. The player paints a glyph with a brush stroke on the scene; the stroke is recognized as a shape, and the matching ink spirit is summoned at the obstacle the stroke was painted on. Clear the path before the incense stick burns down, without being caught by a demon, using as little ink as possible.

Everything here (name, characters, art) is original. Do not copy the names, characters, art or levels of any existing game.

## Coordinates and timing

- The scene is a fixed logical space of 360 x 640 units, portrait, origin top left, y down. The view scales it uniformly to fit and letterboxes the rest with paper colour.
- The ground line is at y = 520. The traveller's feet stand on it.
- The simulation steps at a fixed 60 Hz (`world.Step()` advances 1/60 s). No randomness anywhere in the simulation; the same inputs on the same ticks give the same result.

## Shapes and spirits

Package `glyph` recognizes one stroke (a unistroke, finger down to finger up). Package `world` knows nothing about shapes; `main` maps a recognized shape to a spirit.

| `glyph.Shape` | How it is drawn | `world.Spirit` | Chinese name | Clears |
|---|---|---|---|---|
| `Circle` | closed loop, either direction, any start point | `Water` | 水灵 | `fire` |
| `Line` | roughly horizontal straight line, either direction (within ±30°) | `Bridge` | 虹桥 | `gap` |
| `Zigzag` | 3 to 6 alternating segments going left to right or right to left, like lightning | `Thunder` | 雷灵 | `demon` (one hit) |
| `Spiral` | at least 1.5 turns, either direction | `Spring` | 春灵 | `bramble` |
| `Triangle` | closed three-cornered shape, point up | `Mountain` | 山灵 | `cliff` |
| `Vee` | a V: down then up, two strokes of similar length | `Wind` | 风灵 | `fog` |

`glyph.None` is a stroke that is not confidently any shape. It costs its ink and summons nothing (a "墨散" ink splatter).

## Package glyph (`glyph/`)

Pure Go, no NSGo imports, no third-party dependencies.

```go
type Point struct{ X, Y float64 }
type Shape uint8
const ( None Shape = iota; Circle; Line; Zigzag; Spiral; Triangle; Vee )
func (s Shape) String() string            // "none", "circle", "line", "zigzag", "spiral", "triangle", "vee"
type Result struct { Shape Shape; Score float64 /* 0..1, higher is better */ }
func Recognize(stroke []Point) Result     // None for too short (< 24 units of path length), too few points (< 5), or low confidence
func Guide(s Shape) []Point               // a clean example stroke in a unit box [0,1]x[0,1], for drawing ghost hints
```

Approach: a template matcher in the $1 / Protractor family (resample to 64 points, scale to a box, translate to the centroid, match against several templates per shape, including both directions and, for closed shapes, several start points), plus simple geometric features to break ties and reject: closure ratio for circle and triangle, corner count for triangle, zigzag and vee, accumulated turning angle for spiral, straightness and angle for line. Orientation matters for `Line` (horizontal), `Vee` (V not ^) and `Triangle` (point up); `Circle` and `Spiral` are rotation invariant.

Tests: seeded synthetic strokes for every shape with scale (30–300 units), translation, rotation jitter (±15°), point noise, uneven sampling and both directions, each recognized correctly at least 95% of the time; scribbles, dots, single taps and vertical lines return `None` at least 90% of the time. A confusion matrix printed with `t.Log`.

## Package world (`world/`)

Pure Go (may import `go.yaml.in/yaml/v3`, already in `go.mod`); no NSGo imports so it tests anywhere.

Levels live in `world/levels.yaml`, embedded with `//go:embed`. Schema (follow the style of the template's `levels.go`: a `version: 1` field, unknown fields refused, a canonical form that round-trips unchanged):

```yaml
version: 1
levels:
  - id: spring-1             # stable kebab-case id, used as the save key
    name: 初春 · 溪畔          # shown in the HUD
    chapter: spring          # spring | summer | autumn | winter (selects the background)
    ink: 300                 # ink budget
    incense: 40              # seconds before the incense burns out
    stars: [120, 200]        # ink left needed for 2 and 3 stars
    hint: circle             # optional: a shape whose ghost guide is shown at the first obstacle
    obstacles:
      - {kind: fire, x: 150}
      - {kind: gap, x: 220, width: 50}
      - {kind: demon, x: 340, speed: 14, hp: 2, delay: 3}
```

Obstacle kinds: `fire`, `gap` (has `width`), `fog`, `bramble`, `cliff`, `demon` (has `speed` units/s, `hp`, `delay` seconds before it starts walking left from `x`).

Rules:

- The traveller starts at x = 20 and walks right at 32 units/s. They stop and wait 12 units before any uncleared blocking obstacle (`fire`, `fog`, `bramble`, `cliff` stop at `x - 12`; `gap` at its left edge `x - 12`), and walk on when it is cleared. Reaching x = 345 wins.
- A demon walks left from `x` at `speed` after `delay`; it passes through other obstacles. If it comes within 14 units of the traveller, the level is lost (reason `caught`). Each `Thunder` on it removes one hp; at 0 it dissolves.
- The incense burns for `incense` seconds; at 0 the level is lost (reason `incense`).
- Ink: every stroke costs `ceil(path length / 8)` ink, recognized or not. A stroke that would cost more than the ink left is refused before it is cast (the view shows the brush running dry). When ink reaches 0 and the path is not clear, the level is not lost by itself; the incense ends it.
- Targeting: `Cast(spirit, at, cost)` picks the uncleared obstacle whose target point is nearest to `at` (the stroke's centroid) within 80 units. Target points: ground obstacles at `(x, 480)`, `gap` at `(x, 520)`, `fog` at `(x, 440)`, `cliff` at `(x, 470)`, a demon at its current position `(x, 490)`. If the spirit does not clear that obstacle's kind, or no obstacle is within range, the cast fizzles: ink is spent, nothing is cleared, and a `Fizzle` event is emitted with the reason (`wrong-spirit` or `no-target`).
- Clearing takes 0.6 s of animation (`Clearing` state with progress 0..1), then `Cleared`; the traveller treats an obstacle as passable only when `Cleared`.
- Stars on a win: 1, plus 1 for each threshold in `stars` that the ink left meets.

API (names are the contract; add helpers freely):

```go
type Spirit uint8 // Water, Bridge, Thunder, Spring, Mountain, Wind
type Vec struct{ X, Y float64 }
type Level struct { ID, Name, Chapter, Hint string; Ink, Incense float64; Stars [2]float64; Obstacles []ObstacleSpec }
func Levels() []Level                         // the embedded levels, parsed once; panics on a broken embed (tests guard it)
func ParseLevels(data []byte) ([]Level, error)
func MarshalLevels([]Level) ([]byte, error)   // canonical form
type World struct { /* exported read-only state for drawing */ }
func New(l Level) *World
func (w *World) Step()                         // 1/60 s
func (w *World) Cast(s Spirit, at Vec, cost float64) CastResult
func (w *World) CanAfford(cost float64) bool
func (w *World) Drain() []Event               // events since the last Drain: SpiritSummoned, ObstacleCleared, DemonHit, DemonDissolved, Fizzle, TravellerStopped, TravellerWalking, Won, Lost
func (w *World) Status() Status               // Playing, Won, Lost (with Reason)
func (w *World) Stars() int
```

Exported state includes the traveller (X, walking or waiting, walk phase for a bob animation), each obstacle (kind, X, width, hp, state, clearing progress, current demon X), ink left and budget, incense left and total, elapsed ticks.

Levels: 12, ramping: spring 1–3 teach fire/circle, gap/line, then both; summer 4–6 add fog/vee and the first demon/zigzag; autumn 7–9 add bramble/spiral and cliff/triangle and two demons; winter 10–12 combine everything under tight incense and ink. Every level must be winnable with 3 stars by a scripted solution, and the solutions live in `world/solutions_test.go` (a list of `(tick, spirit, at, cost)` per level id), run by a test. A test also checks each level is lost by doing nothing.

## Resources (`resources/`, `assets/`)

Generated with EveryAPI (`gpt-image-2` for images, ElevenLabs `music_v2_5` for music) and post-processed with ImageMagick/ffmpeg. No text or Chinese characters inside any image (the model cannot draw them correctly). One consistent style: sumi-e / Chinese ink wash on warm rice paper, black and grey ink with sparse vermilion and muted indigo/teal accents, soft wet edges, generous empty space.

Exact files (the game code depends on these names):

- `resources/bg/spring.jpg`, `summer.jpg`, `autumn.jpg`, `winter.jpg` — 720x1280 portrait landscapes, the lower ~20% calm and plain where the ground line (y = 520/640 of the height) runs, no figures.
- `resources/paper.jpg` — 512x512 tileable rice paper.
- `resources/sprites/traveller.png` — a small traveller in a straw hat carrying a lantern, side view facing right, transparent, about 256 px tall.
- `resources/sprites/fire.png`, `fog.png`, `bramble.png`, `bramble_bloom.png`, `cliff.png`, `demon.png`, `bridge.png` (wide, horizontal ink bridge), `gap.png` (a dark ravine/stream cut) — transparent, trimmed, max 512 px on the long side.
- `resources/sprites/spirit_water.png`, `spirit_thunder.png`, `spirit_spring.png`, `spirit_mountain.png`, `spirit_wind.png` — the five summoned spirits as small ink creatures (koi-like water spirit, thunder drum beast, blossom sprite, stone tortoise, wind crane — all original designs), transparent, max 384 px.
- `resources/sprites/seal.png` — a blank red seal stamp (no characters), used for stars. `resources/sprites/splat.png` — an ink splatter for fizzles.
- `resources/audio/theme.m4a` — a calm looping guqin and xiao piece, 60–90 s, mono or stereo AAC ≤ 1.5 MB.
- `resources/audio/*.wav` short effects: `brush.wav`, `cast.wav`, `fizzle.wav`, `thunder.wav`, `water.wav`, `wind.wav`, `bloom.wav`, `stone.wav`, `win.wav`, `lose.wav` (16-bit mono, ≤ 1.5 s each, normalized).
- `assets/Icon.png` — 1024x1024 app icon, opaque.
- `resources/CREDITS.md` — for each file: the model, the prompt, and the post-processing.

Budget: all of `resources/` under 10 MB.

## The game (`main` package)

Replaces the template's slide puzzle. Keeps its infrastructure: `game.Loop` at 60 Hz, `progress.go`-style saves (best stars per level id), native HUD and bars from `ui.go`, `input.Actions` bindings in `game.yaml`, portrait orientation.

- Screens: title (logo text "墨灵" rendered with a font, a brush splash behind it, a "开卷" start button), level select (a vertical scroll of the 12 levels grouped by chapter with their seals), play, and a result card (win: seals stamped one by one; lose: the reason, retry).
- Play: background for the chapter, paper texture, ground ink line with gaps, obstacles and demons as sprites, the traveller with a walk bob, the incense stick top right burning down, an ink stone meter top left. While dragging, the stroke is drawn as a brush: width from speed (fast = thin), wet black ink, slightly ragged edges; on release it is recognized, the cost is charged, and either the spirit sprite appears over the target with a short tween and a sound, or the ink splatters. Strokes fade over ~0.8 s.
- Hints: on a level with `hint`, a faint animated ghost of `glyph.Guide(hint)` is painted near the first obstacle until the first successful cast.
- A legend button shows the six glyphs and their spirits.
- Pause, retry, back to levels. Keyboard: Esc pauses, R retries.
- Music loops on all screens, effects per event; respect a mute toggle that is saved.
- Tests: headless tests drive whole levels through the view with recorded strokes (synthesized from `glyph.Guide` scaled into the scene) and check wins; `gametest.RenderOps` renders the title, level select, level 1 mid-stroke and a win card to PNGs for review.
