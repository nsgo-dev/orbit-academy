# 星环学院 Orbit Academy — design contract

The display name is 星环学院 / Orbit Academy; the repository and module are `nsgo-dev/orbit-academy`.

An original top-down 2D arena survival game on an endless map, in a bright anime fantasy style. You walk an academy mage through sunlit courtyards, enchanted woods and crystal ruins; enchanted weapons orbit you on their own. Monsters swarm in and other students (AI-controlled for now, playing by exactly the same rules) roam the same map. Weapons hit whatever they touch. Pickups lying around and dropped by the defeated make your weapons stronger or give you new kinds. Stay alive, grow your orbiting arsenal, knock out rivals.

Original names, characters and art; nothing from any existing game or franchise.

## Art direction

The approved target is concept `n4_academy` ("magic academy fantasy"): bright western-fantasy anime, sunny castle courtyards, magic circles, crystals, vivid blue-gold. In production it is executed as clean anime cel shading so it stays readable and consistent:

- Characters: original anime students with normal anime proportions (about 5-6 heads tall, never chibi, never childish), clean confident line art, flat cel shadows with one soft gradient, a crisp rim light. Drawn in a top-down three-quarter view (seen from slightly above, facing the camera), so they sit on the ground plane.
- Palette discipline, which is what keeps a 160-monster screen readable: the ground is light and neutral (cream stone, soft green grass, pale crystal-blue ruins); the player side is blue, white and gold; all monsters share one hue family (deep crimson to violet) so they read as "enemy" at a glance; pickups are gold or bright cyan; damage numbers are white/gold with a dark outline.
- Decoration is sparse: magic circles, crystals and statues appear as landmarks, not as wallpaper, so they never compete with weapon effects.
- Weapons and effects glow (additive light trails, sparks) and are the brightest things on screen after pickups.
- UI: dark navy panels with thin gold trim and rounded corners, white text, gold highlights, matching the concept.
- No text inside any generated image.

## Architecture

Three layers, so the rules can later run on a server with `netplay` + `gameserver` by only changing where inputs come from:

- `sim/` — the whole game rules, pure and deterministic. It may import the game layer's headless packages (`spawn`, `spatial`, `loot`, `random`, `math2d`) and `go.yaml.in/yaml/v3`; it must not import NSGo UI packages, sound, input or the view. `World.Step(inputs)` advances one fixed 1/60 s tick given one `Input` per player. Same seed + same inputs = same world, bit for bit.
- `bot/` — AI players. `bot.Think(view sim.View, id sim.PlayerID, mem *bot.Memory) sim.Input` decides an input from what that player could see (a radius around them), never from hidden state. Deterministic (its own `random.Stream` seeded from the player id).
- `internal/view/` — the view: camera, rendering, juice, joystick and keyboard input, HUD, screens, sound, saves. It is one package because the loop, the drawing and the HUD all work on the one `orbitGame` state; its only export is `Root(cx, project, files)`. It embeds nothing: it reads its data from the `fs.FS` it is given.
- `main` package, at the root — `main.go`, the parsed `game.yaml` (`project.go`) and `files.go`, which embeds the data the view reads as it starts (`ui/*.screen.yaml`, `ui/strings.zh-Hans.yaml`, `ui/controls.touch.yaml`, the atlases' JSON, `resources/ground/*.jpg`) and hands it to `view.Root`. `ui/`, `resources/`, `assets/`, `game.yaml` and `nsgo.yaml` stay at the root, where the game and NSGo tools expect them, and `go:embed` cannot reach a parent directory. The view's tests read the same files from the project directory, so they skip where it is not readable, as on a phone, a simulator or the web under `nsgo test -target`.

Tunables live in `sim/data.yaml` (embedded, `version: 1`, unknown fields refused, canonical round trip): weapons and their level tables, monsters, pickups and drop tables, danger tiers, bot settings. Code never hard-codes a balance number that belongs there.

## World

- Units: world units, 1 unit = 1 point at zoom 1. The game is landscape on every device. The camera shows about 420 world units of height on phones and 520 on tablets and desktops (zoom chosen from the view's height; the width follows the aspect ratio, so wider screens see more to the sides), centred on the human player with a little smoothing and look-ahead. The sim never assumes a screen: the view calls `World.SetView(rect)` before every `Step` with the human's visible world rectangle; the sim keeps that rectangle's size and its offset from the human (so camera look-ahead is respected and a missed call never leaves a stale absolute position), and spawning outside the camera uses it. Read `Events()` only after `Step`.
- Endless map: the world is divided into 512 x 512 chunks generated on demand from `hash(seed, cx, cy)`: ground tint, decorations (flower bushes, rocks, mushrooms, puddles, small trees — decorations are visual only, nothing blocks movement), and 0–2 pickups per chunk. Chunks far from every player (> 3 chunks) are dropped from memory and regenerated identically when revisited, except that pickups already taken stay taken (track taken pickup ids per chunk).
- Danger tier = `floor(distance from origin / 1500)`, capped at 5. Higher tiers spawn tougher monsters, more of them, and better pickups. The ground tint shifts with tier (mint meadow → peach sand → lilac twilight) so players feel they are going somewhere.
- Bodies are circles. Player radius 14, monster radius by type. Use `spatial.Hash` for every proximity query (weapon hits, contacts, pickups, bot vision); no O(n²) loops over all entities.

## Players

- Every player (the human and each bot) has: position, velocity, HP (100, max 100), facing, up to 6 weapons, kills (monsters defeated) and knockouts (students defeated) counted apart, a power score (sum of weapon levels, which sizes new bots), alive/dead, invulnerability ticks after spawning (2 s, drawn blinking), and a hit-flash timer.
- Movement: `Input{MoveX, MoveY}` in [-1, 1] (length clamped to 1), speed 130 u/s with acceleration 900 u/s² and friction 1200 u/s² for a soft, bouncy start/stop. Knockback adds to velocity.
- The human starts at the origin with one level-1 `star` weapon.
- Death: HP 0. The player bursts (confetti), drops a `loot` roll from its weapons (each owned weapon has a chance to drop as a weapon pickup of its type at level max(1, level-2), plus some candy), and is removed. It records what felled it (`KilledBy`: the student, by id with the name and skin they had, or the kind of monster) and its final place in the standings (`Rank` out of `RankOf`: the players still standing and itself, see Score). A human's death ends the run in a defeat (see the result screen). Dead bots are replaced (see Bots).

## Run goal

A run lasts 15 minutes (`run.lengthSeconds: 900` in `sim/data.yaml`). When they have passed, every spawn stops (the tier waves, the event timeline, whose boss still on its way is called off, and the local spawns around far bots) and the final boss, `run.finalBoss`, appears once near the human, just outside the camera. Defeating it while the hero stands wins the run: the sim emits `EventVictory`, dispels every other monster at once (each with an `EventKill` credited to no one, dropping nothing), and from then on nothing can hurt the human; `World.Won()` reports it next to `Over()`. A hero who falls first loses, even if the boss falls after.

The final boss is the eclipse colossus `colossus` (星蚀巨像): a rune golem grown to boss size that walks, winds up and charges. Unlike every other monster it grows with the danger tier it appears in but not with match time (its data is its strength at the run's end), it hunts the human from any distance and it never despawns. In the view it is drawn with the rune golem's atlas, larger, multiplied by a cold violet tint, over a code-drawn aura (a breathing violet glow, two gold rune circles turning against each other flat on the ground and a gold rim that shakes as it winds up), so it reads as a different, final threat; gold marks the exceptional enemies: only the elites (a gold rim) and the final boss wear it.

The victory plays for 3 s before the result: a gold "试炼通关！" banner, the music stops for a win stinger (the level-up chime played as a rising arpeggio: root, third, fifth, octave), confetti over the hero and in bursts around them, then the result. A cleared result says so in its title and time ("试炼通关", "通关时间 15:42") and paper confetti falls behind its panel (holding still with "reduce motion").

## Score

A run's score is its whole seconds survived, at most the run's length (a clear's time past 15:00 is spent on the final boss and adds nothing), times `score.pointsPerSecond` (10), times the multiplier of the furthest danger tier reached (`score.tierMultipliers`: 1, 1.5, 2, 2.5, 3, 4 for tiers 1 to 6), all in `sim/data.yaml` (`Data.RunScore`). Going further pays more than lasting longer near the academy: ten minutes in the crystal ruins outscore fifteen in the courtyard.

Every student has a score so far by the same rule (`World.Score`: their survival since they joined and their own furthest tier), and the standings rank by it, then by knockouts, then by kills, then by who joined first (`sim.RanksBefore`). The HUD's leaderboard shows these standings; a student's final place is fixed as their run ends (at their fall, and for the human at the victory too), out of everyone still standing and themselves.

Among the best runs a clear ranks above any loss, then the higher score, then the faster clear or the longer survival, then more students and monsters defeated.

## Weapons

Weapons orbit their owner and deal damage on contact; they need no input. Each kind has levels 1–8 defined in `sim/data.yaml` (count, damage, orbit radius, angular speed, size, special fields). Hitting the same target again needs a per-weapon-item cooldown of 0.35 s for that target. Damage also applies knockback away from the owner. The orbits sit well out from the owner, so a weapon meets monsters before they reach the body; the star, every hero's first weapon, stays the inner guard: at every level its blades sweep a slime pressed against the hero, while the other kinds reach further out.

| id | Name | Behaviour |
|---|---|---|
| `star` | 星刃 | N small glowing cyan magic blades evenly spaced on a close orbit, fast spin. The starter weapon. |
| `bubble` | 奥术法球 | Few big arcane orbs on a wide, slow orbit; low damage, strong knockback. |
| `yoyo` | 回旋轮 | Golden chakrams whose orbit radius pulses in and out (sine), sweeping a ring band. |
| `lolly` | 魔导书 | One or two heavy floating grimoires on a mid orbit, slow, high damage, small screen shake on hit. |
| `zap` | 雷晶 | Storm crystals orbiting slowly; every interval each crystal zaps the nearest enemy within range (chains to 1 + level/3 more targets). The only weapon that reaches beyond its orbit. |

Player versus player: weapons damage other players too. When a weapon item of one player touches a weapon item of another, both bounce: each weapon set reverses its spin for 0.25 s, both owners get a small knockback apart, a `Clash` event fires (a bright clang and sparks in the view). A player's own weapons never hit themselves.

## Monsters

Defined in `sim/data.yaml`: `blob` (shadow slime, slow, tanky), `jelly` (small fast winged imp), `shroom` (rune golem that charges after a wind-up), `puff` (wraith that drifts through others), two mid-run bosses and the final boss `colossus` (see Run goal). Stats scale with the danger tier where they spawn. The mid-run bosses each have one telegraphed attack on the golem's wind-up and charge: the great shadow slime `bigblob` (巨型暗影史莱姆) winds up for 1.1 s and lunges a short way, and splits into two blobs on death; the phantom lord `phantom` (幽冥领主), the wraith grown to boss size, drifts through the swarm, winds up for 1 s and dashes a long way through it.

- Spawning uses the game layer's `spawn.Director` with a document per tier: monsters appear just outside the human's camera (`RingPosition`), live count capped (start 30, up to 160), rate rising with time. Bots far from the human get a lighter local spawn so their part of the world is not empty.
- The run's peaks come from an event timeline in `sim/data.yaml` (`events.timeline`, each entry `{at, kind, monster, count}` at a fixed match time), so every run has the same rhythm: a `horde` surrounds the human at once with `count` monsters evenly spaced on a ring just outside its camera, closing in from every side; an `elite` sends `count` elite variants from just outside the camera; a `boss` is warned of `events.warnSeconds` (3 s) ahead and arrives where its warning showed. The timeline alternates the two mid-run bosses at 3:00, 6:00, 9:00 and 12:00, with elites between them (3:30, 5:30, 8:00, 10:30, 13:30) and hordes (4:15, 6:40, 10:00, 14:00). Hordes and elites come on top of the live cap, as the bosses do.
- An elite is its monster with `events.elite`'s multipliers (6x health, 1.45x size, radius and mass, 1.5x damage) and a sure chest: it drops its monster's loot and `events.elite.loot` (`m_elite`, one chest) on top. The sim marks it `MonsterState.Elite`, and its spawn and kill events `Elite`.
- Every tier's waves change the swarm every two minutes after 4:30, each phase opening with a burst (a peak) and adding a stream of its kind: an imp swarm at 5:00, a golem phalanx at 7:00, a wraith tide at 9:00, a slime flood at 11:00 and a last stand of golems, wraiths and imps at 13:00. A swarm at its cap banks nothing: spawns that come due while it is full are dropped (`Director.SkipDue`), so the room a kill opens goes to what the current waves send rather than to a backlog of the earliest ones.
- Every monster has an owner, the player it was spawned for: the human for the spawns around its camera and the timeline's, a bot for that bot's local spawns; a boss's split inherits it. A monster chases its owner while the owner is alive within max(520, the distance at which they spawn: view half-diagonal + ring margin + view offset + monster radius) units, so monsters spawned just outside a wide landscape camera still come for the player and the human's swarm reaches the human even past bots roaming nearby; otherwise it chases the nearest player within that radius; otherwise it wanders. Contact deals their damage every 0.5 s. A run starts gently so a new player learns to move before the swarm bites in full: contact damage is a quarter of its value for the first 45 s and rises evenly to full by 1:45 (`combat.earlyContact`), so a player ends the first minute with most of their health (about 80 of 100 for the fighter in the balance test, about 93 standing still). They separate softly from each other (spatial hash) so swarms look like a crowd, not a single dot.
- On death: a burst of light and dark motes and a `loot` roll from its table, so killing pays: about one kill in six drops something (one in three for the rune golem), rune shards and potions most often, then charms and boosts, rarely a chest, with a rune shard at least every 16 kills of the small kinds; an elite always drops a chest; a mid-run boss drops three chests, four to six rune shards, two potions, a charm, a might and a multi. Dropped pickups vanish after 30 s unless a magnet is pulling them (they blink through their last 4 s, see Feel), so the ground stays readable (a fighting human sees at most about 15 of them around them). Monsters far from every player (> 1400 units) despawn silently.

## Pickups

Lying on the ground (bobbing), collected by touching (radius 22; a `magnet` widens it). Rolled with the game layer's `loot` package and seeded `random.Stream`s.

| id | Name | Effect |
|---|---|---|
| `candy` | 符文碎片 | +1 level to a random owned weapon that is below 8 (if all are 8: +10 HP). |
| `box` | 宝箱 | 60%: a weapon kind you do not own at level 1 (if you have a free slot); otherwise +1 level to a random owned weapon. |
| `weapon:<id>` | dropped weapon | That kind at its level: if you own it, keep the higher level +1; else add it if a slot is free, otherwise +1 level to your lowest weapon. |
| `heart` | 治愈药水 | +30 HP. |
| `magnet` | 引力护符 | For 10 s, pickups within 200 units fly to you. |
| `might` | 力量结晶 | One stack of the damage boost: +15% damage for every weapon (orbit and zap), up to 6 stacks. |
| `haste` | 疾风徽章 | One stack of the speed boost: +10% spin speed for every weapon, up to 5 stacks. |
| `reach` | 扩环 | One stack of the reach boost: +8% orbit radius (and the yoyo's pulse and the zap's range) for every weapon, up to 5 stacks. |
| `multi` | 分身星饰 | One stack of the count boost: +1 item on every weapon, up to 2 stacks (at most 8 items). |

Boosts belong to the player and raise every weapon they own, the ones they get later included (`sim.Data.Stats`); they are lost on death. A boost already at its most stacks heals 10 HP like a rune shard. Monsters, chunks and the boss drop them (the boss always drops a might and a multi); bots value them like an upgrade.

Every pickup emits an event the view turns into a pop and a sound, and a short floating label over the hero says what it gave, never a bare number: a level-up names the weapon it raised with its icon ("星刃 Lv3"), a new weapon its name ("获得 奥术法球"), a potion the health it gave ("+30"), a chest and a charm show their icon, and a boost its icon with what it now adds ("伤害 +30%"). The hero's boosts sit as small pills with their icon and stacks ("x3") just above the weapon slots, right-aligned to them, gold once at their most. While a magnet pulls, its charm sits just left of the weapon slots in a cyan ring that empties as its 10 s run out.

## Bots (other players)

- Keep about 8 bots alive within 2500 units of the human. A bot that dies or is left far behind is replaced after 3 s by a new bot spawned 900–1400 units from the human, outside the camera, with a weapon set scaled to the human's power ±30% and the local tier.
- Each bot has a name from a generated list of fantasy given names (e.g. 莉娅, 凯恩, 赛琳, 诺克斯), a skin (four original classmates: a red-scarfed swordsman, a blonde knight, a dark-haired warlock, a green-cloaked archer; the internal skin ids frog, bear, cat and bunny map to them in that order), and a personality mixing three drives: `farmer` (kills monsters, collects pickups), `hunter` (chases players weaker than itself), `coward` (flees players stronger than itself and low HP). Weights per personality in `sim/data.yaml`.
- Bots steer with simple scored targets (pickups, weak monsters, prey, threats) and some noise; a monster going for another player is that player's fight, and a bot does not seek it out (its orbit still hits whatever walks into it), so bots do not clear the human's swarm before it arrives; they never see beyond 600 units and react with a delay (0.25 s) so they feel human, not perfect. They must be beatable early and dangerous only when much stronger.

## Feel

Anime action-game impact, not toy bounciness:

- Hits: a white hit flash on the target, a short knockback, and an impact at the point the weapon touched: a brief flash, a ring opening out and streaks of light (white over the weapon's colour) thrown along the weapon's motion, with sparks the same way; the orbiting weapon that connected smears a bright slash along the head of its trail; the struck monster's sprite recoils away from the weapon with a stretch along the blow that springs back through a squash. Damage numbers spring in past their size with a bounce and fly off away from the weapon as they fade (bigger and gold for heavy hits). Heavy hits draw bigger impacts; the bots' fights elsewhere draw slightly smaller ones so the hero's own read first. Hit-stop is shorter for events that come often: light hits never stop the world, the hero's kills stop it for 1 frame, heavy hits for 2, and clashes and boss kills for 4, at most one hit-stop every 0.4 s; heavy hits and clashes also add a tiny screen shake (all off with "reduce motion"). Impacts are capped at 40 in flight (past it a light hit adds none), so a swarm stays readable.
- Weapons leave additive light trails along their orbit; level-ups play a brief radial glow and a rune circle under the owner.
- Danger: below 30% health the hero's HUD bar turns crimson and the screen's edges glow crimson, deeper the lower the health, beating like a heart that quickens as it falls; with "reduce motion" the glow holds still. The red edge flash of each hit taken plays over it.
- Going somewhere: crossing into another danger tier shows a gold banner near the top for 3 s, naming the area and the tier counted from 1 ("魔法森林 · 危险 3"), fading in and out; a boss's warning and then its arrival keep their own pink banner below it.
- Telegraphs: a boss's warning, 3 s before it arrives, names it in the pink boss banner ("警告 · 巨型暗影史莱姆 即将降临"), sounds a deep horn (the heavy hit and the clang pitched down, until the game has a horn of its own), lays a pink rune flat on the ground where it will appear (two rune circles turning against each other over a violet glow, brightening and widening as it nears), glows violet along the screen's edges, deepening as it nears and beating slowly, and points to the rune from the screen's edge while it is off screen, as the chest arrow does, kept below the boss banner while it shows; the boss arrives on the rune with its own banner, sound and shake, and the arrow follows it while its banner shows if it is off screen. Every charger's wind-up (the golem, the mid-run bosses, the final boss) draws its lane flat on the ground: as long as the charge carries it and as wide as its body, in the enemy crimson, filling from the monster outwards as the wind-up runs out, with chevrons at its far end; the sim locks the charge's direction as the wind-up begins (`MonsterState.Aim`), so the lane tells the truth. An elite wears a gold rim around its sprite and a gold ring on the ground under it. With "reduce motion" the rune does not turn and the edge glow and the arrows hold still.
- Dropped pickups that no magnet pulls blink through their last 4 s before they vanish, faster (5 a second instead of 2.5) in the last 1.5 s, each blink starting bright; with "reduce motion" they fade out steadily instead.
- Movement: students play their `walk` clip while moving and `idle` while standing, are drawn facing where they walk (mirrored from the way their frames face: every student's frames and the winged imp's face right, the slimes, the golem and the wraith face the camera and are never mirrored; the view's `artFacing` table records it per atlas), and add a light step bob and a lean into the walking direction in code; monsters play `move`. The view evens out clip paces (the two 81 ms walks play slower). Squash on hit, the hit flash and the dissolve come from code.
- Kills: monsters dissolve into dark motes and a few white ones with a kill pop (a white flash, a violet ring and streaks all round); the hero's kills add the kill hit-stop above and a slight screen shake at most every 0.35 s, both off with "reduce motion"; pickups spring out and drift to the player under a magnet with an arc.
- Sound: crisp magical impacts, sword swishes, crystal chimes, a level-up fanfare, a win stinger and a new record's stinger built from it, and an adventurous, light fantasy orchestral loop.
- Light haptics on mobile for hits taken, clashes and level-ups if NSGo offers them; settings for the music and sound volumes, haptics and reduced motion are saved.

## Screens, layouts and devices

Landscape everywhere: the root scope requests `core.OrientationLandscape` on phones; tablets and desktop windows are landscape by layout (a desktop window can be resized to any aspect; below 4:3 the HUD uses the tablet layout, a portrait-shaped window still works and just shows more world vertically). On desktops the window opens maximized (`nsgo.WindowMaximized()` in `main.go`, so it shows maximized from its first frame), and a player who restores it keeps the size they chose. A desktop window draws at most 60 frames a second, the world's step rate, however fast the display refreshes; as it loses the focus a run pauses (the pause menu shows) and the drawing drops to 4 frames a second, and once it is hidden, minimized or covered the loop stops drawing; with the focus back it draws at full rate again and the run waits on the pause menu. Phones and tablets draw at their display's rate and pause a run only in the background. Concept art for each layout is in the human's review folder; the rules below are the contract.

HUD is built with the game layer's `gameui` (anchors, safe area, `deviceClasses`) and checked by its reference-size layout check (phone 19.5:9 with notch, tablet 4:3, desktop 16:9, ultrawide 21:9). Every touch target is at least 44 pt. Text never overlaps the safe-area insets (camera notch on either long edge in phone landscape).

| | Phone (landscape) | Tablet | Desktop |
|---|---|---|---|
| Device class | coarse pointer, short side < 600 pt | coarse pointer, short side ≥ 600 pt | fine pointer |
| Camera height | 420 units | 520 units | 520 units |
| Timer and kills | top left, compact single row, a thin line under the timer filling toward 15:00 | top left, two badges, the timer's line along its badge's bottom | top left, two badges, the timer's line along its badge's bottom |
| Health and area | under the timer, clear of the notch: a 132x20 pt health bar with the points in it, and a compact area label ("魔法森林 · 危险 3") | under the timer: 230x26 pt bar, area badge | under the timer: 206x22 pt bar, area badge |
| Leaderboard (the standings by score so far, see Score: "1. 莉娅 1520") | top right, collapsed: top 3 plus your rank; tap to expand to 5 | top right, 5 rows | right edge, slim 5-row column |
| Movement | floating joystick appearing where the left thumb lands in the left 45% of the screen | same, larger | WASD / arrows; gamepad left stick; optional hold left mouse button to walk toward the cursor |
| Weapon slots | compact row bottom centre-right, small icons with the level as a number ("Lv3"), as level pips that small (under 2 pt radius) would not read, clear of the joystick; a tap shows the weapon's stats tooltip for 2 s | row bottom centre, larger, with level pips; a tap shows the tooltip for 2 s | hotbar bottom centre with level pips and keycaps 1–6 (pressing shows that weapon's stats tooltip) and hover tooltips |
| Pause / settings | pause top right; Android's back pauses | pause top right; Android's back pauses | pause and settings top right; Esc pauses |
| Hints | one-time hint toasts (below) | one-time hint toasts | one-time hint toasts, and a small WASD chip bottom left for the first run only |

Common to all:

- Title: the name 星环学院 rendered with a font over a key art background, a ring of orbiting blades around the logo, a start button, settings (music and sound volume, haptics on touch devices, reduce motion), best scores.
- Settings: two volume sliders, 音乐 and 音效, from 0 to 100% in steps of 10, each labelled with its percent; they scale the music and sfx buses from the levels `game.yaml` gives them (0.55 and 0.9) and play at once. A slider is set by a tap or a click on its track, dragged by a finger or the mouse, and stepped by left and right on keys and controllers. Then the haptics switch on touch devices, reduce motion and back. The screen format has no slider node, so `settings.screen.yaml` lays out a button of each slider's size and focus order and the view puts the slider in its place.
- Hints: the first time something happens on a profile, a small toast in the lower middle of the play view (over the world, clear of the HUD's corners and the weapon slots) says what to do about it, in one short line: the first monster's spawn (on touch screens how to move, everywhere that the weapons attack on their own), the first pickup of each kind (what it does, with its icon), another student first in view, the first clash, the first boss, the health first falling into danger, and the first step into another danger tier. A toast shows for 4 s on the play clock (so it waits while paused), fading in and out and rising into place unless motion is reduced; hints that come together wait their turn, at most three, and one that finds the queue full shows the next time it comes up. Each hint shows once per profile: it counts as seen, and the profile is saved, as its toast appears. Screen readers hear it as a polite live region. They never block play and need no answer. The start button stays disabled, reading 加载中…, until the core images a run draws from its first frame have loaded (every student's and monster's atlas, the weapons and the pickups; on the web each image is fetched the first time it is needed); if any fails it reads 加载失败，点按重试 and pressing it loads them again. The failed images are logged.
- Play: the hero's health bar on the HUD (green, gold below half, crimson below 30%, with a pale chip of the health just lost draining behind it) and the current area and tier beside it; a controller's shoulder buttons step the weapon stats tooltip through the owned slots; name tag and HP bar above every player; a small health bar over a monster once it is hurt, in the enemy crimson with a pale chip of the health just lost draining behind it, shown for 2.4 s after its last hit and fading out over 0.6 s (monsters at full health stay clean), and a wider violet bar with a light rim over a boss at all times; bars are sized in world units so they follow each device's camera, and drawn in a few batched paths; damage numbers; an arrow at the screen edge pointing to the nearest weapon box off screen.
- Pause: resume, settings, quit to title, and beside them the hero's build (本局构筑, drawn as on the result screen); the world stops (fixed step not advanced). Quit asks first, "放弃本局？" over the pause menu, with "继续冒险" (the main answer, which confirm, back and Esc give) and "放弃本局", 46 pt buttons reachable by touch, keys and controller; when the menu was steered by keys or a controller the focus lands on "继续冒险". A run given up is not a result: it is not recorded among the best runs. Quitting after the hero has already fallen, or after the victory, goes to that run's result, recorded.
- Back: the platform's back (Escape on a keyboard, Android's back button and gesture, the browser's back) pauses a run, leaves the settings, the quit question, the pause menu and the result the way they came, and on the title is left to the platform, so the app closes. Escape is not bound to the pause action, so one press does not both pause and go back.
- Result: two columns over the retry and title buttons. On the left the score ("得分 4520"), the survival time, the hero's place in the standings ("名次 #3 / 9"), the monsters defeated ("击败魔物 182") and the students knocked out ("击倒同学 2") and the furthest area; the score, the time and the counts count up from zero over 1.2 s, easing out (shown at once with "reduce motion"). On the right what ended the run, in a round picture: "击倒你的是 赛琳" with the student's portrait, or the monster's name with its first `move` frame (in its tint), or for a clear "你击败了 星蚀巨像" with the final boss; then the hero's build (本局构筑): a tile per weapon with its picture and level ("Lv5"), then a row for the player-wide stacks `PlayerState` holds (the boosts, "x3"), gold once at their most, each named for screen readers ("星刃 Lv5", "伤害 +30%"); the tiles shrink to fit what the hero holds. Under both, how the run compares to the best: "新纪录！比之前最佳高 320 分" (or "新纪录！" for the first or a clear that beats a higher-scoring fall), else "最佳 6400 分 · 还差 1880 分" (or "最佳 通关 13500 分" when the best is a clear). A new record plays a stinger after the count-up: the level-up chime climbing a fifth, an octave and the octave's third (borrowed until the game has a sound of its own for it). A defeat is titled "挑战结束"; a clear "试炼通关" with its clear time (see Run goal). The title shows the best run's score and time, and the next runs' scores.
- Run progress: the line under the HUD timer fills gold toward the run's 15:00 and turns pink once the final boss is out; screen readers read it as a progress bar ("试炼进度 04:12 / 15:00").
- Screen readers: the canvas names every visible label (HUD values, menu and result texts) as text, every button as a button and the volume sliders as adjustable values a screen reader can step or set, in reading order; the HUD adds the hero's health as a progress bar, the magnet's time left, each weapon slot ("星刃 Lv3") as a button that shows its tooltip, the area banner as a polite live region, and on a phone the leaderboard's expand toggle as a button with its expanded state. Activating a node presses it as a tap does.
- Touch controls hide when a keyboard or gamepad is used and come back on the next touch (the game layer's `input` touch controls already do this).

## Saves

The profile (the music and sound volumes in percent, the other settings, runs started, the hints already shown as a bitset, the five best runs) is one versioned slot of the game layer's `save` package in the app's storage (`orbitacademy.slot.profile`), written whenever a setting changes, a run starts, a hint shows or a run ends. Each best run records its time, kills, knockouts, furthest tier, best weapon, whether it was cleared and its score; the best runs rank as Score says. The profile is at version 3. Version 2 added the score and the knockouts: loading a version 1 profile scores each saved run from its time and furthest tier, puts them in the order scores give and keeps everything else (its kills still count the students it knocked out too). Version 3 replaced the one sound switch (`soundOff`) with the music and sound volumes and added the hints: loading a version 2 profile turns the sound off into both volumes at 0, otherwise both start at 100%, with no hints seen yet; the next save writes version 3. Loading never loses a player's data:

- A profile written by a newer version of the game (`save.ErrFutureVersion`, or a version this build has no migration for) is left untouched: the session plays with default settings and never writes the slot.
- Any other profile that cannot be read is first copied raw to the slot `profile-unreadable` (and its backup copy to `profile-unreadable-backup`), then the game starts afresh over it. If that copy cannot be written, the session plays with defaults and never writes the slot, as above.
- Every load and save error goes to the platform log (Go's `log`, which NSGo sends to the unified log on Apple platforms). A run whose best could not be saved is not called a new record. Sound and image load failures are logged too.

## Tests

- `sim`: data round trip and unknown fields refused; a run's score (seconds, the cap at the run's length, the tier multipliers); a student's knockout counts apart from kills and the fallen records who it was, a slime's fall records the slime's kind, and a fallen hero's place is behind a student who went further and ahead of one who joined later, and the winner's is recorded at the victory; each weapon's orbit positions and hit cooldown; PvP damage and clash; pickup effects for every case in the table; loot drops on death; chunk generation is deterministic and taken pickups stay taken; danger tiers; monster chase and contact; the early contact ramp; the event timeline (a horde surrounds the human outside its camera, elites come tougher and larger and always drop a chest, a boss is warned of ahead and arrives where its warning showed, a charger locks its lane as its wind-up begins and charges along it); a gentle first minute (a fighting hero ends it with at least 60 HP of 100 on average and a hero standing still takes at most 20 damage, on amd64 and arm64 alike); spawn caps; determinism (two runs of 3 minutes with the same seed and inputs are equal); a 10-minute soak with 160 monsters and 8 bots stays under a time budget per tick; at the run's length every spawn stops and the final boss comes once, hunts the human from any distance, never despawns and does not grow with time; its fall wins the run (one `EventVictory`, the other monsters dispelled, the hero unhurt afterwards) unless the hero fell first. Balance, with a scripted fighter that plays like a casual human: the first minute is easy, the swarm is busy by minute five, drops reward kills, and over 24 whole runs with the real health more than half last past minute 10 and about half of those that meet the final boss beat it (at least a fifth, at most four in five).
- `bot`: bots collect a nearby pickup, flee a much stronger player at low HP, chase a weaker one; a match of 8 bots runs 5 minutes without anyone stuck in place; with the 8 bots about, an idle human still has a swarm around it in minute two (on average at least 5 monsters within 300 units, at times 10 or more).
- Saves: a future-version profile is never overwritten across a run and settings changes, an unreadable one is set aside and a fresh profile then saves and loads, the best runs keep the top 5 with clears first, then score, ties broken by kills and knockouts; a version 1 profile migrates to version 2 with every run scored and reordered and its settings kept; a version 2 profile migrates its sound switch to the volumes and saves as version 3; the volumes outlive the app and set the buses.
- Hints: each shows on its first occasion and never again on the profile, across launches; they queue, hold while paused and fade out; the move hint follows the device.
- Resources: every file the view refers to (atlases, sprites, effects, decorations, ground, title art, portrait, sound effects, theme) exists in `resources/`, and `resources/` stays under its budget below.
- The title's start button waits for the core images and offers a retry when they fail.
- View: headless tests drive the human with scripted inputs and check that HUD values follow the world; the result counts up to the run's score and names the rival who felled the hero, the hero's place and their build tile by tile (at once with reduced motion), and the pause menu names the build on every device class; `gametest.RenderOps` renders the title, the settings, play at the start with its first hint, a pickup's hint, a busy fight, a clash, pause over the fight and with a full build, the result after a rival's knockout and after the monsters' (with a full build), the area banner with a weapon tooltip, the quit question, a blinking drop, the hero in danger, an elite, a golem winding up with its lane drawn, a boss's warning as it begins and the hero beside its rune, the final boss, the victory and the cleared result at phone landscape 844x390 (with a 47 pt notch inset on the left), tablet 1180x820 and desktop 1440x900 into PNGs for review, and the gameui layout check passes for every HUD. A run shortened to seconds meets and beats the final boss and checks the boss banner, the run's progress, the victory banner, a result recorded as a clear at the boss's fall and the title's best showing it.

## Resources (`resources/`, `assets/`)

Generated with EveryAPI: `gpt-image-2` for images, using the approved concept `n4_academy.png` as a style reference through `/v1/images/edits` so every asset shares its look (characters, the title and the icon also use the approved heroine sheet as a second reference); `doubao-seedance-2.0` image-to-video for the animated characters and monsters, looped and keyed from a flat green background; ElevenLabs `music_v2_5` for music and `eleven_text_to_sound_v2` for effects. Post-processed with ImageMagick and ffmpeg. One shared style prompt prefix. Sprites have transparent backgrounds, no text, no cast shadows (the game draws soft contact shadows itself).

`resources/CREDITS.md` records the model, exact prompt, references and post-processing of every file. `resources_test.go` loads every atlas through `sprite.LoadAtlas` and checks that this section names every file in `resources/` and `assets/` and nothing else. Budget: `resources/` under 20 MB (MB of 2^20 bytes; `TestResourcesStayUnderBudget` reads this number); it is 10.7 MB now (sprites 8.3 MB, of which monsters 4.0 MB, decorations 2.4 MB and characters 1.5 MB; audio 1.9 MB; title 0.4 MB; ground 0.1 MB).

### Animated atlases

Each atlas is a PNG plus an Aseprite-style JSON (array of frames, `meta.frameTags`, per-frame `duration` in ms, no trimming, pivot at the bottom centre, x 0.5 and y 0.97 of the frame) that `sprite.LoadAtlas` reads; all clips of one atlas share one frame size so switching clips does not jump. Every tag is a forward loop of 16 frames played at the source video's real speed. Code may override durations.

Characters (`resources/sprites/chars/`, original academy students, top-down three-quarter view facing the camera, turned a little to the screen's right as they walk; frame height 180 px; tags `walk` frames 0-15 and `idle` frames 16-31; 8x4 grid; palette PNG with alpha). Each also has a 256x256 true-colour head-and-shoulders portrait with a transparent background. The hero's portrait leans in beside the result panel; a student's portrait shows in the result's killer row when they felled the hero.

| Character | Atlas | Frame | walk / idle ms | Portrait |
|---|---|---|---|---|
| player: silver-white long hair, navy-and-white academy coat with gold trim | `resources/sprites/chars/hero.png`, `resources/sprites/chars/hero.json` | 130x180 | 125 / 146 | `resources/sprites/chars/hero_portrait.png` |
| red-scarfed swordsman | `resources/sprites/chars/bot_frog.png`, `resources/sprites/chars/bot_frog.json` | 132x180 | 81 / 125 | `resources/sprites/chars/bot_frog_portrait.png` |
| blonde knight girl (walks in a slight three-quarter turn) | `resources/sprites/chars/bot_bear.png`, `resources/sprites/chars/bot_bear.json` | 101x180 | 130 / 154 | `resources/sprites/chars/bot_bear_portrait.png` |
| dark-haired warlock in a deep teal cloak | `resources/sprites/chars/bot_cat.png`, `resources/sprites/chars/bot_cat.json` | 94x180 | 143 / 102 | `resources/sprites/chars/bot_cat_portrait.png` |
| green-cloaked archer girl | `resources/sprites/chars/bot_bunny.png`, `resources/sprites/chars/bot_bunny.json` | 72x180 | 81 / 102 | `resources/sprites/chars/bot_bunny_portrait.png` |

Monsters (`resources/sprites/monsters/`, crimson-to-violet family with magenta glows; tag `move` frames 0-15; 8x2 grid; RGBA PNG):

| Monster | Atlas | Frame | move ms | Motion |
|---|---|---|---|---|
| `blob` shadow slime | `resources/sprites/monsters/blob.png`, `resources/sprites/monsters/blob.json` | 150x160 | 146 | bounces and squishes |
| `jelly` winged imp | `resources/sprites/monsters/jelly.png`, `resources/sprites/monsters/jelly.json` | 243x160 | 104 | hovers, flaps |
| `shroom` rune golem | `resources/sprites/monsters/shroom.png`, `resources/sprites/monsters/shroom.json` | 191x160 | 182 | stomps, runes pulse |
| `puff` wraith | `resources/sprites/monsters/puff.png`, `resources/sprites/monsters/puff.json` | 185x160 | 156 | floats, cloak tails ripple |
| `bigblob` great shadow slime (boss) | `resources/sprites/monsters/bigblob.png`, `resources/sprites/monsters/bigblob.json` | 244x240 | 148 | wobbles and pulses, crystal crown |

The phantom lord `phantom` and the final boss `colossus` have no atlas of their own: the view draws them with `puff`'s and `shroom`'s, larger and tinted, the colossus with its aura in code (`monsterAtlases` and `monsterTints` in `internal/view/art.go`).

### Static sprites

Weapons (`resources/sprites/weapons/`, single orbiting item, max 192 px; the same images serve as hotbar icons): `resources/sprites/weapons/star.png` cyan magic blade (189x192), `resources/sprites/weapons/bubble.png` arcane orb (163x192), `resources/sprites/weapons/yoyo.png` golden chakram (191x192), `resources/sprites/weapons/lolly.png` floating grimoire (192x157), `resources/sprites/weapons/zap.png` storm crystal (106x192).

Pickups (`resources/sprites/pickups/`, max 160 px): `resources/sprites/pickups/candy.png` rune shard (97x160), `resources/sprites/pickups/box.png` treasure chest (160x132), `resources/sprites/pickups/heart.png` healing potion (121x160), `resources/sprites/pickups/magnet.png` lodestone charm (121x160), `resources/sprites/pickups/might.png` crimson might crystal (103x160), `resources/sprites/pickups/haste.png` emerald haste medallion (137x160), `resources/sprites/pickups/reach.png` violet reach ring (160x132), `resources/sprites/pickups/multi.png` triple-star charm (102x160).

Effects (`resources/sprites/fx/`, pure white with the shape in alpha, additive, tinted in code): `resources/sprites/fx/spark.png` four-point sparkle (81x96), `resources/sprites/fx/mote.png` soft glow dot (61x64), `resources/sprites/fx/ring.png` rune circle for level-ups (128x128).

Decorations (`resources/sprites/decor/<id>_<area>.png`, max 384 px; every id has a variant for each of the three areas, so there is no area-less fallback):

| id | courtyard | forest | ruins |
|---|---|---|---|
| `flowers` | `resources/sprites/decor/flowers_courtyard.png` blue hydrangea bush (384x331) | `resources/sprites/decor/flowers_forest.png` wildflower and fern patch (384x207) | `resources/sprites/decor/flowers_ruins.png` pale crystal lilies (384x230) |
| `rock` | `resources/sprites/decor/rock_courtyard.png` rune stone with a star emblem (375x384) | `resources/sprites/decor/rock_forest.png` mossy boulder (384x319) | `resources/sprites/decor/rock_ruins.png` broken pillar with crystals (315x384) |
| `mushroom` | `resources/sprites/decor/mushroom_courtyard.png` iron lantern post (109x384) | `resources/sprites/decor/mushroom_forest.png` glowing mushroom cluster (384x352) | `resources/sprites/decor/mushroom_ruins.png` crystal on a stone pedestal (178x384) |
| `puddle` (drawn flat on the ground) | `resources/sprites/decor/puddle_courtyard.png` faint glowing magic circle (384x364) | `resources/sprites/decor/puddle_forest.png` lily pond (384x264) | `resources/sprites/decor/puddle_ruins.png` cracked rune floor disc (383x384) |
| `tree` | `resources/sprites/decor/tree_courtyard.png` round-canopy tree in a stone planter (325x384) | `resources/sprites/decor/tree_forest.png` twisted forest tree (344x384) | `resources/sprites/decor/tree_ruins.png` crystal cluster (283x384) |

### Ground, UI, audio, icon

Ground and map (three areas by danger tier: tiers 0-1 academy courtyard, 2-3 enchanted forest, 4-5 crystal ruins), 512x512 seamless tileable top-down JPEG, light and low contrast: `resources/ground/courtyard.jpg` cream flagstones, `resources/ground/forest.jpg` soft grass with tiny flowers, `resources/ground/ruins.jpg` pale crystal-blue stone blocks.

UI: panels and slots are drawn in code (navy with gold trim). `resources/ui/title.jpg` — 1920x1080 key art background for the title screen (the hero with orbiting blades in a sunny courtyard, open sky on the left for the logo).

Audio: `resources/audio/theme.m4a` (light adventurous fantasy orchestral loop, AAC-LC 128 kb/s stereo, 72.0 s, 1.17 MB, seamless when the player honours the m4a edit list) and short 16-bit mono 44.1 kHz wavs, peak-normalised to -1 dBFS (loudness varies from -11 to -21 LUFS, so set per-effect volume in code): `resources/audio/hit.wav`, `resources/audio/heavy.wav`, `resources/audio/clang.wav`, `resources/audio/pickup.wav`, `resources/audio/levelup.wav`, `resources/audio/hurt.wav`, `resources/audio/zap.wav`, `resources/audio/swish.wav`, `resources/audio/chest.wav`, `resources/audio/lose.wav` (0.5-1.48 s).

`assets/Icon.png` — 1024x1024 opaque app icon: the hero's face with a ring of cyan blades. `resources/CREDITS.md` — the credits above.

## Continuous integration

`.github/workflows/ci.yml` runs on every pull request and every push to `main`, on GitHub-hosted runners with the Go version `go.mod` names and the module cache kept between runs:

- `Linux` (Ubuntu 24.04): `go tool nsgo check`, `go tool nsgo test ./...`, `go tool game check`, `go tool nsgo check -target web,windows,android`, a web build whose bundle size goes to the run's summary, and `go tool game size`, which builds the WebAssembly and fails when it exceeds `benchmarks/web-budget.json` (30.2 MiB raw and 7.3 MiB gzipped measured, plus 5%).
- `macOS` (macOS 15): `go tool nsgo check -target macos,ios` and `go tool nsgo test ./...`.

Both are required status checks on `main`.
