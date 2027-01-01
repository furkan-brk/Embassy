//go:build windows

package main

import "golang.org/x/sys/windows"

// The console's default code page garbles the Turkish messages.
func init() { _ = windows.SetConsoleOutputCP(65001) }
