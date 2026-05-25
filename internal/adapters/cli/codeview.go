package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eptech/xs/internal/domain"
)

// renderCode construye el panel del editor con syntax highlighting.
//
// Arquitectura dual-layer:
//   - El textarea gestiona todo el input (teclas, cursor, buffer de texto).
//   - Este renderer obtiene el valor del textarea y lo muestra con chroma,
//     por lo que NUNCA llamamos a textarea.View().
//
// Cursor: se muestra como bloque █ en la posición (cursorRow, cursorCol).
// La línea activa lleva fondo distinto; el resto usa highlighting de chroma.
func renderCode(
	code string,
	cursorRow, cursorCol int,
	lang domain.Language,
	width, height, scrollOffset int,
	s Styles,
) string {
	lines := strings.Split(code, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}

	// Gutter: " N ╎"  — ancho fijo según dígitos del total de líneas
	maxD := len(fmt.Sprintf("%d", len(lines)))
	gutterW := 1 + maxD + 2 // " " + dígitos + " ╎"

	// Ancho disponible para el código (sin gutter ni separador derecho │)
	contentW := width - gutterW - 1
	if contentW < 4 {
		contentW = 4
	}

	// Resaltar todas las líneas de una vez (más eficiente que línea a línea)
	hlLines := syntaxLines(code, lang, len(lines))

	var sb strings.Builder
	end := scrollOffset + height
	if end > len(lines) {
		end = len(lines)
	}

	for i := scrollOffset; i < end; i++ {
		num := fmt.Sprintf("%*d", maxD, i+1)

		if i == cursorRow {
			// ── Línea activa: fondo plano + cursor bloque ────────────────
			gutter := s.EditorCursorGutter.Render(" " + num + " ╎")
			content := renderCursorLine(lines[i], cursorCol, contentW, s)
			sb.WriteString(gutter + content + s.EditorSep.Render("│") + "\n")
		} else {
			// ── Resto de líneas: chroma highlighting ─────────────────────
			gutter := s.EditorGutter.Render(" " + num + " ╎")
			hl := ""
			if i < len(hlLines) {
				hl = hlLines[i]
			}
			content := padToWidth(hl, contentW)
			sb.WriteString(gutter + content + s.EditorSep.Render("│") + "\n")
		}
	}

	// Relleno cuando el archivo es más corto que el panel
	for i := end; i < scrollOffset+height; i++ {
		gutter := s.EditorGutter.Render(" " + strings.Repeat(" ", maxD) + " ╎")
		sb.WriteString(gutter + strings.Repeat(" ", contentW) + s.EditorSep.Render("│") + "\n")
	}

	return sb.String()
}

// renderCursorLine renderiza la línea donde está el cursor.
// Aplica fondo de línea activa y un cursor de bloque sobre el carácter actual.
func renderCursorLine(line string, col, contentW int, s Styles) string {
	runes := []rune(line)
	if col > len(runes) {
		col = len(runes)
	}

	before := string(runes[:col])
	cursorChar := " " // cursor al final de la línea
	after := ""

	if col < len(runes) {
		cursorChar = string(runes[col])
		after = string(runes[col+1:])
	}

	// Relleno para que el fondo cubra hasta contentW
	used := lipgloss.Width(before) + 1 + lipgloss.Width(after)
	if pad := contentW - used; pad > 0 {
		after += strings.Repeat(" ", pad)
	}

	return s.EditorCursorLineBg.Render(before) +
		s.EditorCursor.Render(cursorChar) +
		s.EditorCursorLineBg.Render(after)
}

// syntaxLines resalta el código con chroma y devuelve un slice de strings ANSI,
// uno por línea física. Garantiza len(result) >= n.
func syntaxLines(code string, lang domain.Language, n int) []string {
	highlighted := highlightCode(code, lang)
	ls := strings.Split(strings.TrimRight(highlighted, "\n"), "\n")
	for len(ls) < n {
		ls = append(ls, "")
	}
	return ls
}

// padToWidth rellena s con espacios hasta alcanzar w caracteres visibles.
// Es ANSI-aware: usa lipgloss.Width para medir (ignora códigos de escape).
func padToWidth(s string, w int) string {
	if d := w - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// computeScrollOffset mantiene el cursor visible dentro del viewport del editor.
// Guarda contra viewH <= 0: si el editor aún no tiene dimensiones reales
// (antes del primer WindowSizeMsg) devuelve 0 para no saltar el offset.
func computeScrollOffset(cursorRow, scrollOffset, viewH int) int {
	if viewH <= 0 {
		return 0
	}
	if cursorRow < scrollOffset {
		return cursorRow
	}
	if cursorRow >= scrollOffset+viewH {
		return cursorRow - viewH + 1
	}
	return scrollOffset
}
