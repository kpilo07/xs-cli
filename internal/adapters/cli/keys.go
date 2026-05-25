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
			key.WithHelp("alt+↑", "scroll"),
		),
		ScrollDn: key.NewBinding(
			key.WithKeys("alt+down", "alt+j"),
			key.WithHelp("alt+↓", "scroll"),
		),
	}
}
