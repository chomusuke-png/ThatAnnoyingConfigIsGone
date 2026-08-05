//go:build !windows

package main

// setupConsole no hace nada fuera de Windows: las terminales de
// Linux/macOS ya usan UTF-8 por defecto.
func setupConsole() {}
