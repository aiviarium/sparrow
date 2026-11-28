//go:build !linux

package main

// On other platforms the window's own key handler in index.html covers the combination.
func installHotkey(*App) {}
