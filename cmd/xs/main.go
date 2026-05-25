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
	flagPy  := flag.Bool("py", false, "Arranca el playground en modo Python")
	flagGo  := flag.Bool("go", false, "Arranca el playground en modo Go")
	flagVer := flag.Bool("version", false, "Muestra la versión de xs")
	flag.Usage = usage
	flag.Parse()

	if *flagVer {
		fmt.Printf("xs versión %s\n", version)
		os.Exit(0)
	}

	// ── Determinar lenguaje ─────────────────────────────────────────────────
	lang := domain.LangJavaScript
	switch {
	case *flagPy:
		lang = domain.LangPython
	case *flagGo:
		lang = domain.LangGo
	}

	// ── Obtener ejecutor ────────────────────────────────────────────────────
	// registry.Get solo falla si el lenguaje no está registrado (error de código,
	// no de usuario). La ausencia del binario se gestiona en la WelcomeScreen.
	registry := runtime.DefaultRegistry()
	executor, err := registry.Get(lang)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ %s\n", err)
		os.Exit(1)
	}

	// ── Sesión de dominio ───────────────────────────────────────────────────
	session := domain.NewSession(lang, domain.DefaultCode(lang))
	session.Runtime = executor.RuntimeName()

	// ── Arrancar TUI con la pantalla de bienvenida ──────────────────────────
	welcome := cli.NewWelcomeModel(session, executor)

	p := tea.NewProgram(
		welcome,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(), // necesario para el clic en la bienvenida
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

Atajos de teclado:
  Ctrl+R       Ejecutar el código
  Ctrl+Y       Copiar output al portapapeles
  Ctrl+D       Duplicar línea
  Ctrl+/       Toggle comment
  Shift+Tab    Dedent
  Ctrl+↑/↓     Mover línea arriba/abajo
  Alt+↑/↓      Scroll del output
  Ctrl+L       Limpiar output
  Ctrl+C       Salir
`, version)
}
