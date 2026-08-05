//go:build windows

package main

import "syscall"

// cmd.exe clásico (no Windows Terminal) sin esto muestra las tildes
// como signos de interrogación.
func setupConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	const cpUTF8 = 65001

	setConsoleOutputCP := kernel32.NewProc("SetConsoleOutputCP")
	setConsoleOutputCP.Call(uintptr(cpUTF8))

	setConsoleCP := kernel32.NewProc("SetConsoleCP")
	setConsoleCP.Call(uintptr(cpUTF8))
}
