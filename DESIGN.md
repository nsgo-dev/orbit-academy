# 转转萌 Spinlings — design contract

An original top-down 2D arena survival game on an endless map. You walk a chibi hero around a soft candy-coloured world; weapons spin around you on their own. Monsters swarm in and other players (AI-controlled for now, playing by exactly the same rules) roam the same map. Weapons hit whatever they touch. Pickups lying around and dropped by the defeated make your weapons stronger or give you new kinds. Stay alive, grow your spinning arsenal, knock out rivals.

The art is chibi soft-toy / glossy gummy candy, pastel, bouncy and satisfying. Original names, characters and art; nothing from any existing game.

## Architecture

Three layers, so the rules can later run on a server with `netplay` + `gameserver` by only changing where inputs come from:

- `sim/` — the whole game rules, pure and deterministic. It may import the game layer's headless packages (`spawn`, `spatial`, `loot`, `random`, `math2d`) and `go.yaml.in/yaml/v3`; it must not import NSGo UI packages, sound, input or the view. `World.Step(inputs)` advances one fixed 1/60 s tick given one `Input` per player. Same seed + same inputs = same world, bit for bit.
- `bot/` — AI players. `bot.Think(view sim.View, id sim.PlayerID, mem *bot.Memory) sim.Input` decides an input from what that player could see (a radius around them), never from hidden state. Deterministic (its own `random.Stream` seeded from the player id).
- `main` package — the view: camera, rendering, juice, joystick and keyboard input, HUD, screens, sound, saves.

Tunables live in `sim/data.yaml` (embedded, `version: 1`, unknown fields refused, canonical round trip): weapons and their level tables, monsters, pickups and drop tables, danger tiers, bot settings. Code never hard-codes a balance number that belongs there.

## World

- Units: world units, 1 unit = 1 point at zoom 1. The game is landscape on every device. The camera shows about 420 world units of height on phones and 520 on tablets and desktops (zoom chosen from the view's height; the width follows the aspect ratio, so wider screens see more to the sides), centred on the human player with a little smoothing and look-ahead. The sim never assumes a screen: the caller passes the human's visible world rectangle each tick (`World.SetView(rect)`), and spawning outside the camera uses that rectangle.
- Endless map: the world is divided into 512 x 512 chunks generated on demand from `hash(seed, cx, cy)`: ground tint, decorations (flower bushes, rocks, mushrooms, puddles, small trees — decorations are visual only, nothing blocks movement), and 0–2 pickups per chunk. Chunks far from every player (> 3 chunks) are dropped from memory and regenerated identically when revisited, except that pickups already taken stay taken (track taken pickup ids per chunk).
- Danger tier = `floor(distance from origin / 1500)`, capped at 5. Higher tiers spawn tougher monsters, more of them, and better pickups. The ground tint shifts with tier (mint meadow → peach sand → lilac twilight) so players feel they are going somewhere.
- Bodies are circles. Player radius 14, monster radius by type. Use `spatial.Hash` for every proximity query (weapon hits, contacts, pickups, bot vision); no O(n²) loops over all entities.

## Players

- Every player (the human and each bot) has: position, velocity, HP (100, max 100), facing, up to 6 weapons, kills, a power score (sum of weapon levels), alive/dead, invulnerability ticks after spawning (2 s, drawn blinking), and a hit-flash timer.
- Movement: `Input{MoveX, MoveY}` in [-1, 1] (length clamped to 1), speed 130 u/s with acceleration 900 u/s² and friction 1200 u/s² for a soft, bouncy start/stop. Knockback adds to velocity.
- The human starts at the origin with one level-1 `star` weapon.
- Death: HP 0. The player bursts (confetti), drops a `loot` roll from its weapons (each owned weapon has a chance to drop as a weapon pickup of its type at level max(1, level-2), plus some candy), and is removed. A human's death ends the run (result screen: survival time, kills, best weapon, furthest tier). Dead bots are replaced (see Bots).

## Weapons

Weapons orbit their owner and deal damage on contact; they need no input. Each kind has levels 1–8 defined in `sim/data.yaml` (count, damage, orbit radius, angular speed, size, special fields). Hitting the same target again needs a per-weapon-item cooldown of 0.35 s for that target. Damage also applies knockback away from the owner.

| id | Name | Behaviour |
|---|---|---|
| `star` | 星星镖 | N small stars evenly spaced on a close orbit, fast spin. The starter weapon. |
| `bubble` | 泡泡圈 | Few big soft bubbles on a wide, slow orbit; low damage, strong knockback. |
| `yoyo` | 溜溜球 | Items whose orbit radius pulses in and out (sine), sweeping a ring band. |
| `lolly` | 棒棒糖锤 | One or two heavy lollipop hammers on a mid orbit, slow, high damage, small screen shake on hit. |
| `zap` | 雷雷云 | Little clouds orbiting slowly; every interval each cloud zaps the nearest enemy within range (chains to 1 + level/3 more targets). The only weapon that reaches beyond its orbit. |

Player versus player: weapons damage other players too. When a weapon item of one player touches a weapon item of another, both bounce: each weapon set reverses its spin for 0.25 s, both owners get a small knockback apart, a `Clash` event fires (a bright clang and sparks in the view). A player's own weapons never hit themselves.

## Monsters

Defined in `sim/data.yaml`: `blob` (scribble blob, slow, tanky), `jelly` (small fast jelly hopper), `shroom` (mushroom that charges after a wind-up), `puff` (marshmallow ghost that drifts through others), and a `bigblob` boss that appears every 3 minutes near the human player and splits into two blobs on death. Stats scale with the danger tier where they spawn.

- Spawning uses the game layer's `spawn.Director` with a document per tier: monsters appear just outside the human's camera (`RingPosition`), live count capped (start 30, up to 160), rate rising with time. Bots far from the human get a lighter local spawn so their part of the world is not empty.
- Monsters chase the nearest player within 520 units, otherwise wander. Contact deals their damage every 0.5 s. They separate softly from each other (spatial hash) so swarms look like a squishy crowd, not a single dot.
- On death: confetti pop and a `loot` roll from its table (mostly candy, sometimes a heart, rarely a weapon box). Monsters far from every player (> 1400 units) despawn silently.

## Pickups

Lying on the ground (bobbing), collected by touching (radius 22; a `magnet` widens it). Rolled with the game layer's `loot` package and seeded `random.Stream`s.

| id | Name | Effect |
|---|---|---|
| `candy` | 强化糖 | +1 level to a random owned weapon that is below 8 (if all are 8: +10 HP). |
| `box` | 武器礼盒 | 60%: a weapon kind you do not own at level 1 (if you have a free slot); otherwise +1 level to a random owned weapon. |
| `weapon:<id>` | dropped weapon | That kind at its level: if you own it, keep the higher level +1; else add it if a slot is free, otherwise +1 level to your lowest weapon. |
| `heart` | 爱心果 | +30 HP. |
| `magnet` | 磁铁 | For 10 s, pickups within 200 units fly to you. |

Every pickup emits an event the view turns into a pop, a floating label (icon and "+1", never long text) and a sound.

## Bots (other players)

- Keep about 8 bots alive within 2500 units of the human. A bot that dies or is left far behind is replaced after 3 s by a new bot spawned 900–1400 units from the human, outside the camera, with a weapon set scaled to the human's power ±30% and the local tier.
- Each bot has a name from a cute generated list (two syllables, e.g. 糖糖, 啾啾, 团子, 布丁), a skin (frog hood, bear hood, cat hood, bunny hood — pastel colours), and a personality mixing three drives: `farmer` (kills monsters, collects pickups), `hunter` (chases players weaker than itself), `coward` (flees players stronger than itself and low HP). Weights per personality in `sim/data.yaml`.
- Bots steer with simple scored targets (pickups, weak monsters, prey, threats) and some noise; they never see beyond 600 units and react with a delay (0.25 s) so they feel human, not perfect. They must be beatable early and dangerous only when much stronger.

## Feel

- Squash and stretch on everything that moves: walking bounce, a squish when hit, a pop-in overshoot when spawning, wobble on pickups.
- Hit flash, small bouncy damage numbers, confetti and sparkle bursts on kills (particles), a tiny screen shake for heavy hits and clashes (respect a "reduce motion" setting), coins-style pickup magnet arcs.
- Clear, juicy sounds: pop, boing, clang, sparkle, hurt squeak, level-up chime, and a cheerful looping theme.
- Light haptics on mobile for hits taken, clashes and level-ups if NSGo offers them; settings for sound, haptics and reduced motion are saved.

## Screens, layouts and devices

Landscape everywhere: the root scope requests `core.OrientationLandscape` on phones; tablets and desktop windows are landscape by layout (a desktop window can be resized to any aspect; below 4:3 the HUD uses the tablet layout, a portrait-shaped window still works and just shows more world vertically). Concept art for each layout is in the human's review folder; the rules below are the contract.

HUD is built with the game layer's `gameui` (anchors, safe area, `deviceClasses`) and checked by its reference-size layout check (phone 19.5:9 with notch, tablet 4:3, desktop 16:9, ultrawide 21:9). Every touch target is at least 44 pt. Text never overlaps the safe-area insets (camera notch on either long edge in phone landscape).

| | Phone (landscape) | Tablet | Desktop |
|---|---|---|---|
| Device class | coarse pointer, short side < 600 pt | coarse pointer, short side ≥ 600 pt | fine pointer |
| Camera height | 420 units | 520 units | 520 units |
| Timer and kills | top left, compact single row | top left, two badges | top left, two badges |
| Leaderboard | top right, collapsed: top 3 plus your rank; tap to expand to 5 | top right, 5 rows | right edge, slim 5-row column |
| Movement | floating joystick appearing where the left thumb lands in the left 45% of the screen | same, larger | WASD / arrows; gamepad left stick; optional hold left mouse button to walk toward the cursor |
| Weapon slots | compact row bottom centre-right, small icons with level pips, clear of the joystick | row bottom centre, larger | hotbar bottom centre with keycaps 1–6 (pressing shows that weapon's stats tooltip) and hover tooltips |
| Pause / settings | pause top right | pause top right | pause and settings top right; Esc pauses |
| Hints | none | none | a small WASD chip bottom left for the first run only |

Common to all:

- Title: logo text 转转萌 with bouncing letters around a spinning-star ring, a big squishy start button, settings (sound, haptics on touch devices, reduce motion), best scores.
- Play: name tag and HP bar above every player; damage numbers; an arrow at the screen edge pointing to the nearest weapon box off screen.
- Pause: resume, settings, quit to title; the world stops (fixed step not advanced).
- Result: survival time, kills, best weapon, furthest tier, best scores saved; retry and title buttons.
- Touch controls hide when a keyboard or gamepad is used and come back on the next touch (the game layer's `input` touch controls already do this).

## Tests

- `sim`: data round trip and unknown fields refused; each weapon's orbit positions and hit cooldown; PvP damage and clash; pickup effects for every case in the table; loot drops on death; chunk generation is deterministic and taken pickups stay taken; danger tiers; monster chase and contact; spawn caps; determinism (two runs of 3 minutes with the same seed and inputs are equal); a 10-minute soak with 160 monsters and 8 bots stays under a time budget per tick.
- `bot`: bots collect a nearby pickup, flee a much stronger player at low HP, chase a weaker one; a match of 8 bots runs 5 minutes without anyone stuck in place.
- View: headless tests drive the human with scripted inputs and check that HUD values follow the world; `gametest.RenderOps` renders the title, play at the start, a busy fight, a clash, pause and the result screen at phone landscape 844x390 (with a 47 pt notch inset on the left), tablet 1180x820 and desktop 1440x900 into PNGs for review, and the gameui layout check passes for every HUD.

## Resources (`resources/`, `assets/`)

Generated with EveryAPI (`gpt-image-2` images, ElevenLabs `music_v2_5` music, `eleven_text_to_sound_v2` effects), post-processed with ImageMagick and ffmpeg. One shared style prompt prefix. Characters and monsters are drawn in a top-down three-quarter view (seen from slightly above, facing the camera) so they sit naturally on the ground plane. No text in images.

- `resources/ground.jpg` — 512x512 seamless tileable soft grass, low contrast (tinted per tier in code).
- `resources/sprites/hero.png` and `bot_frog.png`, `bot_bear.png`, `bot_cat.png`, `bot_bunny.png` — chibi characters, transparent, about 256 px tall.
- `resources/sprites/blob.png`, `jelly.png`, `shroom.png`, `puff.png`, `bigblob.png` — monsters, transparent, max 384 px.
- `resources/sprites/w_star.png`, `w_bubble.png`, `w_yoyo.png`, `w_lolly.png`, `w_zap.png` — weapon items, transparent, max 192 px.
- `resources/sprites/p_candy.png`, `p_box.png`, `p_heart.png`, `p_magnet.png` — pickups, transparent, max 192 px.
- `resources/sprites/d_flowers.png`, `d_rock.png`, `d_mushroom.png`, `d_puddle.png`, `d_tree.png` — decorations, transparent, max 384 px.
- `resources/audio/theme.m4a` (cheerful loop, 60–90 s, ≤ 1.5 MB) and short wavs: `hit.wav`, `pop.wav`, `clang.wav`, `pickup.wav`, `levelup.wav`, `hurt.wav`, `zap.wav`, `boing.wav`, `lose.wav` (16-bit mono, ≤ 1.5 s, normalized).
- `assets/Icon.png` — 1024x1024 opaque app icon: the hero with a ring of stars.
- `resources/CREDITS.md` — model, prompt and post-processing per file.
- Budget: `resources/` under 10 MB.
