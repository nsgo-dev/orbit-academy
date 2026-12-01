package main

import (
	"embed"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/orbit-academy/internal/view"
)

// files holds the data the view reads as it starts: the HUD and menu screens and their strings, which game check also lays out at its reference sizes; the on-screen joystick, which floats to where the left thumb lands in the left part of the screen; the Aseprite JSON of every animated atlas, whose images stay in resources/ and load as "asset:" URIs, so the binary does not carry them twice; and the three ground textures. They stay at the project root, where the game tools look for them, and go:embed cannot reach them from internal/view, so the root embeds them and hands them over.
//
//go:embed ui/*.screen.yaml ui/strings.zh-Hans.yaml ui/controls.touch.yaml resources/sprites/chars/*.json resources/sprites/monsters/*.json resources/ground/*.jpg
var files embed.FS

// Root is the game's root NSGo component: the view, given the project file and the data above.
func Root(cx *core.Scope) core.Node { return view.Root(cx, Project, files) }
