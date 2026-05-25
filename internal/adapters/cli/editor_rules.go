package cli

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/bubbles/textarea"

	"github.com/eptech/xs/internal/domain"
)

// ─────────────────────────── Auto-cierre ────────────────────────────────────

// autoClosePairs define los pares de apertura → cierre que se auto-completan.
var autoClosePairs = map[rune]rune{
	'{': '}',
	'(': ')',
	'[': ']',
	'"': '"',
	'`': '`',
}

// handleAutoClose inserta el carácter de cierre tras el de apertura y deja
// el cursor entre ambos. Devuelve true si consumió el evento (par insertado).
//
// Ejemplo: usuario escribe { → textarea muestra {|} con el cursor en |.
func handleAutoClose(ta *textarea.Model, r rune) bool {
	closing, ok := autoClosePairs[r]
	if !ok {
		return false
	}

	ta.InsertRune(r)       // inserta apertura → cursor después de r
	ta.InsertRune(closing) // inserta cierre   → cursor después de closing

	// Retrocede 1 posición (CharOffset ya refleja la posición tras insertar closing)
	info := ta.LineInfo()
	if info.CharOffset > 0 {
		ta.SetCursor(info.CharOffset - 1)
	}
	return true
}

// ─────────────────────────── Auto-indent (Enter) ─────────────────────────────

// handleEnter realiza auto-indentación inteligente al pulsar Enter.
// Reglas por lenguaje:
//
//	JS/TS   → hereda espacios + 2 extra si la línea termina en {
//	Python  → hereda espacios + 4 extra si la línea termina en :
//	Go      → hereda tabs   + 1 tab extra si la línea termina en {
//
// Implementación: interceptamos Enter en el model padre ANTES de que llegue
// al textarea, por lo que el textarea nunca ve el evento KeyEnter original.
func handleEnter(ta *textarea.Model, lang domain.Language) {
	lines := strings.Split(ta.Value(), "\n")
	lineIdx := ta.Line()

	var currentLine string
	if lineIdx >= 0 && lineIdx < len(lines) {
		currentLine = lines[lineIdx]
	}

	// Heredar sangría base de la línea actual
	base := leadingWhitespace(currentLine)

	// Detectar si se necesita un nivel extra de indentación
	trimmed := strings.TrimRight(currentLine, " \t")
	extra := extraIndent(lang, trimmed)

	// Insertar newline (splitLine interno del textarea) + sangría
	ta.InsertRune('\n')
	if indent := base + extra; indent != "" {
		ta.InsertString(indent)
	}
}

// extraIndent devuelve la sangría adicional para el nuevo nivel de bloque,
// según el lenguaje y el último carácter significativo de la línea.
func extraIndent(lang domain.Language, trimmedLine string) string {
	switch lang {
	case domain.LangJavaScript:
		if strings.HasSuffix(trimmedLine, "{") {
			return "  " // 2 espacios (convención JS/TS)
		}
	case domain.LangPython:
		if strings.HasSuffix(trimmedLine, ":") {
			return "    " // 4 espacios (PEP 8)
		}
	case domain.LangGo:
		if strings.HasSuffix(trimmedLine, "{") {
			return "\t" // tab (gofmt)
		}
	}
	return ""
}

// leadingWhitespace devuelve los caracteres de espacio/tab que hay al inicio
// de una línea. Si la línea está vacía o es solo espacios, devuelve "".
func leadingWhitespace(line string) string {
	for i, r := range line {
		if !unicode.IsSpace(r) {
			return line[:i]
		}
	}
	return "" // línea vacía o solo espacios → no heredar sangría en blanco
}

// ─────────────────────────── Indentación ─────────────────────────────────────

// indentUnit devuelve la unidad de indentación del lenguaje.
func indentUnit(lang domain.Language) string {
	switch lang {
	case domain.LangGo:
		return "\t"
	case domain.LangPython:
		return "    " // 4 espacios
	default:
		return "  " // 2 espacios (JS/TS)
	}
}

// handleShiftTab elimina un nivel de indentación de la línea actual.
// Si la línea no empieza con la unidad completa, quita el prefijo de espacios
// que tenga (hasta un máximo de len(unit)).
func handleShiftTab(ta *textarea.Model, lang domain.Language) {
	lines := strings.Split(ta.Value(), "\n")
	row := ta.Line()
	if row < 0 || row >= len(lines) {
		return
	}
	line := lines[row]
	unit := indentUnit(lang)

	var toRemove int
	switch {
	case strings.HasPrefix(line, unit):
		toRemove = len(unit)
	case len(line) > 0 && line[0] == ' ':
		// quitar espacios sueltos (hasta la unidad completa)
		for toRemove < len(unit) && toRemove < len(line) && line[toRemove] == ' ' {
			toRemove++
		}
	case len(line) > 0 && line[0] == '\t':
		toRemove = 1
	}
	if toRemove == 0 {
		return
	}

	col := ta.LineInfo().CharOffset
	ta.SetCursor(0)
	for i := 0; i < toRemove; i++ {
		m, _ := (*ta).Update(tea.KeyMsg{Type: tea.KeyDelete})
		*ta = m
	}
	newCol := col - toRemove
	if newCol < 0 {
		newCol = 0
	}
	ta.SetCursor(newCol)
}

// ─────────────────────────── Comentar línea ──────────────────────────────────

// commentPrefix devuelve el prefijo de comentario de línea para el lenguaje.
func commentPrefix(lang domain.Language) string {
	switch lang {
	case domain.LangPython:
		return "# "
	default: // JS, Go
		return "// "
	}
}

// handleToggleComment añade o quita el prefijo de comentario en la línea actual.
func handleToggleComment(ta *textarea.Model, lang domain.Language) {
	lines := strings.Split(ta.Value(), "\n")
	row := ta.Line()
	if row < 0 || row >= len(lines) {
		return
	}
	line := lines[row]
	prefix := commentPrefix(lang)
	col := ta.LineInfo().CharOffset

	ta.SetCursor(0)
	if strings.HasPrefix(line, prefix) {
		// Quitar comentario: eliminar len(prefix) chars desde col 0
		for range prefix {
			m, _ := (*ta).Update(tea.KeyMsg{Type: tea.KeyDelete})
			*ta = m
		}
		newCol := col - len([]rune(prefix))
		if newCol < 0 {
			newCol = 0
		}
		ta.SetCursor(newCol)
	} else {
		// Añadir comentario: insertar prefix en col 0
		ta.InsertString(prefix)
		ta.SetCursor(col + len([]rune(prefix)))
	}
}

// ─────────────────────────── Duplicar línea ──────────────────────────────────

// handleDuplicateLine copia la línea actual y la pega inmediatamente debajo,
// dejando el cursor en la misma columna en la línea duplicada.
func handleDuplicateLine(ta *textarea.Model) {
	lines := strings.Split(ta.Value(), "\n")
	row := ta.Line()
	if row < 0 || row >= len(lines) {
		return
	}
	line := lines[row]
	col := ta.LineInfo().CharOffset

	// Ir al final de la línea actual → insertar newline + copia
	ta.SetCursor(len([]rune(line)))
	ta.InsertRune('\n')
	ta.InsertString(line)
	// Cursor queda en la línea duplicada (abajo); restaurar columna
	ta.SetCursor(col)
}

// ─────────────────────────── Mover línea ─────────────────────────────────────

// handleMoveLine intercambia la línea actual con la de arriba (up=true) o
// abajo (up=false). El cursor sigue a la línea movida.
func handleMoveLine(ta *textarea.Model, up bool) {
	lines := strings.Split(ta.Value(), "\n")
	row := ta.Line()

	if up && row == 0 {
		return
	}
	if !up && row >= len(lines)-1 {
		return
	}

	target := row - 1
	if !up {
		target = row + 1
		// No intercambiar con la línea vacía final producida por trailing \n
		if target == len(lines)-1 && lines[target] == "" {
			return
		}
	}

	col := ta.LineInfo().CharOffset
	lines[row], lines[target] = lines[target], lines[row]

	ta.SetValue(strings.Join(lines, "\n"))
	// SetValue deja el cursor al final; navegar hasta target
	for ta.Line() > target {
		m, _ := (*ta).Update(tea.KeyMsg{Type: tea.KeyUp})
		*ta = m
	}
	for ta.Line() < target {
		m, _ := (*ta).Update(tea.KeyMsg{Type: tea.KeyDown})
		*ta = m
	}
	ta.SetCursor(col)
}
