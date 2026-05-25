package cli

import (
	"strings"

	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/eptech/xs/internal/domain"
)

const (
	chromaTheme     = "catppuccin-mocha" // coincide con la paleta de la UI
	chromaFormatter = "terminal256"
)

// highlightCode aplica syntax highlighting al código fuente usando chroma
// y devuelve una cadena con códigos ANSI lista para el viewport.
// Si algo falla, devuelve el código sin resaltar (nunca panics).
func highlightCode(code string, lang domain.Language) string {
	// Lexer por lenguaje
	lexer := lexers.Get(langToLexer(lang))
	if lexer == nil {
		lexer = lexers.Fallback
	}

	// Tema: catppuccin-mocha → monokai → fallback
	style := styles.Get(chromaTheme)
	if style == nil {
		style = styles.Get("monokai")
	}
	if style == nil {
		style = styles.Fallback
	}

	// Formatter ANSI 256 colores
	formatter := formatters.Get(chromaFormatter)
	if formatter == nil {
		formatter = formatters.Fallback
	}

	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return code
	}

	var buf strings.Builder
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return code
	}

	return buf.String()
}

// langToLexer mapea nuestro dominio al nombre de lexer de chroma.
func langToLexer(lang domain.Language) string {
	switch lang {
	case domain.LangJavaScript:
		return "javascript"
	case domain.LangPython:
		return "python3"
	case domain.LangGo:
		return "go"
	default:
		return "text"
	}
}
