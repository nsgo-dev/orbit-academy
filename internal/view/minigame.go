//go:build nsgominigame

package view

import "github.com/nsgo-dev/nsgo/core"

// miniGame reports whether the game is built as a WeChat or Douyin mini game. NSGo's core.Env has nothing that tells one apart at run time (Env.Simulated is true for mini programs and for a web build simulating another OS too), so this reads the nsgominigame build tag that nsgo build sets for its minigame_* targets.
const miniGame = true

// prefetchImage stands in for Scope.PrefetchImage in a mini game, where NSGo answers it (Scope.ImageSize, driver.ItemImageInfo) with wx.getImageInfo, an API of mini programs that WeChat's mini games do not have, and the missing function's undefined answer then panics the game (nsgo internal/platform/miniprogram/services.go:343-349, through services.go:34-36). It reads the file with Scope.ReadAsset instead, which loads the subpackage the file is in first and returns that load's failure (nsgo internal/platform/miniprogram/minigame_assets.go, gameAssets.locate), so a set whose subpackage did not download is marked failed and offers Retry as on the web, and a chapter's ground keeps its average colour until its texture can be drawn. The bytes are read once and dropped; the canvas image decodes the file the first time it is drawn, from the subpackage now on disk. Remove it once NSGo's mini game backend answers ImageSize itself.
func prefetchImage(cx *core.Scope, src core.ImageSource, done func(ok bool)) {
	cx.ReadAsset(src.URI, func(_ []byte, err error) { done(err == nil) })
}
