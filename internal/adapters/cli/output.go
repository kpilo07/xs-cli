package cli

import (
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/eptech/xs/internal/domain"
)

// parseErrorLine busca el primer número de línea del código fuente en el
// mensaje de error del proceso. Devuelve el índice 0-based o -1 si no lo encuentra.
//
// Formatos reconocidos:
//
//	Python  →  File "…", line N, in …
//	JS/Node →  /tmp/xs….js:N:  |  at … (:N:M)
//	Go      →  ./xs….go:N:M:
func parseErrorLine(output string, lang domain.Language) int {
	var pat *regexp.Regexp
	switch lang {
	case domain.LangPython:
		pat = regexp.MustCompile(`File ".*?", line (\d+)`)
	case domain.LangJavaScript:
		// bun produce .ts, node produce .js
		pat = regexp.MustCompile(`\.[jt]s:(\d+):`)
	case domain.LangGo:
		pat = regexp.MustCompile(`\.go:(\d+):`)
	default:
		return -1
	}

	m := pat.FindStringSubmatch(output)
	if len(m) < 2 {
		return -1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 {
		return -1
	}
	return n - 1 // convertir a índice 0-based
}

// copyToClipboard copia text al portapapeles del sistema usando la
// herramienta disponible: pbcopy (macOS), clip (Windows),
// wl-copy, xclip o xsel (Linux/BSD).
func copyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "windows":
		cmd = exec.Command("clip")
	default: // Linux / BSD
		if path, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command(path)
		} else if path, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command(path, "-selection", "clipboard")
		} else if path, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command(path, "--clipboard", "--input")
		} else {
			return fmt.Errorf("no hay comando de portapapeles (instala wl-copy, xclip o xsel)")
		}
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
