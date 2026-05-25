package runtime

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/eptech/xs/internal/domain"
)

// PythonExecutor implementa ports.Executor para Python.
// Busca python3 primero; si no está disponible, usa python.
type PythonExecutor struct {
	binary string // "python3" o "python"
}

// NewPythonExecutor detecta el runtime de Python disponible.
func NewPythonExecutor() *PythonExecutor {
	return &PythonExecutor{
		binary: findBinary("python3", "python"),
	}
}

// Execute escribe el código en un .py temporal y lo ejecuta.
func (e *PythonExecutor) Execute(ctx context.Context, code string) (*domain.ExecutionResult, error) {
	if e.binary == "" {
		return &domain.ExecutionResult{
			Err: errNoBinary("python3 o python"),
		}, nil
	}

	result := execWithTempFile(ctx, code, ".py", func(filePath string) *exec.Cmd {
		// -u: unbuffered output (importante para ver prints en tiempo real)
		return exec.CommandContext(ctx, e.binary, "-u", filePath)
	})
	return result, nil
}

// Language retorna el lenguaje soportado.
func (e *PythonExecutor) Language() domain.Language { return domain.LangPython }

// RuntimeName retorna el nombre del binario en uso.
func (e *PythonExecutor) RuntimeName() string {
	if e.binary == "" {
		return "python3/python (no disponible)"
	}
	return e.binary
}

// IsAvailable retorna true si hay un binario Python disponible.
func (e *PythonExecutor) IsAvailable() bool { return e.binary != "" }

// errNoBinary crea un error descriptivo cuando ningún binario fue encontrado.
func errNoBinary(name string) error {
	return fmt.Errorf("no se encontró %s en el PATH del sistema", name)
}
