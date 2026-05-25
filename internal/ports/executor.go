// Package ports define las interfaces (puertos) de la arquitectura hexagonal.
// Estas interfaces representan los contratos que el dominio expone hacia el exterior,
// sin acoplar la lógica central a ninguna implementación concreta.
package ports

import (
	"context"

	"github.com/eptech/xs/internal/domain"
)

// Executor es el puerto primario para ejecutar fragmentos de código.
// Cualquier runtime (Bun, Node, Python, Go) debe implementar esta interfaz.
type Executor interface {
	// Execute ejecuta el código dado y devuelve el resultado.
	// El contexto puede usarse para cancelar ejecuciones largas o timeout.
	Execute(ctx context.Context, code string) (*domain.ExecutionResult, error)

	// Language devuelve el lenguaje que maneja este ejecutor.
	Language() domain.Language

	// RuntimeName devuelve el nombre del binario en uso (ej: "bun", "node", "python3").
	RuntimeName() string

	// IsAvailable comprueba si el binario del runtime está disponible en el sistema.
	IsAvailable() bool
}

// ExecutorRegistry es el puerto para obtener el ejecutor adecuado según el lenguaje.
// Actúa como factory/service-locator desacoplado de la UI.
type ExecutorRegistry interface {
	// Get devuelve el ejecutor registrado para el lenguaje dado.
	// Devuelve error si no hay ningún ejecutor disponible para ese lenguaje.
	Get(lang domain.Language) (Executor, error)

	// Register registra un ejecutor para un lenguaje.
	Register(lang domain.Language, exec Executor)
}
