package cli

import "github.com/charmbracelet/lipgloss"

// Paleta mínima — un acento por concepto.
var (
	colorPrimary   = lipgloss.Color("#7C3AED") // violeta — editor activo
	colorAccent    = lipgloss.Color("#06B6D4") // cian    — output / atajos
	colorSuccess   = lipgloss.Color("#10B981") // verde   — ok
	colorError     = lipgloss.Color("#EF4444") // rojo    — error
	colorMuted     = lipgloss.Color("#45475A") // gris    — texto secundario
	colorDim       = lipgloss.Color("#2A2B3D") // casi invisible — hints apagados
	colorSep       = lipgloss.Color("#3E4050") // gris fijo — separador │ siempre
	colorText      = lipgloss.Color("#CDD6F4") // blanco cremoso
	colorCursorBg  = lipgloss.Color("#1E1E2E") // fondo línea del cursor
)

// rightOnlyBorder: un único carácter │ a la derecha, sin top/bottom.
// GetHorizontalFrameSize() = 1, GetVerticalFrameSize() = 0.
// El textarea.SetWidth(n) descuenta este 1, así que n = ancho total real.
var rightOnlyBorder = lipgloss.Border{Right: "│"}

// Styles agrupa todos los estilos del playground.
// Chrome mínimo: sin header, sin etiquetas de sección.
// Todo el estado vive en el único status bar inferior.
type Styles struct {
	// ── Editor — borde integrado en el textarea ──────────────────────────────
	// Inspirado en split-editors: el borde derecho │ es el separador de paneles.
	// Al cambiar de foco cambia su color; V=0 no desperdicia líneas verticales.
	EditorFocusedBorder      lipgloss.Style // │ en colorPrimary
	EditorBlurredBorder      lipgloss.Style // │ en colorDim
	EditorCursorLine         lipgloss.Style
	EditorFocusedPlaceholder lipgloss.Style
	EditorBlurredPlaceholder lipgloss.Style
	EditorEndOfBuffer        lipgloss.Style

	// ── Output — sin borde, solo padding izquierdo ───────────────────────────
	// PaddingLeft(1): H=1, V=0 — respiro mínimo tras el separador │.
	OutputPad     lipgloss.Style
	OutputHint    lipgloss.Style
	OutputSuccess lipgloss.Style
	OutputError   lipgloss.Style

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

	// ── Misc ─────────────────────────────────────────────────────────────────
	Spinner lipgloss.Style
}

// DefaultStyles devuelve el conjunto de estilos por defecto.
func DefaultStyles() Styles {
	return Styles{
		// ── Editor ──────────────────────────────────────────────────────────
		// Separador siempre en gris — el foco se comunica solo por el cursor
		EditorFocusedBorder: lipgloss.NewStyle().
			Border(rightOnlyBorder, false, true, false, false).
			BorderForeground(colorSep),

		EditorBlurredBorder: lipgloss.NewStyle().
			Border(rightOnlyBorder, false, true, false, false).
			BorderForeground(colorSep),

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

		// ── Misc ─────────────────────────────────────────────────────────────
		Spinner: lipgloss.NewStyle().
			Foreground(colorPrimary),
	}
}
