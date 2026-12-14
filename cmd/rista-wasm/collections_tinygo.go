//go:build js && wasm && tinygo

package main

import "github.com/naki0227/rista/internal/pace"

// collectionCount is the number of collections of the instance, the count
// that the pacer reads (internal/pace/pace_blocks.go).
func collectionCount() int { return int(pace.Collections()) }
