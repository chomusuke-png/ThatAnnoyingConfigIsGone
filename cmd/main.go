// mod config cleaner: detecta configs huérfanas de mods de Minecraft que
// ya no están instalados, y las mueve (nunca las borra) a una carpeta de
// respaldo aparte. Pensado para correr con doble clic parado en la raíz
// de la instancia (donde están mods/ y config/).
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"modconfigcleaner/internal/allowlist"
	"modconfigcleaner/internal/backup"
	"modconfigcleaner/internal/configscan"
	"modconfigcleaner/internal/instance"
	"modconfigcleaner/internal/match"
	"modconfigcleaner/internal/modscan"
	"modconfigcleaner/internal/report"
)

func main() {
	setupConsole()

	// defer se ejecuta LIFO: primero se atrapa un panic si lo hay, recién
	// después se pausa. Así, pase lo que pase, la ventana nunca se cierra
	// sola sin que el usuario llegue a leer qué pasó.
	defer pause()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("\nOcurrió un error inesperado:", r)
			fmt.Println("Guardá este mensaje y avisale a quien te dio esta herramienta.")
		}
	}()

	run()
}

func run() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println("No pude leer la carpeta actual:", err)
		return
	}

	root, err := instance.Detect(cwd)
	if err != nil {
		fmt.Println(`No encontré las carpetas "mods" y "config" acá.

Copiá este .exe a la raíz de tu instancia de Minecraft (la carpeta
donde están "mods" y "config") y ejecutalo desde ahí.`)
		return
	}

	mods, modWarnings, err := modscan.Scan(root.ModsDir)
	if err != nil {
		fmt.Println("No pude leer la carpeta mods/:", err)
		return
	}
	fmt.Printf("Mods activos detectados: %d\n", len(mods))

	entries, err := configscan.Scan(root.ConfigDir)
	if err != nil {
		fmt.Println("No pude leer la carpeta config/:", err)
		return
	}

	allow, err := allowlist.Load(root.Path)
	if err != nil {
		fmt.Println("No pude leer ni crear", allowlist.FileName+", sigo con los valores por defecto:", err)
		allow = allowlist.Defaults()
	}

	results := match.Categorize(mods, entries, allow)
	report.PrintSummary(os.Stdout, results, modWarnings)

	orphanCount := 0
	for _, r := range results {
		if r.Category == match.Orphan {
			orphanCount++
		}
	}

	if orphanCount == 0 {
		fmt.Println("No hay nada huérfano para mover. Todo en orden.")
		return
	}

	if !confirm(fmt.Sprintf("¿Mover %d configs huérfanas a %s\\<fecha>\\? [s/N]: ", orphanCount, root.BackupsDir)) {
		fmt.Println("No se movió nada.")
		return
	}

	backupDir, moved, err := backup.Move(root, results, modWarnings)
	if err != nil {
		fmt.Println("Hubo un error moviendo archivos:", err)
		fmt.Println("Revisá el estado de config/ y de", backupDir, "antes de seguir.")
		return
	}

	fmt.Printf("\nListo. Se movieron %d elementos a:\n  %s\n", len(moved), backupDir)
	fmt.Println("Si algún mod se rompe, restaurá esos archivos a mano desde ahí.")
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "si" || line == "sí" || line == "y" || line == "yes"
}

func pause() {
	fmt.Print("\nPresioná Enter para salir...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
