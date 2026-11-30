# 星环学院 Orbit Academy

A top-down 2D arena survival game on an endless map, built with [NSGo](https://github.com/nsgo-dev/nsgo) and [`github.com/nsgo-dev/game`](https://github.com/nsgo-dev/game). You walk an academy mage through sunlit courtyards, enchanted woods and crystal ruins while enchanted weapons orbit you on their own; monsters swarm in, other students roam the same map, and pickups grow your orbiting arsenal. `DESIGN.md` is the design contract (module `github.com/nsgo-dev/orbit-academy`).

## Controls

| | Keyboard | Game controller | Touch | Mouse |
| --- | --- | --- | --- | --- |
| Walk | WASD or arrow keys | Left stick or D-pad | Floating joystick: put a thumb down anywhere in the left part of the screen | Hold the left button to walk toward the cursor |
| Pause, resume | Esc or P | Start | Pause button, top right | Pause button, top right |
| Weapon stats (desktop) | 1–6 | | | Hover a hotbar slot |
| Menus | Arrows, Enter or Space, Backspace | D-pad, South, East | Tap | Click |

The keyboard and controller bindings are the input map in `game.yaml`; the touch joystick is `ui/controls.touch.yaml`.

## Running and testing

```sh
go tool nsgo dev                      # run with hot reload on this desktop
go tool nsgo dev -target web          # or another target
go tool nsgo check                    # vet
go tool nsgo test ./...               # the rules, the bots and the view, headless
go tool game check                    # screens, atlases and file references
```

`TestRenderScreens` draws the title, play at the start, a busy fight, a clash, the pause menu and the result on a phone (844x390 with a notch on the left), a tablet (1180x820) and a desktop (1440x900) into `.game/shots/` with `gametest.RenderOps`; with `SHOTS_TEXT=1` it also writes `*_text.png` through the platform's own renderer where there is one, which shows the Chinese text that the software renderer's bitmap font, by design, only marks with placeholder boxes.

## Layout

- `sim/`: the rules, pure and deterministic. `World.Step` advances one 1/60 s tick from one input per player; `sim/data.yaml` holds every tunable.
- `bot/`: the AI students, deciding from what they could see.
- `game.go`: the game: the loop, the input, the screens, the run and how the world's events turn into effects, sounds and haptics.
- `camera.go`: the camera that follows the hero and the world-to-view projection.
- `draw.go`, `looks.go`, `fx.go`: drawing the world (ground, decorations, students, monsters, pickups, orbiting weapons, light), the per-entity animation state, and the effects in flight.
- `view.go`: the canvas, its pointer handling, the title screen and the floating joystick.
- `ui.go`, `ui/*.screen.yaml`, `ui/strings.zh-Hans.yaml`: the HUD and menus, laid out by `gameui` from screen files with per-device nodes and checked at its reference sizes.
- `art.go`, `audio.go`, `profile.go`: the art and sounds in `resources/`, and the saved settings and best runs.
- `project.go`, `main.go`: the parsed `game.yaml` and the entry point.
- `resources/`, `assets/`: the art and audio, listed in `DESIGN.md` and credited in `resources/CREDITS.md`.
