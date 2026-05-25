package runtime

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"time"

	"github.com/eptech/xs/internal/domain"
)

// execWithTempFile es un helper genérico que:
//  1. Escribe el código en un archivo temporal con la extensión dada.
//  2. Ejecuta el comando con el path al archivo temporal como argumento.
//  3. Captura stdout/stderr y el código de salida.
//  4. Limpia el archivo temporal al terminar.
func execWithTempFile(
	ctx context.Context,
	code string,
	ext string,
	buildCmd func(filePath string) *exec.Cmd,
) *domain.ExecutionResult {
	// Crear archivo temporal
	tmpFile, err := os.CreateTemp("", "xs-*"+ext)
	if err != nil {
		return &domain.ExecutionResult{Err: err}
	}
	defer os.Remove(tmpFile.Name())

	// Escribir código
	if _, err = tmpFile.WriteString(code); err != nil {
		tmpFile.Close()
		return &domain.ExecutionResult{Err: err}
	}
	tmpFile.Close()

	// Construir y ejecutar el comando
	cmd := buildCmd(tmpFile.Name())
	cmd.Env = os.Environ() // hereda el entorno del usuario

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	runErr := cmd.Run()
	duration := time.Since(start)

	result := &domain.ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: duration,
	}

	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			// Error real (binario no encontrado, etc.)
			result.Err = runErr
		}
	}

	return result
}

// findBinary busca el primer binario disponible en el PATH de la lista dada.
// Devuelve el nombre del primero encontrado, o "" si ninguno está disponible.
func findBinary(candidates ...string) string {
	for _, bin := range candidates {
		if path, err := exec.LookPath(bin); err == nil && path != "" {
			return bin
		}
	}
	return ""
}
