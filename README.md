# 星环学院 Orbit Academy

**English** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

[![CI](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/ci.yml)
[![Pages](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml/badge.svg)](https://github.com/nsgo-dev/orbit-academy-game/actions/workflows/pages.yml)
[![Code: MIT](https://img.shields.io/badge/code-MIT-blue)](LICENSE)
[![Assets: CC BY 4.0](https://img.shields.io/badge/assets-CC%20BY%204.0-lightgrey)](LICENSE-ASSETS.md)

A top-down arena survival game in an anime magic academy. Your weapons orbit you on their own: you walk, and dash. Monsters swarm in from every side, other students roam the same endless map, and what you pick up grows your arsenal. Survive ten minutes, then face the final boss.

**Play in the browser: https://orbit-academy.nsgo.games** (built from `main` on every push). Desktop and mobile builds come from the same code; there are no released packages yet.

The game speaks English, Simplified Chinese, Traditional Chinese, Japanese, Korean, Spanish, Brazilian Portuguese, French, German, Russian, Italian, Turkish, Indonesian, Vietnamese, Thai and Polish. It follows the system's or the browser's language on first launch, falls back to English, and the player can pick another in Settings → Language, which is saved. The game is written entirely in Go with [NSGo](https://github.com/nsgo-dev/nsgo) and its game layer [`nsgo-dev/game`](https://github.com/nsgo-dev/game).

![Title screen](docs/screenshots/title-desktop.jpg)

| A busy fight | The final boss arrives |
| --- | --- |
| ![A fight in the academy courtyard](docs/screenshots/fight-desktop.jpg) | ![The eclipse colossus arrives](docs/screenshots/final-desktop.jpg) |

![Two students' weapons clash on a phone](docs/screenshots/clash-phone.jpg)

## How a run goes

- **Walk; your weapons do the rest.** They orbit you and hit whatever they touch, with knockback. You start with the star blades; more kinds join as you find them, up to six slots. Your one skill is a dash: a short burst every few seconds to catch a rival or break away.
- **Pick things up.** Rune shards fill a gauge that levels a weapon, chests let you choose one of three rewards (a new weapon kind, a level for a weapon you own, a boost or a passive item) while the run waits, potions heal, the lodestone charm pulls pickups to you, four boosts raise every weapon you own, and four passive items raise you yourself.
- **Three chapters.** The academy courtyard (学院中庭), the enchanted forest (魔法森林) and the crystal ruins (水晶遗迹) are each an endless map of their own, with their own ground, layout, monsters, timeline and final boss: the slime king (史莱姆王), who splits off slimes as he weakens, the spore queen (孢子女王), who calls wraiths around her, and the eclipse colossus (星蚀巨像). Only the courtyard is open at first; beating a chapter's final boss opens the next, and beating the colossus saves the academy. Later chapters are harder and score more.
- **Go further for more danger.** In every chapter each 1500 units from the start is a danger tier, three in all: tougher monsters and better drops.
- **Follow the objectives.** A line under your health says what to do next and a cyan arrow at the screen's edge points the way with the distance: light a star altar (星辉祭坛, hold its circle while a wave comes at you, then choose one of three rewards and gain starlight), open a sealed vault (封印宝库, defeat its elite guard for a large reward), defeat an elite, go to the chapter's second tier, then its third. Each objective drops a reward, and they lead a run outward by about minute 6 to 7. Other students contest the landmarks too, and the minimap marks them.
- **Build up to the final boss.** From 8:00 the HUD counts down to the chapter's final boss and sets your power beside the power it asks for. Every altar you light adds starlight, which cuts through the final boss: a run that stays near the start usually falls to it, one that follows the objectives stands a better chance.
- **Every run moves you forward.** Each run, won or lost, earns starlight (星辉): for the time survived, the altars lit, the bosses and elites you defeat and a clear, with a bonus the first time. Spend it in the shop on permanent upgrades (more health, speed, damage and pickup range, and a head start with a second starting weapon) or on unlocking the four other students as playable characters, each with a signature weapon and a trait. The AI rivals play by the same rules: they get the same upgrades and their characters' traits.
- **Other students play too.** About eight AI rivals farm, hunt the weak and flee the strong. When two players' weapons touch, they clash and bounce off each other, except for a moment after a dash, which breaks through a guard: that is how you catch a weaker rival that runs. The leaderboard ranks everyone by score: time survived, worth more the further out they have gone. A minimap around you shows the other students coloured by whether you can take them, the leader, bosses, elites, chests and the edge of the next area.
- **Ten minutes.** The swarm changes about every 75 seconds after 3:30, hordes and elite monsters (gold-rimmed, each with a chest) break in between, and a mid-run boss arrives at 2:00, 4:00, 5:45 and 7:30 after a 3-second warning (the great slime or the phantom lord, each with a charge whose lane it draws on the ground as it winds up). From 4:00 falling stars mark red circles on the ground around every student: step out before they burst. Staying in one place angers the swarm and draws hunters, so a strong build still has to move. The last two minutes are the climax, and at 10:00 the chapter's final boss comes for you. Defeat it to clear the run; fall at any point and the run ends. The result shows your score, who or what felled you, your place among the students and your build; the five best runs are kept, any clear above any fall.

### Weapons

| | Weapon | How it fights |
| --- | --- | --- |
| <img src="resources/sprites/weapons/star.png" width="36" alt=""> | 星刃 star blades | Small blades on a close, fast orbit; the starter, and the inner guard that sweeps monsters pressed against you |
| <img src="resources/sprites/weapons/bubble.png" width="36" alt=""> | 奥术法球 arcane orbs | Big orbs on a wide, slow orbit; low damage, strong knockback |
| <img src="resources/sprites/weapons/yoyo.png" width="36" alt=""> | 回旋轮 chakrams | An orbit that pulses in and out, sweeping a ring band |
| <img src="resources/sprites/weapons/lolly.png" width="36" alt=""> | 魔导书 grimoires | Heavy books on a mid orbit; slow, high damage, a small screen shake |
| <img src="resources/sprites/weapons/zap.png" width="36" alt=""> | 雷晶 storm crystals | Slow crystals that zap the nearest enemy in range and chain to more |

Every weapon has eight levels; the tables are in [`sim/data.yaml`](sim/data.yaml).

### Evolutions

A weapon at level 8 evolves once you hold its catalyst, a passive item or a boost you already know. From 4:00 the next chest offers the evolution as its first card, marked in gold; take another card and it comes back at the next chest. An evolved weapon keeps its slot and its orbit and gains a new way to fight, and a gold star marks it in the HUD, the pause menu and the result. Chest cards that bring a weapon closer to its evolution carry the evolved weapon in their corner. The other students evolve by the same rules.

| Weapon | Catalyst | Evolves into | What it adds |
| --- | --- | --- | --- |
| 星刃 star blades | 轻灵羽靴 swift ×2 | 彗星刃 Comet Blade | Blades fly out at monsters the orbit cannot reach yet, pierce a line of them and fly back |
| 奥术法球 arcane orbs | 守护盾徽 guard ×1 | 潮汐法球 Tidal Orb | Every 2 s each orb sends out a wave that strikes and pushes hard, even the heaviest elites |
| 回旋轮 chakrams | 生命护符 vigor ×1 | 引力轮 Gravity Wheel | At the outer end of its pulse each wheel holds still, pulls monsters in and grinds them |
| 魔导书 grimoires | 再生灵叶 regen ×1 | 流星魔导书 Meteor Tome | Every second a meteor marks the toughest monster in range and falls on it |
| 雷晶 storm crystals | 扩环 reach ×2 | 风暴雷晶 Tempest Crystal | Faster, longer chains that leave crackling fields where they strike |

### Pickups

| | Pickup | Effect |
| --- | --- | --- |
| <img src="resources/sprites/pickups/candy.png" height="32" alt=""> | 符文碎片 rune shard | One shard into the gauge; a full gauge is +1 level to a random weapon below level 8, and each level costs more shards than the last |
| <img src="resources/sprites/pickups/box.png" height="32" alt=""> | 宝箱 chest | Choose one of three: a new weapon kind, +1 level to a weapon, a boost or a passive item. Elites and mid-run bosses drop them |
| <img src="resources/sprites/pickups/heart.png" height="32" alt=""> | 治愈药水 potion | +40 HP |
| <img src="resources/sprites/pickups/magnet.png" height="32" alt=""> | 引力护符 lodestone charm | Pickups within 200 units fly to you for 10 s |
| <img src="resources/sprites/pickups/might.png" height="32" alt=""> | 力量结晶 might | +15% damage for every weapon, up to 6 stacks |
| <img src="resources/sprites/pickups/haste.png" height="32" alt=""> | 疾风徽章 haste | +10% spin speed, up to 5 stacks |
| <img src="resources/sprites/pickups/reach.png" height="32" alt=""> | 扩环 reach | +8% orbit radius, up to 5 stacks |
| <img src="resources/sprites/pickups/multi.png" height="32" alt=""> | 分身星饰 multi | +1 item on every weapon, up to 2 stacks |
| <img src="resources/sprites/pickups/vigor.png" height="32" alt=""> | 生命护符 vigor | +8% max HP, up to 3 stacks |
| <img src="resources/sprites/pickups/swift.png" height="32" alt=""> | 轻灵羽靴 swift | +5% move speed, up to 3 stacks |
| <img src="resources/sprites/pickups/guard.png" height="32" alt=""> | 守护盾徽 guard | 3% less damage taken, up to 3 stacks |
| <img src="resources/sprites/pickups/regen.png" height="32" alt=""> | 再生灵叶 regen | Heals 0.1 HP a second, up to 4 stacks |

Boosts and passive items last until you fall. A player who falls drops some of their weapons for others to take.

## Controls

| | Keyboard | Game controller | Touch | Mouse |
| --- | --- | --- | --- | --- |
| Walk | WASD or arrow keys | Left stick or D-pad | Floating joystick: put a thumb down anywhere in the left part of the screen | Hold the left button to walk toward the cursor |
| Dash | Space or Shift | South | Dash button, bottom right | Right button, or click the dash dial right of the hotbar |
| Pause, resume | Esc or P | Start | Pause button, top right | Pause button, top right |
| Weapon stats (desktop) | 1–6 | | | Hover a hotbar slot |
| Choose a reward | 1–3, or arrows and Enter | D-pad, South | Tap a card | Click a card |
| Menus | Arrows, Enter or Space, Backspace | D-pad, South, East | Tap | Click |

The keyboard and controller bindings are the input map in `game.yaml`; the touch joystick and the dash button are `ui/controls.touch.yaml`. Settings hold your leaderboard name, the music and sound volumes, haptics on touch devices, and reduce motion, which among other things turns off screen shake.

## Online leaderboard

On its first launch the game asks for a name for the rankings (3 to 20 letters, digits, `_` or `-`) and creates a guest account for it; later launches sign in silently with the session the device keeps (in its keychain or secure store; on the web, in the browser's storage). Every finished run goes to two boards, this week's (it resets on Monday 00:00 UTC) and all time, and the result says where it placed. 排行榜 on the title shows the top of each board, your rank and the players around it, and the settings change your name. Without a connection the game plays as before: the leaderboard says it is offline, and runs that could not be sent go on the next launch.

The server is `cmd/orbit-server`, configured in `deploy/`; [docs/deploy-server.md](docs/deploy-server.md) runs it on a small Linux VM behind Caddy.

## Building from source

You need Go 1.27 (see `go.mod`). NSGo and the game tools are Go tools of this module, so `go tool nsgo` works right after cloning. Platform SDKs are only needed for their targets (Xcode for macOS and iOS, the Android SDK for Android).

```sh
go tool nsgo dev                      # run with hot reload on this desktop
go tool nsgo dev -target web          # or in the browser, or another target
go tool nsgo build -target web        # a web build in dist/
go tool nsgo check                    # vet
go tool nsgo test ./...               # the rules, the bots and the view, headless
go tool game check                    # screens, atlases and file references
```

`nsgo.yaml` lists the build targets (Windows, Linux, Android, web, and macOS and iOS on a Mac) and `game.yaml` the export presets.

### Tests

The tests run without a window. Besides the unit tests, `sim/balance_test.go` and `bot/bot_test.go` play whole matches over several seeds and hold the game's feel to numbers: how hard the first minute is, how crowded the screen gets, how fast weapons grow, whether a typical run reaches minute ten, whether standing still or shuffling on one spot loses, whether the last minutes stay tense and how often the final boss falls. The simulation is deterministic but chaotic, and runs take different paths on amd64 and arm64, so CI runs them on both (Linux and macOS).

`TestRenderScreens` in `internal/view/` (`go tool nsgo test -run TestRenderScreens ./internal/view`) draws the title, play, a busy fight, a clash, the minimap, the final boss, a victory, the pause menu, a chest's offer and the results on a phone (844x390 with a notch on the left), a tablet (1180x820) and a desktop (1440x900) into `.game/shots/` with `gametest.RenderOps`. With `SHOTS_TEXT=1` it also writes `*_text.png` through the platform's own renderer where there is one, which shows the text that the software renderer's bitmap font, by design, only marks with placeholder boxes. The screenshots in this README come from it.

### Continuous integration and deployment

- `.github/workflows/ci.yml` checks, tests and builds on Linux and macOS for every pull request and every push to `main`, checks the web, Windows and Android targets, and keeps the WebAssembly within `benchmarks/web-budget.json`.
- `.github/workflows/pages.yml` builds the web version on every push to `main` and publishes it to GitHub Pages at orbit-academy.nsgo.games.

## Project layout

- `DESIGN.md`: the design contract. Rules, numbers, screens and resources are described there, and tests hold the code to it (for example, every file in `resources/` must be listed).
- `sim/`: the rules, pure and deterministic. `World.Step` advances one 1/60 s tick from one input per player; `sim/data.yaml` holds every tunable.
- `bot/`: the AI students, deciding from what they could see.
- `internal/view/`: the view, one package with one export, `Root`.
  - `game.go`: the loop, the input, the screens, the run and how the world's events turn into effects, sounds and haptics.
  - `camera.go`: the camera that follows the hero and the world-to-view projection.
  - `draw.go`, `looks.go`, `fx.go`, `ground.go`: drawing the world (ground, decorations, students, monsters, pickups, orbiting weapons, light), the per-entity animation state, the effects in flight, and each chapter's ground texture.
  - `view.go`: the canvas, its pointer handling, the title screen and the floating joystick.
  - `ui.go`, `result.go`: the HUD and menus, the result's count-up and the build view shared with the pause menu, laid out by `gameui` from `ui/*.screen.yaml` and `ui/strings.<locale>.yaml` (one string table per language, English the source) with per-device nodes and checked at its reference sizes.
  - `art.go`, `audio.go`, `profile.go`: the art and sounds in `resources/`, and the saved settings, hints and best runs.
  - `online.go`: the online leaderboard's screens: the name prompt, the leaderboard view, the name in the settings and the result's submission.
- `internal/online/`: the game's client of the online backend: the guest account, the name, submitting runs and reading the boards.
- `internal/server/`, `cmd/orbit-server/`: the online backend, composing the game layer's accounts and self-hosted leaderboard with the usernames; `deploy/` holds its configuration, systemd unit and Caddyfile.
- `main.go`, `project.go`, `files.go`: the entry point, the parsed `game.yaml`, and the embedded data the view reads as it starts (`ui/`, the atlases' JSON, the ground textures), which stays at the root where the game tools expect it and which `go:embed` cannot reach from `internal/view/`.
- `ui/`: the screen files, the string table and the touch layout `ui/controls.touch.yaml`.
- `resources/`, `assets/`: the art and audio, listed in `DESIGN.md` and credited in `resources/CREDITS.md`.
- `docs/screenshots/`: the images in this README; `docs/deploy-server.md`: deploying the online backend.

## Status

Playable from the title to a cleared or lost run on desktop, mobile and the web. What comes next is tracked in the [issues](https://github.com/nsgo-dev/orbit-academy-game/issues), milestone by milestone: a complete run first (choosing upgrades, a growth curve that lasts the whole run, results that show your build), then reasons to come back, more content, and a release.

Before a pull request, run the checks in `AGENTS.md` and keep `DESIGN.md` in step with the code.

## License

The code is MIT (`LICENSE`). The art, animation, music and sound effects in `resources/` and `assets/` are CC BY 4.0 (`LICENSE-ASSETS.md`); they were generated with AI models and post-processed, and `resources/CREDITS.md` records how each was made.
