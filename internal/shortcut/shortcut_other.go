//go:build !linux && !freebsd && !windows

package shortcut

import "errors"

// Supported is false: there is no menu integration on this platform.
func Supported() bool { return false }

// Path is empty on unsupported platforms.
func Path() string { return "" }

// Exists is always false on unsupported platforms.
func Exists() bool { return false }

// Create always fails on unsupported platforms.
func Create(string) error { return errors.New("piattaforma non supportata") }
