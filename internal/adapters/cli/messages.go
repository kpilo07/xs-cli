package cli

import "github.com/eptech/xs/internal/domain"

// execDoneMsg se envía desde la goroutine de ejecución cuando el proceso termina.
type execDoneMsg struct {
	result *domain.ExecutionResult
}

// execErrMsg se envía si ocurrió un error interno al despachar la ejecución
// (distinto de un error del proceso en sí, que va dentro de ExecutionResult).
type execErrMsg struct {
	err error
}

// debounceMsg se envía 1 s después de cada keystroke que modifica el código.
// Si seq coincide con m.debounceSeq en ese momento, significa que no hubo
// más cambios y se dispara la ejecución automática.
type debounceMsg struct {
	seq uint64
}

// clearClipMsg se envía 2 s después de copiar al portapapeles para borrar
// el mensaje de confirmación del status bar.
type clearClipMsg struct{}
