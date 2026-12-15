//go:build js && wasm && !tinygo

package main

// collectionCount is -1, "not counted", in the standard Go build: reading the
// count there needs runtime.ReadMemStats, which made that WASM 14 KB larger
// (2026-12-14), and the checks require a collection after the build of a
// million objects only of the TinyGo build (scripts/check-wasm-nodes.mjs).
func collectionCount() int { return -1 }
