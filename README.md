# xs — Multilanguage Playground para la Terminal

> Un scratchpad interactivo de código directamente en tu terminal. Sin navegadores, sin IDEs, sin fricción.

```
╭──────────────────────────────────────────────── xs playground ──── JS/TS ── bun ╮
│ ● Editor [activo]                                                                │
│  1 │ // xs playground — JavaScript/TypeScript                                   │
│  2 │ console.log("Hola desde xs 🚀");                                           │
│  3 │                                                                             │
│  4 │ const suma = (a: number, b: number): number => a + b;                      │
│  5 │ console.log("2 + 3 =", suma(2, 3));                                        │
╰──────────────────────────────────────────────────────────────────────────────────╯
╭──────────────────────────────────────────────────────────────────────────────────╮
│ ✓ Output  (42ms)                                                                 │
│   Hola desde xs 🚀                                                               │
│   2 + 3 = 5                                                                      │
╰──────────────────────────────────────────────────────────────────────────────────╯
  Ctrl+R ejecutar · Tab cambiar panel · Ctrl+L limpiar · Ctrl+C salir
```

## Características

- 🚀 **Tres lenguajes**: JavaScript/TypeScript, Python y Go
- ⚡ **Detección automática de runtime**: prefiere `bun` sobre `node`, `python3` sobre `python`
- 🎨 **TUI estética** con Bubble Tea + Lipgloss (tema Catppuccin Mocha)
- 📐 **Arquitectura Hexagonal** (Ports & Adapters) — limpia y extensible
- 🔒 **Sin CGO** — binario estático, máxima portabilidad
- ⌚ **Timeout de 30s** por ejecución para evitar procesos colgados

## Instalación

### Desde código fuente

```bash
git clone https://github.com/eptech/xs
cd xs
make install    # instala en $GOPATH/bin
```

### Binario directo

```bash
make build      # genera ./bin/xs
./bin/xs
```

## Uso

```bash
xs           # JavaScript/TypeScript (bun o node)
xs --py      # Python
xs --go      # Go
xs --version # Versión
xs --help    # Ayuda
```

## Atajos de teclado

| Atajo       | Acción                              |
|-------------|-------------------------------------|
| `Ctrl+R`    | Ejecutar el código                  |
| `Tab`       | Alternar entre editor y output      |
| `Ctrl+L`    | Limpiar el panel de output          |
| `Ctrl+C`    | Salir del playground                |
| `Alt+↑/↓`   | Scroll en el panel de output        |

## Runtimes requeridos

| Flag   | Prioridad             | Instalar                                                       |
|--------|-----------------------|----------------------------------------------------------------|
| (nada) | `bun` → `node`        | [bun.sh](https://bun.sh) / [nodejs.org](https://nodejs.org)   |
| `--py` | `python3` → `python`  | [python.org](https://python.org)                               |
| `--go` | `go`                  | [go.dev](https://go.dev)                                       |

## Arquitectura

```
xs-cli/
├── cmd/xs/              # Punto de entrada: parseo de flags y wiring
├── internal/
│   ├── domain/          # Modelos puros: Session, Language, ExecutionResult
│   ├── ports/           # Interfaces: Executor, ExecutorRegistry
│   └── adapters/
│       ├── cli/         # TUI: Model (Bubble Tea), Styles (Lipgloss), Keys
│       └── runtime/     # Ejecutores: JS (bun/node), Python, Go + Registry
└── go.mod
```

### Principios de diseño

- **Hexagonal Architecture**: el dominio (`domain/`) no importa nada de la UI ni del OS.
- **Composición en `main`**: el wiring ocurre únicamente en `cmd/xs/main.go`.
- **Goroutines seguras**: la ejecución de código corre en una goroutine separada y se comunica con la TUI mediante mensajes Bubble Tea (`tea.Cmd` → `tea.Msg`).

## Desarrollo

```bash
make run        # JS/TS
make run-py     # Python
make run-go     # Go
make fmt        # gofmt
make vet        # go vet
make test       # tests
```

## Licencia

MIT
