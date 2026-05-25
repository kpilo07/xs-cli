// Package runtime contiene los adaptadores de ejecución de código.
// Cada archivo implementa el puerto Executor para un lenguaje/runtime concreto.
package runtime

import (
	"fmt"

	"github.com/eptech/xs/internal/domain"
	"github.com/eptech/xs/internal/ports"
)

// Registry implementa ports.ExecutorRegistry.
// Gestiona el mapa de lenguaje → ejecutor disponible.
type Registry struct {
	executors map[domain.Language]ports.Executor
}

// NewRegistry crea un nuevo registro vacío.
func NewRegistry() *Registry {
	return &Registry{
		executors: make(map[domain.Language]ports.Executor),
	}
}

// Register registra un ejecutor para un lenguaje.
func (r *Registry) Register(lang domain.Language, exec ports.Executor) {
	r.executors[lang] = exec
}

// Get devuelve el ejecutor para el lenguaje dado.
// Devuelve error si no existe o no está disponible en el sistema.
func (r *Registry) Get(lang domain.Language) (ports.Executor, error) {
	exec, ok := r.executors[lang]
	if !ok {
		return nil, fmt.Errorf("no hay ejecutor registrado para el lenguaje: %s", lang)
	}
	if !exec.IsAvailable() {
		return nil, fmt.Errorf("el runtime '%s' no está disponible en este sistema", exec.RuntimeName())
	}
	return exec, nil
}

// DefaultRegistry construye y devuelve un Registry con todos los ejecutores
// configurados según disponibilidad del sistema. Esta es la función de
// composición (wiring) que une puertos con adaptadores.
func DefaultRegistry() *Registry {
	r := NewRegistry()

	// JavaScript/TypeScript: prefiere bun, cae a node
	jsExec := NewJSExecutor()
	r.Register(domain.LangJavaScript, jsExec)

	// Python: busca python3, luego python
	pyExec := NewPythonExecutor()
	r.Register(domain.LangPython, pyExec)

	// Go: usa go run con archivo temporal
	goExec := NewGoExecutor()
	r.Register(domain.LangGo, goExec)

	return r
}
