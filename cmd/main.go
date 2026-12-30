package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"that-annoying-config-is-gone/internal/allowlist"
	"that-annoying-config-is-gone/internal/backup"
	"that-annoying-config-is-gone/internal/configscan"
	"that-annoying-config-is-gone/internal/instance"
	"that-annoying-config-is-gone/internal/match"
	"that-annoying-config-is-gone/internal/modscan"
	"that-annoying-config-is-gone/internal/report"
	"that-annoying-config-is-gone/internal/usage"
)

func main() {
	setupConsole()

	pathFlag := flag.String("path", "", "carpeta de la instancia (default: la carpeta actual)")
	yesFlag := flag.Bool("yes", false, "mover huerfanas sin preguntar y sin pausar al final (para pre-launch hooks)")
	flag.Parse()

	code := safeRun(*pathFlag, *yesFlag)

	// con --yes no hay nadie ahí para apretar Enter
	if !*yesFlag {
		pause()
	}
	os.Exit(code)
}

func safeRun(path string, yes bool) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("\nOcurrió un error inesperado:", r)
			fmt.Println("Guarda este mensaje y avísale a quien te dio esta herramienta.")
			code = 1
		}
	}()
	return run(path, yes)
}

func run(pathFlag string, yes bool) int {
	dir := pathFlag
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Println("No pude leer la carpeta actual:", err)
			return 1
		}
		dir = cwd
	}

	root, err := instance.Detect(dir)
	if err != nil {
		if pathFlag == "" {
			fmt.Println(`No encontré las carpetas "mods" y "config" acá.

Copia este .exe a la raíz de tu instancia de Minecraft (la carpeta
donde están "mods" y "config") y ejecútalo desde ahí.`)
		} else {
			fmt.Printf("No encontré las carpetas \"mods\" y \"config\" en %s\n", dir)
		}
		return 1
	}

	mods, modWarnings, err := modscan.Scan(root.ModsDir)
	if err != nil {
		fmt.Println("No pude leer la carpeta mods/:", err)
		return 1
	}
	fmt.Printf("Mods activos detectados: %d\n", len(mods))

	entries, err := configscan.Scan(root.ConfigDir)
	if err != nil {
		fmt.Println("No pude leer la carpeta config/:", err)
		return 1
	}

	allow, err := allowlist.Load(root.Path)
	if err != nil {
		fmt.Println("No pude leer ni crear", allowlist.FileName+", sigo con los valores por defecto:", err)
		allow = allowlist.Defaults()
	}

	jars := make([]string, len(mods))
	for i, m := range mods {
		jars[i] = m.JarPath
	}
	results := match.Categorize(mods, entries, allow, func(names []string) (map[string]usage.Hit, []string) {
		return usage.Find(jars, names)
	})
	report.PrintSummary(os.Stdout, results, modWarnings)

	orphanCount := 0
	for _, r := range results {
		if r.Category == match.Orphan {
			orphanCount++
		}
	}

	if orphanCount == 0 {
		fmt.Println("No hay nada huérfano para mover. Todo en orden.")
		return 0
	}

	if yes {
		fmt.Printf("Moviendo %d configs huérfanas a %s\\<fecha>\\...\n", orphanCount, root.BackupsDir)
	} else if !confirm(fmt.Sprintf("¿Mover %d configs huérfanas a %s\\<fecha>\\? [s/N]: ", orphanCount, root.BackupsDir)) {
		fmt.Println("No se movió nada.")
		return 0
	}

	backupDir, moved, err := backup.Move(root, results, modWarnings)
	if err != nil {
		fmt.Println("Hubo un error moviendo archivos:", err)
		fmt.Println("Revisa el estado de config/ y de", backupDir, "antes de seguir.")
		return 1
	}

	fmt.Printf("\nListo. Se movieron %d elementos a:\n  %s\n", len(moved), backupDir)
	fmt.Println("Si algún mod se rompe, restaurá esos archivos a mano desde ahí.")
	return 0
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "si" || line == "sí" || line == "y" || line == "yes"
}

func pause() {
	fmt.Print("\nPresiona Enter para salir...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
