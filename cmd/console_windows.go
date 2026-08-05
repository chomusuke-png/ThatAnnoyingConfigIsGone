//go:build windows

package main

import "syscall"

// setupConsole fuerza la consola de Windows a UTF-8. Sin esto, cmd.exe
// clásico (no Windows Terminal) puede mostrar las tildes y eñes de los
// mensajes como signos de interrogación o caracteres sueltos.
func setupConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	const cpUTF8 = 65001

	setConsoleOutputCP := kernel32.NewProc("SetConsoleOutputCP")
	setConsoleOutputCP.Call(uintptr(cpUTF8))

	setConsoleCP := kernel32.NewProc("SetConsoleCP")
	setConsoleCP.Call(uintptr(cpUTF8))
}
