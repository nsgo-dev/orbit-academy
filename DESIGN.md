# 弹弹涂鸦 Doodlings — design contract

An original, cozy, stress-relief puzzle game. A chibi kid in a yellow raincoat walks across a soft candy-coloured world from left to right on their own. Obstacles block the path and grumpy scribble blobs wander in the way. The player draws a glyph with one stroke on the scene; the stroke turns into a wobbly line of jelly, is recognized as a shape, and pops into the matching little spirit at the obstacle it was drawn on. Clear the path using as little paint as possible.

The game is about feel: everything is round, squishy and bouncy, every action answers with squash and stretch, a pop and a few confetti bits. There is no timer and nothing punishes harshly.

Everything here (name, characters, art) is original. The art style is chibi soft-toy, not Chinese ink painting, not any existing game's look.

## Art direction

- Chibi / Q-style: big heads, small bodies, big shiny eyes, round silhouettes, no sharp corners anywhere.
- Material: soft glossy vinyl or gummy candy, like a designer toy or a jelly sweet: a gentle highlight on top, a soft darker rim at the bottom, subtle translucency for jelly things.
- Palette: pastel candy colours (strawberry pink, mint, lemon, sky blue, lilac, peach) on a light, airy background; the scribble blobs are the only dark things (soft charcoal purple), still cute and grumpy, never scary.
- Backgrounds: simple rounded hills, puffy clouds and soft gradients, lots of calm space; low detail so the sprites and strokes read clearly.
- No text or letters inside any image.

## Feel ("juice")

- Squash and stretch on everything that moves or is touched (spring-driven, overshoot then settle).
- The player's stroke renders as a thick glossy jelly tube in a pastel colour that wobbles while being drawn; on release it wiggles, then pops into the spirit with a scale overshoot, a pop sound and confetti, or, if not recognized, deflates with a sad squeak into a puddle that fades.
- Clearing an obstacle bursts it into confetti and stars with a bright pop; the kid does a little hop.
- Tapping (not dragging) a sprite or the kid makes it boing; this is just for fun and costs nothing.
- Light haptics on mobile for pop, boing and win, if the platform layer offers them; a setting turns haptics and sound off.

## Coordinates and timing

- The scene is a fixed logical space of 360 x 640 units, portrait, origin top left, y down. The view scales it uniformly to fit and fills the rest with the background's sky colour.
- The ground line is at y = 520. The kid's feet stand on it.
- The simulation steps at a fixed 60 Hz (`world.Step()` advances 1/60 s). No randomness in the simulation; the same inputs on the same ticks give the same result. Cosmetic effects (confetti) may use a seeded random source in the view.

## Shapes and spirits

Package `glyph` recognizes one stroke (finger down to finger up). Package `world` knows nothing about shapes; `main` maps a recognized shape to a spirit.

| `glyph.Shape` | How it is drawn | `world.Spirit` | Spirit | Clears |
|---|---|---|---|---|
| `Circle` | closed loop, either direction, any start point | `Water` | 水泡泡 a bubbly water drop | `fire` |
| `Line` | roughly horizontal straight line, either direction (within ±30°) | `Bridge` | 果冻桥 a springy jelly bridge | `gap` |
| `Zigzag` | 3 to 6 alternating segments, left to right or right to left | `Thunder` | 雷雷云 a tiny storm cloud | `blob` (one hit) |
| `Spiral` | at least 1.5 turns, either direction | `Bloom` | 花芽芽 a flower sprout | `bramble` |
| `Triangle` | closed three-cornered shape, point up | `Rock` | 石墩墩 a round rock buddy | `cliff` |
| `Vee` | a V: down then up, arms of similar length | `Wind` | 风啾啾 a puffy wind bird | `fog` |

`glyph.None` is a stroke that is not confidently any shape. It costs its paint and pops nothing.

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

Approach: a template matcher in the $1 / Protractor family (resample to 64 points, scale to a box, translate to the centroid, match against several templates per shape, including both directions and, for closed shapes, several start points), plus simple geometric features to break ties and reject: closure ratio for circle and triangle, corner count for triangle, zigzag and vee, accumulated turning angle for spiral, straightness and angle for line. Orientation matters for `Line` (horizontal), `Vee` (V not ^) and `Triangle` (point up); `Circle` and `Spiral` are rotation invariant. Be forgiving: this is a relaxing game, so a sloppy but clearly intended shape should be accepted.

Tests: seeded synthetic strokes for every shape with scale (30–300 units), translation, rotation jitter (±15°), point noise, uneven sampling and both directions, each recognized correctly at least 95% of the time; scribbles, dots, single taps and vertical lines return `None` at least 90% of the time. A confusion matrix printed with `t.Log`.

## Package world (`world/`)

Pure Go (may import `go.yaml.in/yaml/v3`, already in `go.mod`); no NSGo imports so it tests anywhere.

Levels live in `world/levels.yaml`, embedded with `//go:embed`. Schema (follow the style of the template's `levels.go`: a `version: 1` field, unknown fields refused, a canonical form that round-trips unchanged):

```yaml
version: 1
levels:
  - id: meadow-1             # stable kebab-case id, used as the save key
    name: 草地 · 第一步        # shown in the HUD
    page: meadow             # meadow | beach | forest | snow (selects the background)
    paint: 300               # paint budget
    stars: [120, 200]        # paint left needed for 2 and 3 stars
    hint: circle             # optional: a shape whose ghost guide is shown at the first obstacle
    obstacles:
      - {kind: fire, x: 150}
      - {kind: gap, x: 220, width: 50}
      - {kind: blob, x: 340, speed: 14, hp: 2, delay: 3}
```

Obstacle kinds: `fire`, `gap` (has `width`), `fog`, `bramble`, `cliff`, `blob` (has `speed` units/s, `hp`, `delay` seconds before it starts wandering left from `x`).

Rules:

- The kid starts at x = 20 and walks right at 32 units/s. They stop and wait 12 units before any uncleared blocking obstacle (`fire`, `fog`, `bramble`, `cliff` stop at `x - 12`; `gap` at its left edge `x - 12`) and walk on when it is cleared. Reaching x = 345 wins.
- A blob wanders left from `x` at `speed` after `delay`, passing through other obstacles, and stops at x = 40. If it comes within 14 units of the kid, both bounce apart: the kid is knocked back 36 units over 0.4 s (never behind x = 20) and sits dazed for 0.8 s, the blob is knocked back 36 units to the right and pauses 1 s. A `Bounce` event is emitted. A live blob blocks the kid: they cannot pass it. Each `Thunder` on it removes one hp; at 0 it pops.
- There is no timer.
- Paint: every stroke costs `ceil(path length / 8)` paint, recognized or not. A stroke that would cost more than the paint left is refused before it is cast (the view shows the jelly running dry). The level is lost (reason `out-of-paint`) when paint left is below the cheapest useful stroke (8 paint) and the path is not clear; the view offers an instant retry.
- Targeting: `Cast(spirit, at, cost)` picks the uncleared obstacle whose target point is nearest to `at` (the stroke's centroid) within 80 units. Target points: ground obstacles at `(x, 480)`, `gap` at `(x, 520)`, `fog` at `(x, 440)`, `cliff` at `(x, 470)`, a blob at its current position `(x, 490)`. If the spirit does not clear that obstacle's kind, or nothing is within range, the cast fizzles: paint is spent, nothing is cleared, and a `Fizzle` event is emitted with the reason (`wrong-spirit` or `no-target`).
- Clearing takes 0.5 s (`Clearing` state with progress 0..1), then `Cleared`; the kid treats an obstacle as passable only when `Cleared`.
- Stars on a win: 1, plus 1 for each threshold in `stars` that the paint left meets.

API (names are the contract; add helpers freely):

```go
type Spirit uint8 // Water, Bridge, Thunder, Bloom, Rock, Wind
type Vec struct{ X, Y float64 }
type Level struct { ID, Name, Page, Hint string; Paint float64; Stars [2]float64; Obstacles []ObstacleSpec }
func Levels() []Level                         // the embedded levels, parsed once; panics on a broken embed (tests guard it)
func ParseLevels(data []byte) ([]Level, error)
func MarshalLevels([]Level) ([]byte, error)   // canonical form
type World struct { /* exported read-only state for drawing */ }
func New(l Level) *World
func (w *World) Step()                         // 1/60 s
func (w *World) Cast(s Spirit, at Vec, cost float64) CastResult
func (w *World) CanAfford(cost float64) bool
func (w *World) Drain() []Event               // events since the last Drain: SpiritPopped, ObstacleCleared, BlobHit, BlobPopped, Bounce, Fizzle, KidStopped, KidWalking, Won, Lost
func (w *World) Status() Status               // Playing, Won, Lost (with Reason)
func (w *World) Stars() int
```

Exported state includes the kid (X, walking / waiting / knocked back / dazed, walk phase for a bounce animation), each obstacle (kind, X, width, hp, state, clearing progress, current blob X and its state), paint left and budget, elapsed ticks.

Levels: 12, ramping: meadow 1–3 teach fire/circle, gap/line, then both; beach 4–6 add fog/vee and the first blob/zigzag; forest 7–9 add bramble/spiral and cliff/triangle and two blobs; snow 10–12 combine everything with tighter paint. Every level must be winnable with 3 stars by a scripted solution, and the solutions live in `world/solutions_test.go` (a list of `(tick, spirit, at, cost)` per level id), run by a test. A test also checks that idling never wins and that wasting paint leads to `out-of-paint`.

## Resources (`resources/`, `assets/`)

Generated with EveryAPI (`gpt-image-2` for images, ElevenLabs `music_v2_5` for music and `eleven_text_to_sound_v2` for effects) and post-processed with ImageMagick/ffmpeg, following "Art direction" above. Use one shared style prefix in every image prompt so the set is consistent.

Exact files (the game code depends on these names):

- `resources/bg/meadow.jpg`, `beach.jpg`, `forest.jpg`, `snow.jpg` — 720x1280 portrait, soft and simple, the lower ~20% a plain rounded ground band where the ground line (y = 520/640 of the height) runs, no characters.
- `resources/sprites/kid.png` — the chibi kid in a yellow raincoat and boots, side view facing right, transparent, about 256 px tall.
- `resources/sprites/fire.png`, `fog.png`, `bramble.png`, `bramble_bloom.png`, `cliff.png`, `blob.png` (grumpy scribble blob), `blob_dizzy.png`, `bridge.png` (wide springy jelly bridge), `gap.png` (a rounded pit with soft edges) — transparent, trimmed, max 512 px on the long side.
- `resources/sprites/spirit_water.png`, `spirit_thunder.png`, `spirit_bloom.png`, `spirit_rock.png`, `spirit_wind.png` — the spirits from the table above as cute chibi toy creatures, transparent, max 384 px.
- `resources/sprites/star.png` — a puffy glossy star sticker. `resources/sprites/puddle.png` — a deflated pastel jelly puddle for fizzles. `resources/sprites/confetti.png` — a small sheet or single bit for particles (a soft rounded piece; tinted in code).
- `resources/audio/theme.m4a` — a light, happy, relaxing loop (marimba, ukulele, soft bells), 60–90 s, AAC ≤ 1.5 MB, seamless loop.
- `resources/audio/*.wav` short effects: `draw.wav` (soft squishy drag, loopable), `pop.wav`, `boing.wav`, `squeak.wav` (fizzle deflate), `thunder.wav` (cute tiny thunder), `splash.wav`, `whoosh.wav`, `bloom.wav`, `thud.wav` (soft rock), `win.wav`, `lose.wav` (gentle "aww") — 16-bit mono, ≤ 1.5 s each, normalized.
- `assets/Icon.png` — 1024x1024 app icon, opaque: the kid's face or a spirit, centred.
- `resources/CREDITS.md` — for each file: the model, the prompt, and the post-processing.

Budget: all of `resources/` under 10 MB.

## The game (`main` package)

Replaces the template's slide puzzle. Keeps its infrastructure: `game.Loop` at 60 Hz, `progress.go`-style saves (best stars per level id, sound and haptics settings), native HUD and bars from `ui.go`, `input.Actions` bindings in `game.yaml`, portrait orientation.

- Screens: title (the name "弹弹涂鸦" rendered with a rounded font, bouncing letters, a big squishy play button), level select (a vertical scroll of the 12 levels grouped by page, each a round bubble that boings when touched, with its stars), play, and a result card (win: stars drop in one by one with a bounce; out of paint: a gentle message and a big retry).
- Play: background for the page, ground band with pits, obstacles and blobs as sprites with idle breathing (subtle squash loop), the kid with a bouncy walk, a paint tube meter top left that squeezes as paint is used. While dragging, the stroke is drawn as a glossy jelly tube (width eases with speed, a highlight line along it, wobble); on release it is recognized, the cost is charged, and the spirit pops in over the target with overshoot, sound and confetti, or the stroke deflates into a puddle.
- Hints: on a level with `hint`, a dotted animated ghost of `glyph.Guide(hint)` is drawn near the first obstacle until the first successful cast.
- A legend button shows the six glyphs and their spirits.
- Pause, retry, back to levels. Keyboard: Esc pauses, R retries.
- Music loops on all screens, effects per event; sound and haptics toggles saved.
- Tests: headless tests drive whole levels through the view with recorded strokes (synthesized from `glyph.Guide` scaled into the scene) and check wins; `gametest.RenderOps` renders the title, level select, level 1 mid-stroke and a win card to PNGs for review.
