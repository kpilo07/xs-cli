package runtime

import (
	"context"
	"os/exec"
	"path/filepath"

	"github.com/eptech/xs/internal/domain"
)

// GoExecutor implementa ports.Executor para Go.
// Usa "go run" sobre un archivo temporal .go.
// El código debe tener package main y func main() para ejecutarse.
type GoExecutor struct {
	binary string // siempre "go"
}

// NewGoExecutor detecta si el binario "go" está disponible.
func NewGoExecutor() *GoExecutor {
	return &GoExecutor{
		binary: findBinary("go"),
	}
}

// Execute escribe el código en un archivo temporal _xs_main.go y lo ejecuta con "go run".
// Nota: "go run" requiere que el archivo tenga extensión .go y esté en un directorio
// sin go.mod conflictivo; usamos os.TempDir() directamente para el archivo.
func (e *GoExecutor) Execute(ctx context.Context, code string) (*domain.ExecutionResult, error) {
	if e.binary == "" {
		return &domain.ExecutionResult{
			Err: errNoBinary("go"),
		}, nil
	}

	result := execWithTempFile(ctx, code, ".go", func(filePath string) *exec.Cmd {
		// Trabajamos desde el directorio del archivo temporal para que
		// "go run" no encuentre conflictos con el go.mod del proyecto xs.
		cmd := exec.CommandContext(ctx, e.binary, "run", filepath.Base(filePath))
		cmd.Dir = filepath.Dir(filePath)
		return cmd
	})
	return result, nil
}

// Language retorna el lenguaje soportado.
func (e *GoExecutor) Language() domain.Language { return domain.LangGo }

// RuntimeName retorna el nombre del binario en uso.
func (e *GoExecutor) RuntimeName() string {
	if e.binary == "" {
		return "go (no disponible)"
	}
	return e.binary
}

// IsAvailable retorna true si el toolchain de Go está disponible.
func (e *GoExecutor) IsAvailable() bool { return e.binary != "" }
