//go:build js

package main

// DefaultBaseDir is upstream's prefix in the browser's localStorage.
func DefaultBaseDir() string {
	return ".koikoi"
}
