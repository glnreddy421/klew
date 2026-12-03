//go:build !darwin

package main

import "errors"

// The desktop app ships for macOS only; these keep other builds compiling.

func originalAppPath(string) string { return "" }

func moveToTrash(string) error { return errors.New("moving to the Trash needs macOS") }
