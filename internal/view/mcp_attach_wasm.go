//go:build js && wasm

package view

import "github.com/nsgo-dev/nsgo/core"

// attachMCP attaches nothing on the web: the release build carries no MCP tools (mcp_attach.go).
func attachMCP(*core.Scope, *orbitGame) {}
