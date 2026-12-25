//go:build !windows

// Package dylib opens shared libraries at run time, for the local models that
// load their runtime without cgo.
package dylib

import "github.com/ebitengine/purego"

// Open loads the library at name and returns its handle.
func Open(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}
