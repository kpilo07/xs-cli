// Package domain contiene los modelos y la lógica central del playground.
// Es el núcleo de la arquitectura hexagonal: no depende de ningún framework
// externo ni de detalles de infraestructura (UI, OS, etc.).
package domain

import "time"

// Language representa el lenguaje de programación activo en la sesión.
type Language string

const (
	LangJavaScript Language = "javascript"
	LangPython     Language = "python"
	LangGo         Language = "go"
)

// String devuelve el nombre legible del lenguaje.
func (l Language) String() string {
	switch l {
	case LangJavaScript:
		return "JavaScript/TypeScript"
	case LangPython:
		return "Python"
	case LangGo:
		return "Go"
	default:
		return "Unknown"
	}
}

// DisplayName devuelve una etiqueta corta para la UI.
func (l Language) DisplayName() string {
	switch l {
	case LangJavaScript:
		return "JS/TS"
	case LangPython:
		return "Python"
	case LangGo:
		return "Go"
	default:
		return "???"
	}
}

// FileExtension devuelve la extensión de archivo asociada al lenguaje.
func (l Language) FileExtension() string {
	switch l {
	case LangJavaScript:
		return ".js"
	case LangPython:
		return ".py"
	case LangGo:
		return ".go"
	default:
		return ".txt"
	}
}

// ExecutionStatus indica el estado de una ejecución.
type ExecutionStatus string

const (
	StatusIdle    ExecutionStatus = "idle"
	StatusRunning ExecutionStatus = "running"
	StatusSuccess ExecutionStatus = "success"
	StatusError   ExecutionStatus = "error"
)

// ExecutionResult encapsula el resultado de ejecutar un fragmento de código.
type ExecutionResult struct {
	// Stdout es la salida estándar del proceso.
	Stdout string
	// Stderr es la salida de error del proceso.
	Stderr string
	// ExitCode es el código de salida del proceso (0 = éxito).
	ExitCode int
	// Duration es el tiempo que tardó la ejecución.
	Duration time.Duration
	// Err es cualquier error interno (no del proceso) al intentar ejecutar.
	Err error
}

// Output combina Stdout y Stderr para mostrar en la UI.
// Si hay un error interno, lo antepone.
func (r *ExecutionResult) Output() string {
	if r.Err != nil {
		return "❌ Error interno: " + r.Err.Error()
	}
	out := r.Stdout
	if r.Stderr != "" {
		if out != "" {
			out += "\n"
		}
		out += r.Stderr
	}
	return out
}

// IsSuccess retorna true si el proceso terminó sin errores internos ni de exit code.
func (r *ExecutionResult) IsSuccess() bool {
	return r.Err == nil && r.ExitCode == 0
}

// Session representa una sesión activa del playground.
// Mantiene el estado del código actual, el lenguaje activo y el historial
// de ejecuciones.
type Session struct {
	// Language es el lenguaje de programación activo.
	Language Language
	// Code es el contenido actual del editor.
	Code string
	// History es el registro de ejecuciones anteriores (más reciente al final).
	History []HistoryEntry
	// Status es el estado actual de la sesión.
	Status ExecutionStatus
	// Runtime es el nombre del ejecutor en uso (ej: "bun", "node", "python3").
	Runtime string
}

// HistoryEntry es una entrada en el historial de ejecuciones.
type HistoryEntry struct {
	Code      string
	Result    ExecutionResult
	Timestamp time.Time
}

// NewSession crea una nueva sesión con el lenguaje y código inicial indicados.
func NewSession(lang Language, initialCode string) *Session {
	return &Session{
		Language: lang,
		Code:     initialCode,
		History:  make([]HistoryEntry, 0),
		Status:   StatusIdle,
	}
}

// RecordExecution añade el resultado de una ejecución al historial.
func (s *Session) RecordExecution(code string, result ExecutionResult) {
	s.History = append(s.History, HistoryEntry{
		Code:      code,
		Result:    result,
		Timestamp: time.Now(),
	})
}

// DefaultCode devuelve un snippet de ejemplo según el lenguaje.
func DefaultCode(lang Language) string {
	switch lang {
	case LangJavaScript:
		return `// xs playground — TypeScript (bun) / JavaScript (node)
console.log("Hola desde xs 🚀");

const suma = (a: number, b: number): number => a + b;
console.log("2 + 3 =", suma(2, 3));
`
	case LangPython:
		return `# xs playground — Python
print("Hola desde xs 🚀")

def suma(a, b):
    return a + b

print(f"2 + 3 = {suma(2, 3)}")
`
	case LangGo:
		return `package main

import "fmt"

func main() {
	fmt.Println("Hola desde xs 🚀")

	suma := func(a, b int) int { return a + b }
	fmt.Printf("2 + 3 = %d\n", suma(2, 3))
}
`
	default:
		return ""
	}
}
