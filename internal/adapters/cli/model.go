// Package cli implementa el adaptador TUI usando Bubble Tea.
//
// Layout — split horizontal sin bordes top/bottom:
//
//	┌── m.width ───────────────────────────────────────────────────────┐
//	│   editor (splitRatio %)          │ output (resto %)              │
//	│   renderCode() dibuja el código  │ PaddingLeft(1) + viewport     │
//	│   con chroma + cursor bloque     │ viewport.Height = effH        │
//	│                                  │                               │
//	└── status bar (1 línea) ──────────────────────────────────────────┘
//
// Dual-layer: el textarea maneja el input; renderCode() dibuja el display.
// El editor siempre tiene el foco; Tab inserta indentación normal.
// El scroll del output se hace con Alt+↑/↓.
//
// Auto-ejecución (debounce debounceSec segundos):
//
//	keystroke → debounceSeq++ → tea.Tick(debounceSec) → debounceMsg{seq}
//	si seq == debounceSeq && código cambió → runCode()
package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eptech/xs/internal/domain"
	"github.com/eptech/xs/internal/ports"
)

const (
	statusBarH  = 1  // líneas del status bar inferior
	debounceSec = 1  // segundos de inactividad para auto-ejecución
	splitRatio  = 68 // % de ancho para el editor (el resto va al output)

	// Padding global de la interfaz (en chars/líneas).
	// padH se aplica izquierda y derecha; padV arriba y abajo.
	padH = 3
	padV = 1
)

// Model es el modelo central de Bubble Tea.
// El editor siempre tiene el foco; no hay estado de panel activo.
type Model struct {
	session  *domain.Session
	executor ports.Executor

	editor textarea.Model
	output viewport.Model
	spin   spinner.Model
	keys   KeyMap
	styles Styles

	width  int
	height int
	ready  bool

	// Dimensiones del panel del editor para renderCode()
	editorW            int
	editorH            int
	editorScrollOffset int

	running          bool
	lastOutput       string
	lastSuccess      bool
	lastDuration     time.Duration
	lastExecutedCode string

	debounceSeq    uint64
	debounceActive bool

	clipStatus string // mensaje temporal al copiar al portapapeles
}

// newTextarea construye el textarea en modo "input-only":
// dimensiones grandes para evitar soft-wrap, sin línea de borde visible.
// NUNCA llamamos ta.View() — el display lo hace renderCode().
func newTextarea(s Styles) textarea.Model {
	ta := textarea.New()
	ta.Prompt = ""
	ta.Placeholder = "escribe código…"
	ta.ShowLineNumbers = false // el gutter lo dibuja renderCode()
	ta.CharLimit = 0

	// Sin borde visible — el separador │ lo pinta renderCode() en cada línea
	ta.FocusedStyle.Base = s.EditorFocusedBorder
	ta.BlurredStyle.Base = s.EditorBlurredBorder
	ta.FocusedStyle.CursorLine = s.EditorCursorLine
	ta.FocusedStyle.CursorLineNumber = s.EditorCursorLine
	ta.FocusedStyle.Placeholder = s.EditorFocusedPlaceholder
	ta.BlurredStyle.Placeholder = s.EditorBlurredPlaceholder
	ta.FocusedStyle.EndOfBuffer = s.EditorEndOfBuffer
	ta.BlurredStyle.EndOfBuffer = s.EditorEndOfBuffer

	// Dimensiones grandes → sin soft-wrap → ta.Line() = índice físico correcto
	ta.SetWidth(10000)
	ta.SetHeight(10000)

	// Tab: lo manejamos en el padre para auto-indentación; el textarea no
	// debe responder a Enter (lo interceptamos antes para auto-indent).
	ta.KeyMap.InsertNewline.SetEnabled(false)
	ta.KeyMap.LineNext = key.NewBinding(key.WithKeys("down"))
	ta.KeyMap.LinePrevious = key.NewBinding(key.WithKeys("up"))
	ta.KeyMap.DeleteWordBackward.SetEnabled(false)
	// Quitar ctrl+d del DeleteCharacterForward: lo usamos para DupLine.
	ta.KeyMap.DeleteCharacterForward = key.NewBinding(key.WithKeys("delete"))

	ta.Blur()
	return ta
}

// NewModel construye el Model inicial.
func NewModel(session *domain.Session, exec ports.Executor) Model {
	s := DefaultStyles()
	k := DefaultKeyMap()

	ta := newTextarea(s)
	// Focus antes de cualquier key: textarea en Blur ignora Update(KeyMsg).
	ta.Focus()
	ta.SetValue(session.Code)
	// SetValue deja el cursor al final del texto; lo movemos al inicio.
	for ta.Line() > 0 {
		ta, _ = ta.Update(tea.KeyMsg{Type: tea.KeyUp})
	}

	vp := viewport.New(40, 20)
	vp.SetContent(s.OutputHint.Render(" Ctrl+R para ejecutar"))

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = s.Spinner

	m := Model{
		session:  session,
		executor: exec,
		editor:   ta,
		output:   vp,
		spin:     sp,
		keys:     k,
		styles:   s,
	}
	m.editor.Focus()
	return m
}

// ─────────────────────────── Init ────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, m.spin.Tick)
}

// ─────────────────────────── Update ──────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.recalcSizes()
		// Recalcular offset ahora que editorH está definido.
		m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
		var ec, vc tea.Cmd
		m.editor, ec = m.editor.Update(msg)
		m.output, vc = m.output.Update(msg)
		return m, tea.Batch(ec, vc)

	case execDoneMsg:
		m.running = false
		if msg.result != nil {
			m.lastDuration = msg.result.Duration
			m.lastSuccess = msg.result.IsSuccess()
			m.lastOutput = msg.result.Output()
			if m.lastOutput == "" {
				m.lastOutput = "(sin output)"
			}
			m.session.RecordExecution(m.editor.Value(), *msg.result)

			// Si hay error, desplazar el editor hasta la línea problemática.
			if !m.lastSuccess {
				if errLine := parseErrorLine(m.lastOutput, m.session.Language); errLine >= 0 {
					m.editorScrollOffset = computeScrollOffset(errLine, m.editorScrollOffset, m.editorH)
				}
			}
		}
		m.output.SetContent(m.formatOutput())
		m.output.GotoBottom()
		return m, nil

	case execErrMsg:
		m.running = false
		m.lastSuccess = false
		m.lastOutput = msg.err.Error()
		m.output.SetContent(m.formatOutput())
		return m, nil

	case clearClipMsg:
		m.clipStatus = ""
		return m, nil

	case debounceMsg:
		m.debounceActive = false
		if msg.seq == m.debounceSeq && !m.running {
			code := m.editor.Value()
			if code != "" && code != m.lastExecutedCode {
				m.lastExecutedCode = code
				m.running = true
				m.output.SetContent(m.styles.OutputHint.Render(" ejecutando…"))
				cmds = append(cmds, m.runCode(), m.spin.Tick)
			}
		}
		return m, tea.Batch(cmds...)

	case spinner.TickMsg:
		var sc tea.Cmd
		m.spin, sc = m.spin.Update(msg)
		cmds = append(cmds, sc)
		// no early return: el tick llega al textarea para cursor blink

	case tea.KeyMsg:
		switch {

		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.CopyOutput):
			if m.lastOutput != "" {
				if err := copyToClipboard(m.lastOutput); err != nil {
					m.clipStatus = "✗ " + err.Error()
				} else {
					m.clipStatus = "✓ copiado"
				}
				cmds = append(cmds, tea.Tick(2*time.Second, func(_ time.Time) tea.Msg {
					return clearClipMsg{}
				}))
			}
			return m, tea.Batch(cmds...)

		case key.Matches(msg, m.keys.Run):
			if !m.running {
				code := m.editor.Value()
				m.lastExecutedCode = code
				m.running = true
				m.debounceActive = false
				m.output.SetContent(m.styles.OutputHint.Render(" ejecutando…"))
				cmds = append(cmds, m.runCode(), m.spin.Tick)
			}
			return m, tea.Batch(cmds...)

		case key.Matches(msg, m.keys.Clear):
			m.lastOutput = ""
			m.lastDuration = 0
			m.output.SetContent(m.styles.OutputHint.Render(" Ctrl+R para ejecutar"))
			return m, nil

		// Alt+↑/↓ hacen scroll del output sin necesidad de cambiar el foco
		case key.Matches(msg, m.keys.ScrollUp):
			m.output.LineUp(3)
			return m, nil

		case key.Matches(msg, m.keys.ScrollDn):
			m.output.LineDown(3)
			return m, nil

		// ── Shift+Tab: dedent ─────────────────────────────────────────────
		case key.Matches(msg, m.keys.ShiftTab):
			handleShiftTab(&m.editor, m.session.Language)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		// ── Ctrl+/ : toggle comment ───────────────────────────────────────
		case key.Matches(msg, m.keys.CommentLine):
			handleToggleComment(&m.editor, m.session.Language)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		// ── Ctrl+D : duplicar línea ───────────────────────────────────────
		case key.Matches(msg, m.keys.DupLine):
			handleDuplicateLine(&m.editor)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		// ── Ctrl+↑/↓ : mover línea ────────────────────────────────────────
		case key.Matches(msg, m.keys.MoveLineUp):
			handleMoveLine(&m.editor, true)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		case key.Matches(msg, m.keys.MoveLineDn):
			handleMoveLine(&m.editor, false)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		// ── Enter: auto-indentación por lenguaje ──────────────────────────
		// Interceptamos antes del textarea para poder insertar la sangría
		// correcta. InsertNewline está deshabilitado en el textarea.
		case msg.Type == tea.KeyEnter:
			handleEnter(&m.editor, m.session.Language)
			m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
			return m, nil

		// ── Runes: auto-cierre de pares {}()[]""`  ───────────────────────
		// Si el rune es un par de apertura, insertamos apertura+cierre y
		// dejamos el cursor entre ambos. Si no, dejamos que el textarea lo
		// maneje de forma normal (no hacemos early return).
		case msg.Type == tea.KeyRunes:
			if len(msg.String()) > 0 {
				r := []rune(msg.String())[0]
				if handleAutoClose(&m.editor, r) {
					m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)
					return m, nil
				}
			}
		}
	}

	// ── Propagación general ────────────────────────────────────────────────
	// textarea.Update ignora teclado en Blur() → sin conflictos.
	prevCode := m.editor.Value()

	var ec, vc tea.Cmd
	m.editor, ec = m.editor.Update(msg)
	m.output, vc = m.output.Update(msg)
	cmds = append(cmds, ec, vc)

	// Actualizar scroll offset para mantener el cursor visible
	m.editorScrollOffset = computeScrollOffset(m.editor.Line(), m.editorScrollOffset, m.editorH)

	// Armar debounce solo cuando el código cambia realmente
	if newCode := m.editor.Value(); newCode != prevCode && !m.running {
		m.debounceSeq++
		m.debounceActive = true
		seq := m.debounceSeq
		cmds = append(cmds, tea.Tick(
			debounceSec*time.Second,
			func(_ time.Time) tea.Msg { return debounceMsg{seq: seq} },
		))
	}

	return m, tea.Batch(cmds...)
}

// ─────────────────────────── View ────────────────────────────────────────────

func (m Model) View() string {
	if !m.ready {
		return "\n  xs…\n"
	}

	// Editor: renderizado manual con chroma + cursor bloque
	editorView := renderCode(
		m.editor.Value(),
		m.editor.Line(),
		m.editor.LineInfo().CharOffset,
		m.session.Language,
		m.editorW, m.editorH,
		m.editorScrollOffset,
		m.styles,
	)

	// Split horizontal — el │ derecho del editor es el separador de paneles
	panels := lipgloss.JoinHorizontal(
		lipgloss.Top,
		editorView,
		m.renderOutput(),
	)

	inner := lipgloss.JoinVertical(lipgloss.Left,
		panels,
		m.renderStatusBar(),
	)

	// Padding global: padV líneas arriba/abajo, padH cols izquierda/derecha.
	return lipgloss.NewStyle().
		Padding(padV, padH).
		Render(inner)
}

// ─────────────────────────── Render helpers ───────────────────────────────────

// renderOutput: viewport envuelto en PaddingLeft(1) — sin borde, mínimo.
func (m Model) renderOutput() string {
	return m.styles.OutputPad.Render(m.output.View())
}

// renderStatusBar: única línea de chrome — identidad + estado + atajos.
func (m Model) renderStatusBar() string {
	s := m.styles
	sep := s.StatusSep.Render()

	// ── Izquierda: identidad + posición del cursor ───────────────────────────
	cursorPos := fmt.Sprintf("%d:%d",
		m.editor.Line()+1,
		m.editor.LineInfo().CharOffset+1,
	)
	left := strings.Join([]string{
		s.StatusBrand.Render("xs"),
		s.StatusLang.Render(m.session.Language.DisplayName()),
		s.StatusRuntime.Render(m.executor.RuntimeName()),
		s.StatusCursor.Render(cursorPos),
	}, sep)

	// ── Centro: estado ───────────────────────────────────────────────────────
	var center string
	switch {
	case m.clipStatus != "":
		center = s.StatusOk.Render(m.clipStatus)
	case m.running:
		center = s.StatusRunning.Render(m.spin.View() + " ejecutando")
	case m.debounceActive:
		center = s.StatusPending.Render(fmt.Sprintf("⏱ %ds…", debounceSec))
	case m.lastOutput != "" && m.lastSuccess:
		dur := ""
		if m.lastDuration > 0 {
			dur = " " + m.lastDuration.Round(time.Millisecond).String()
		}
		center = s.StatusOk.Render("✓" + dur)
	case m.lastOutput != "" && !m.lastSuccess:
		center = s.StatusErr.Render("✗ error")
	}

	// ── Derecha: atajos ──────────────────────────────────────────────────────
	hint := func(k, d string) string {
		return s.StatusKey.Render(k) + " " + s.StatusDesc.Render(d)
	}
	right := strings.Join([]string{
		hint("^R", "run"),
		hint("^Y", "copy"),
		hint("alt+↑↓", "scroll"),
		hint("^L", "clear"),
		hint("^C", "quit"),
	}, "  ")

	// ── Componer en una línea (dentro del área efectiva, sin el padding global) ─
	effW := m.width - 2*padH
	lw := lipgloss.Width(left)
	cw := lipgloss.Width(center)
	rw := lipgloss.Width(right)
	used := lw + cw + rw

	if used >= effW {
		// Terminal muy estrecha: left + right sin centro
		return s.StatusBar.Render(left + "  " + right)
	}

	gap := effW - used
	lGap := gap / 2
	rGap := gap - lGap

	return s.StatusBar.Render(
		left +
			strings.Repeat(" ", max(1, lGap)) + center +
			strings.Repeat(" ", max(1, rGap)) + right,
	)
}

// ─────────────────────────── Logic helpers ────────────────────────────────────

func (m Model) formatOutput() string {
	var sb strings.Builder
	s := m.styles

	if m.lastOutput == "" {
		sb.WriteString(s.OutputHint.Render("(sin output)") + "\n")
		return sb.String()
	}

	style := s.OutputSuccess
	if !m.lastSuccess {
		style = s.OutputError
	}

	lines := strings.Split(strings.TrimRight(m.lastOutput, "\n"), "\n")
	maxD := len(fmt.Sprintf("%d", len(lines)))
	for i, line := range lines {
		num := fmt.Sprintf("%*d", maxD, i+1)
		gutter := s.OutputGutter.Render(num + " │ ")
		sb.WriteString(gutter + style.Render(line) + "\n")
	}
	return sb.String()
}

func (m Model) runCode() tea.Cmd {
	code := m.editor.Value()
	exec := m.executor
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		result, err := exec.Execute(ctx, code)
		if err != nil {
			return execErrMsg{err: err}
		}
		return execDoneMsg{result: result}
	}
}

// recalcSizes calcula las dimensiones de los componentes descontando el padding
// global (padH cols × 2 horizontal, padV líneas × 2 vertical + status bar).
//
// Anchura efectiva  = m.width  - 2*padH
// Altura efectiva   = m.height - statusBarH - 2*padV
//
//   - editorW = leftW  (el renderCode() lo usa para contentW y gutter)
//   - editorH = effH   (número de líneas visibles en el panel del editor)
//   - El textarea se mantiene en 10000x10000 para evitar soft-wrap.
//   - El output usa PaddingLeft(1): viewport.Width = rightW - 1.
func (m *Model) recalcSizes() {
	effW := m.width - 2*padH
	effH := m.height - statusBarH - 2*padV
	if effW < 10 {
		effW = 10
	}
	if effH < 3 {
		effH = 3
	}

	leftW := effW * splitRatio / 100
	rightW := effW - leftW

	// Guardar dimensiones para renderCode()
	m.editorW = leftW
	m.editorH = effH

	// El textarea NO se redimensiona (permanece 10000x10000 para evitar wrap).
	// Solo necesitamos notificarle el WindowSizeMsg en Update().

	if rightW > 2 {
		m.output.Width = rightW - 1 // -1 por PaddingLeft(1)
	}
	m.output.Height = effH
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
