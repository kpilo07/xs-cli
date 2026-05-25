package cli

import "github.com/charmbracelet/bubbles/key"

// KeyMap centraliza todos los atajos de teclado del playground.
// Tab ya NO está aquí: se deja pasar al textarea como indentación normal.
type KeyMap struct {
	Run      key.Binding
	Clear    key.Binding
	Quit     key.Binding
	ScrollUp key.Binding
	ScrollDn key.Binding

	// ── Editor ──────────────────────────────────────────────────────────────
	ShiftTab    key.Binding // dedent
	CommentLine key.Binding // toggle comment (^/ → ctrl+_)
	DupLine     key.Binding // duplicar línea
	MoveLineUp  key.Binding // mover línea arriba
	MoveLineDn  key.Binding // mover línea abajo

	// ── Output ──────────────────────────────────────────────────────────────
	CopyOutput key.Binding // copiar output al portapapeles
}

// DefaultKeyMap devuelve los atajos por defecto.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Run: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("^R", "run"),
		),
		Clear: key.NewBinding(
			key.WithKeys("ctrl+l"),
			key.WithHelp("^L", "clear"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c", "ctrl+q"),
			key.WithHelp("^C", "quit"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("alt+up", "alt+k"),
			key.WithHelp("alt+↑", "scroll output"),
		),
		ScrollDn: key.NewBinding(
			key.WithKeys("alt+down", "alt+j"),
			key.WithHelp("alt+↓", "scroll output"),
		),

		// ── Editor ────────────────────────────────────────────────────────
		ShiftTab: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("⇧Tab", "dedent"),
		),
		// Ctrl+/ genera 0x1F en la mayoría de terminales → ctrl+_
		CommentLine: key.NewBinding(
			key.WithKeys("ctrl+/", "ctrl+_"),
			key.WithHelp("^/", "comment"),
		),
		DupLine: key.NewBinding(
			key.WithKeys("ctrl+d"),
			key.WithHelp("^D", "dup line"),
		),
		MoveLineUp: key.NewBinding(
			key.WithKeys("ctrl+up"),
			key.WithHelp("^↑", "move line ↑"),
		),
		MoveLineDn: key.NewBinding(
			key.WithKeys("ctrl+down"),
			key.WithHelp("^↓", "move line ↓"),
		),

		// ── Output ────────────────────────────────────────────────────────
		CopyOutput: key.NewBinding(
			key.WithKeys("ctrl+y"),
			key.WithHelp("^Y", "copy output"),
		),
	}
}
