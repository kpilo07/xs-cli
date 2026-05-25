package runtime

import (
	"context"
	"os/exec"

	"github.com/eptech/xs/internal/domain"
)

// JSExecutor implementa ports.Executor para JavaScript/TypeScript.
// Prioriza bun (soporte nativo de TypeScript sin transpilación),
// y cae a node si bun no está disponible.
type JSExecutor struct {
	binary string // "bun" o "node"
}

// NewJSExecutor detecta el runtime disponible y devuelve un JSExecutor listo.
func NewJSExecutor() *JSExecutor {
	return &JSExecutor{
		binary: findBinary("bun", "node"),
	}
}

// Execute escribe el código en un archivo temporal y lo ejecuta con bun/node.
// bun soporta TypeScript nativo → usa .ts; node solo JS → usa .js.
func (e *JSExecutor) Execute(ctx context.Context, code string) (*domain.ExecutionResult, error) {
	if e.binary == "" {
		return &domain.ExecutionResult{
			Err: errNoBinary("bun o node"),
		}, nil
	}

	ext := ".js"
	if e.binary == "bun" {
		ext = ".ts"
	}

	result := execWithTempFile(ctx, code, ext, func(filePath string) *exec.Cmd {
		return exec.CommandContext(ctx, e.binary, filePath)
	})
	return result, nil
}

// Language retorna el lenguaje soportado.
func (e *JSExecutor) Language() domain.Language { return domain.LangJavaScript }

// RuntimeName retorna el nombre del binario en uso.
func (e *JSExecutor) RuntimeName() string {
	if e.binary == "" {
		return "bun/node (no disponible)"
	}
	return e.binary
}

// IsAvailable retorna true si hay un binario JS disponible.
func (e *JSExecutor) IsAvailable() bool { return e.binary != "" }
