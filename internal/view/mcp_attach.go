//go:build !(js && wasm)

package view

import (
	"github.com/nsgo-dev/game/pkg/mcp"
	"github.com/nsgo-dev/nsgo/core"
)

// attachMCP attaches the game's MCP tools (the game layer's scenes, loop, input and state) under cx, so they appear when the game runs under go tool nsgo dev -automation. The web build leaves them out (mcp_attach_wasm.go): nothing drives it through MCP, and the package is about 0.8 MiB of its WebAssembly.
func attachMCP(cx *core.Scope, g *orbitGame) {
	if _, err := mcp.Attach(cx, mcp.Config{Loop: g.loop}); err != nil {
		panic(err)
	}
}
