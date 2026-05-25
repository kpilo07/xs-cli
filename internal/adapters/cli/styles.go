package cli

import "github.com/charmbracelet/lipgloss"

// Paleta mínima — un acento por concepto.
var (
	colorPrimary  = lipgloss.Color("#7C3AED") // violeta — editor activo
	colorAccent   = lipgloss.Color("#06B6D4") // cian    — output / atajos
	colorSuccess  = lipgloss.Color("#10B981") // verde   — ok
	colorError    = lipgloss.Color("#EF4444") // rojo    — error
	colorMuted    = lipgloss.Color("#45475A") // gris    — texto secundario
	colorDim      = lipgloss.Color("#2A2B3D") // casi invisible — hints apagados
	colorSep      = lipgloss.Color("#3E4050") // gris fijo — separador │ siempre
	colorText     = lipgloss.Color("#CDD6F4") // blanco cremoso
	colorCursorBg = lipgloss.Color("#1E1E2E") // fondo línea del cursor
)

// Styles agrupa todos los estilos del playground.
// Chrome mínimo: sin header, sin etiquetas de sección.
// Todo el estado vive en el único status bar inferior.
type Styles struct {
	// ── Editor — renderizado manual (dual-layer) ─────────────────────────────
	// El textarea maneja el input; renderCode() dibuja con chroma + cursor bloque.
	EditorGutter       lipgloss.Style // número de línea (líneas normales)
	EditorCursorGutter lipgloss.Style // número de línea (línea del cursor)
	EditorCursorLineBg lipgloss.Style // fondo de la línea activa (texto antes/después del cursor)
	EditorCursor       lipgloss.Style // carácter bajo el cursor (bloque reverso)
	EditorSep          lipgloss.Style // separador │ derecho de cada línea

	// Placeholder del textarea (visible antes de escribir)
	EditorFocusedPlaceholder lipgloss.Style
	EditorBlurredPlaceholder lipgloss.Style
	EditorEndOfBuffer        lipgloss.Style
	// Estos estilos siguen siendo necesarios para que el textarea no dibuje
	// un borde visible cuando tiene el foco/blur. Los configuramos como vacíos.
	EditorFocusedBorder lipgloss.Style
	EditorBlurredBorder lipgloss.Style
	EditorCursorLine    lipgloss.Style

	// ── Output — sin borde, solo padding izquierdo ───────────────────────────
	// PaddingLeft(1): H=1, V=0 — respiro mínimo tras el separador │.
	OutputPad     lipgloss.Style
	OutputHint    lipgloss.Style
	OutputSuccess lipgloss.Style
	OutputError   lipgloss.Style
	OutputGutter  lipgloss.Style // numeración de líneas del output

	// ── Status bar única ─────────────────────────────────────────────────────
	StatusBar     lipgloss.Style
	StatusBrand   lipgloss.Style
	StatusLang    lipgloss.Style
	StatusRuntime lipgloss.Style
	StatusOk      lipgloss.Style
	StatusErr     lipgloss.Style
	StatusRunning lipgloss.Style
	StatusPending lipgloss.Style
	StatusKey     lipgloss.Style
	StatusDesc    lipgloss.Style
	StatusSep     lipgloss.Style
	StatusCursor  lipgloss.Style // posición del cursor L:C

	// ── Misc ─────────────────────────────────────────────────────────────────
	Spinner lipgloss.Style
}

// DefaultStyles devuelve el conjunto de estilos por defecto.
func DefaultStyles() Styles {
	return Styles{
		// ── Editor (renderizado manual) ──────────────────────────────────────
		EditorGutter: lipgloss.NewStyle().
			Foreground(colorMuted),

		EditorCursorGutter: lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorCursorBg),

		EditorCursorLineBg: lipgloss.NewStyle().
			Background(colorCursorBg).
			Foreground(colorText),

		EditorCursor: lipgloss.NewStyle().
			Background(colorText).
			Foreground(colorCursorBg),

		EditorSep: lipgloss.NewStyle().
			Foreground(colorSep),

		// Textarea: usamos borde nulo — el separador │ lo dibuja renderCode()
		EditorFocusedBorder: lipgloss.NewStyle(),
		EditorBlurredBorder: lipgloss.NewStyle(),

		EditorCursorLine: lipgloss.NewStyle().
			Background(colorCursorBg).
			Foreground(colorText),

		EditorFocusedPlaceholder: lipgloss.NewStyle().
			Foreground(colorPrimary).
			Italic(true),

		EditorBlurredPlaceholder: lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true),

		EditorEndOfBuffer: lipgloss.NewStyle().
			Foreground(colorDim),

		// ── Output ──────────────────────────────────────────────────────────
		OutputPad: lipgloss.NewStyle().
			PaddingLeft(1),

		OutputHint: lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true),

		OutputGutter: lipgloss.NewStyle().
			Foreground(colorMuted),

		OutputSuccess: lipgloss.NewStyle().
			Foreground(colorSuccess),

		OutputError: lipgloss.NewStyle().
			Foreground(colorError),

		// ── Status bar ───────────────────────────────────────────────────────
		StatusBar: lipgloss.NewStyle().
			Foreground(colorMuted),

		StatusBrand: lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true),

		StatusLang: lipgloss.NewStyle().
			Foreground(colorMuted),

		StatusRuntime: lipgloss.NewStyle().
			Foreground(colorDim),

		StatusOk: lipgloss.NewStyle().
			Foreground(colorSuccess),

		StatusErr: lipgloss.NewStyle().
			Foreground(colorError),

		StatusRunning: lipgloss.NewStyle().
			Foreground(colorPrimary),

		StatusPending: lipgloss.NewStyle().
			Foreground(colorDim).
			Italic(true),

		StatusKey: lipgloss.NewStyle().
			Foreground(colorAccent),

		StatusDesc: lipgloss.NewStyle().
			Foreground(colorDim),

		StatusSep: lipgloss.NewStyle().
			Foreground(colorDim).
			SetString(" · "),

		StatusCursor: lipgloss.NewStyle().
			Foreground(colorAccent),

		// ── Misc ─────────────────────────────────────────────────────────────
		Spinner: lipgloss.NewStyle().
			Foreground(colorPrimary),
	}
}
