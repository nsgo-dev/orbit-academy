//go:build !nsgominigame

package view

import "github.com/nsgo-dev/nsgo/core"

// miniGame reports whether the game is built as a mini game (minigame.go): this build is not one.
const miniGame = false

// prefetchImage has the platform load src and keep its bytes for the views that draw it next, and tells done whether it loaded.
func prefetchImage(cx *core.Scope, src core.ImageSource, done func(ok bool)) {
	cx.PrefetchImage(src, done)
}
