//go:build windows

// Package dylib opens shared libraries at run time, for the local models that
// load their runtime without cgo.
package dylib

import "syscall"

// Open loads the library at name and returns its handle.
func Open(name string) (uintptr, error) {
	handle, err := syscall.LoadLibrary(name)
	return uintptr(handle), err
}
