// xs — multilanguage playground for the terminal.
//
// Uso:
//
//	xs          # JavaScript/TypeScript (bun o node)
//	xs --py     # Python
//	xs --go     # Go
//	xs --help   # Ayuda
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eptech/xs/internal/adapters/cli"
	"github.com/eptech/xs/internal/adapters/runtime"
	"github.com/eptech/xs/internal/domain"
)

const version = "0.1.0"

func main() {
	// ── Flags ──────────────────────────────────────────────────────────────
	flagPy   := flag.Bool("py", false, "Arranca el playground en modo Python")
	flagGo   := flag.Bool("go", false, "Arranca el playground en modo Go")
	flagVer  := flag.Bool("version", false, "Muestra la versión de xs")
	flag.Usage = usage
	flag.Parse()

	if *flagVer {
		fmt.Printf("xs versión %s\n", version)
		os.Exit(0)
	}

	// ── Determinar lenguaje ─────────────────────────────────────────────────
	lang := domain.LangJavaScript // por defecto
	switch {
	case *flagPy:
		lang = domain.LangPython
	case *flagGo:
		lang = domain.LangGo
	}

	// ── Wiring: construir ejecutores y seleccionar el adecuado ──────────────
	registry := runtime.DefaultRegistry()

	exec, err := registry.Get(lang)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ %s\n\n", err)
		fmt.Fprintf(os.Stderr, "Asegúrate de tener instalado el runtime correspondiente:\n")
		switch lang {
		case domain.LangJavaScript:
			fmt.Fprintf(os.Stderr, "  • bun  → https://bun.sh\n")
			fmt.Fprintf(os.Stderr, "  • node → https://nodejs.org\n")
		case domain.LangPython:
			fmt.Fprintf(os.Stderr, "  • python3 / python\n")
		case domain.LangGo:
			fmt.Fprintf(os.Stderr, "  • go → https://go.dev\n")
		}
		os.Exit(1)
	}

	// ── Crear sesión de dominio ─────────────────────────────────────────────
	session := domain.NewSession(lang, domain.DefaultCode(lang))
	session.Runtime = exec.RuntimeName()

	// ── Construir modelo de Bubble Tea y arrancar el programa ───────────────
	model := cli.NewModel(session, exec)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // pantalla alternativa (no contamina el scroll)
		tea.WithMouseCellMotion(), // soporte de ratón para el viewport
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error al arrancar xs: %v\n", err)
		os.Exit(1)
	}
}

// usage muestra la ayuda del comando.
func usage() {
	fmt.Fprintf(os.Stderr, `xs — Multilanguage playground para la terminal v%s

Uso:
  xs [flags]

Flags:
  --py       Modo Python (python3/python)
  --go       Modo Go (go run)
  --version  Muestra la versión
  --help     Muestra esta ayuda

Sin flags: modo JavaScript/TypeScript (bun → node)

Atajos de teclado en la TUI:
  Ctrl+R     Ejecutar el código
  Tab        Alternar entre editor y panel de output
  Ctrl+L     Limpiar el panel de output
  Ctrl+C     Salir
`, version)
}
