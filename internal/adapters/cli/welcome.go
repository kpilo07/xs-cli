package cli

import (
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eptech/xs/internal/domain"
	"github.com/eptech/xs/internal/ports"
)

// WelcomeModel es la pantalla inicial del playground.
// Verifica el runtime, muestra estado e instrucciones, y espera
// Enter o clic izquierdo para transicionar al editor.
type WelcomeModel struct {
	session  *domain.Session
	executor ports.Executor
	styles   Styles

	width  int
	height int
	ready  bool

	runtimeOK      bool
	runtimeVersion string
	hints          []string
}

// NewWelcomeModel construye el modelo de bienvenida.
// La detección de versión se hace de forma síncrona al inicio
// (una sola llamada corta al binario).
func NewWelcomeModel(session *domain.Session, executor ports.Executor) WelcomeModel {
	s := DefaultStyles()
	ok := executor.IsAvailable()
	ver := ""
	if ok {
		ver = detectRuntimeVersion(executor.RuntimeName())
	}
	return WelcomeModel{
		session:        session,
		executor:       executor,
		styles:         s,
		runtimeOK:      ok,
		runtimeVersion: ver,
		hints:          runtimeInstallHints(session.Language),
	}
}

func (m WelcomeModel) Init() tea.Cmd { return nil }

func (m WelcomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true

	case tea.KeyMsg:
		if m.runtimeOK && msg.Type == tea.KeyEnter {
			return m.launchEditor()
		}
		// Cualquier tecla cierra si no hay runtime
		if !m.runtimeOK {
			return m, tea.Quit
		}

	case tea.MouseMsg:
		if m.runtimeOK &&
			msg.Button == tea.MouseButtonLeft &&
			msg.Action == tea.MouseActionRelease {
			return m.launchEditor()
		}
	}

	return m, nil
}

// launchEditor transiciona al modelo del editor inyectando las dimensiones
// actuales para que no espere un segundo WindowSizeMsg.
func (m WelcomeModel) launchEditor() (tea.Model, tea.Cmd) {
	editor := NewModel(m.session, m.executor)
	w, h := m.width, m.height
	return editor, tea.Batch(
		editor.Init(),
		func() tea.Msg { return tea.WindowSizeMsg{Width: w, Height: h} },
	)
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m WelcomeModel) View() string {
	if !m.ready {
		return ""
	}
	s := m.styles

	var b strings.Builder

	// ── Título ───────────────────────────────────────────────────────────────
	b.WriteString(
		s.StatusBrand.Render("xs") +
			lipgloss.NewStyle().Foreground(colorDim).Render("  —  terminal playground") +
			"\n\n",
	)

	// ── Estado del runtime ───────────────────────────────────────────────────
	labelW := lipgloss.NewStyle().Width(10)

	langRow := lipgloss.JoinHorizontal(lipgloss.Top,
		labelW.Render(s.StatusDesc.Render("Language")),
		lipgloss.NewStyle().Foreground(colorText).Render(m.session.Language.String()),
	)
	b.WriteString(langRow + "\n")

	var rtVal string
	if m.runtimeOK {
		rtVal = s.StatusOk.Render("✓") + "  " +
			s.StatusKey.Render(m.executor.RuntimeName()) +
			s.StatusDesc.Render("  "+m.runtimeVersion)
	} else {
		rtVal = s.StatusErr.Render("✗") + "  " +
			s.StatusErr.Render("not found")
	}
	rtRow := lipgloss.JoinHorizontal(lipgloss.Top,
		labelW.Render(s.StatusDesc.Render("Runtime")),
		rtVal,
	)
	b.WriteString(rtRow + "\n")

	// ── Instrucciones de instalación ─────────────────────────────────────────
	if !m.runtimeOK {
		b.WriteString("\n")
		for _, line := range m.hints {
			switch {
			case line == "":
				b.WriteString("\n")
			case strings.HasPrefix(line, "  "):
				// Comandos / URLs en cian
				b.WriteString(s.StatusKey.Render(line) + "\n")
			default:
				b.WriteString(s.StatusDesc.Render(line) + "\n")
			}
		}
	}

	// ── Separador + acción ───────────────────────────────────────────────────
	b.WriteString("\n")
	b.WriteString(s.StatusDesc.Render(strings.Repeat("─", 40)) + "\n")

	if m.runtimeOK {
		b.WriteString(
			s.StatusKey.Render("Enter") +
				s.StatusDesc.Render("  to start  ·  ") +
				s.StatusKey.Render("click") +
				s.StatusDesc.Render("  to start") +
				"\n",
		)
	} else {
		b.WriteString(s.OutputHint.Render("press any key to exit") + "\n")
	}

	// ── Centrar en el terminal ───────────────────────────────────────────────
	block := lipgloss.NewStyle().Width(44).Render(b.String())
	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		block,
	)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// detectRuntimeVersion obtiene la versión del binario con --version / version.
func detectRuntimeVersion(binary string) string {
	var out []byte
	var err error
	if binary == "go" {
		out, err = exec.Command(binary, "version").Output()
	} else {
		out, err = exec.Command(binary, "--version").Output()
	}
	if err != nil || len(out) == 0 {
		return ""
	}
	v := strings.TrimSpace(string(out))
	if i := strings.IndexByte(v, '\n'); i > 0 {
		v = v[:i]
	}
	// "go version go1.22.0 linux/amd64" → "go1.22.0"
	if binary == "go" {
		if parts := strings.Fields(v); len(parts) >= 3 {
			return parts[2]
		}
	}
	return v
}

// runtimeInstallHints devuelve las instrucciones de instalación según el lenguaje.
func runtimeInstallHints(lang domain.Language) []string {
	switch lang {
	case domain.LangJavaScript:
		return []string{
			"Install bun (recommended — TypeScript native):",
			"  curl -fsSL https://bun.sh/install | bash",
			"",
			"Install node:",
			"  https://nodejs.org  (or nvm)",
		}
	case domain.LangPython:
		return []string{
			"Install Python 3:",
			"  Ubuntu/Debian:  sudo apt install python3",
			"  macOS:          brew install python3",
			"  Windows:        https://python.org",
		}
	case domain.LangGo:
		return []string{
			"Install Go:",
			"  https://go.dev/dl/",
		}
	}
	return nil
}
