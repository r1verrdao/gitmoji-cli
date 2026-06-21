package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/gitmoji-cli/internal/gitmoji"
)

// formField indices
const (
	fieldScope   = 0
	fieldMessage = 1
	fieldCount   = 2
)

// FormModel handles the commit message input screen.
type FormModel struct {
	selectedEmoji gitmoji.Gitmoji
	inputs        [fieldCount]textinput.Model
	activeField   int
	width         int
	submitted     bool
}

func newFormModel() FormModel {
	return newFormModelWithEmoji(gitmoji.Gitmoji{})
}

func newFormModelWithEmoji(g gitmoji.Gitmoji) FormModel {
	// Scope field
	scope := textinput.New()
	scope.Placeholder = "e.g. auth, api, ui  (optional)"
	scope.CharLimit = 30
	scope.Width = 44

	// Message field
	msg := textinput.New()
	msg.Placeholder = "Short commit description..."
	msg.CharLimit = 72
	msg.Width = 44
	msg.Focus()

	return FormModel{
		selectedEmoji: g,
		inputs:        [fieldCount]textinput.Model{scope, msg},
		activeField:   fieldMessage, // Start at message field
	}
}

func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

// commitType returns the conventional commit type for the selected emoji.
func (m FormModel) commitType() string {
	return m.selectedEmoji.Type
}

// scope returns the trimmed scope value.
func (m FormModel) scope() string {
	return strings.TrimSpace(m.inputs[fieldScope].Value())
}

// message returns the trimmed message value.
func (m FormModel) message() string {
	return strings.TrimSpace(m.inputs[fieldMessage].Value())
}

// Update handles keyboard input. Returns (model, cmd, done).
func (m FormModel) Update(msg tea.Msg) (FormModel, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.activeField < fieldCount-1 {
				// Move to next field
				m.inputs[m.activeField].Blur()
				m.activeField++
				m.inputs[m.activeField].Focus()
				return m, textinput.Blink, false
			}
			// Last field — submit if message is non-empty
			if m.message() != "" {
				m.submitted = true
				return m, nil, true
			}
			return m, nil, false

		case "tab":
			// Cycle forward
			m.inputs[m.activeField].Blur()
			m.activeField = (m.activeField + 1) % fieldCount
			m.inputs[m.activeField].Focus()
			return m, textinput.Blink, false

		case "shift+tab":
			// Cycle backward
			m.inputs[m.activeField].Blur()
			m.activeField = (m.activeField - 1 + fieldCount) % fieldCount
			m.inputs[m.activeField].Focus()
			return m, textinput.Blink, false
		}
	}

	// Update active input
	var cmd tea.Cmd
	m.inputs[m.activeField], cmd = m.inputs[m.activeField].Update(msg)
	return m, cmd, false
}

func (m FormModel) View() string {
	var sb strings.Builder

	// Header
	emojiDisplay := m.selectedEmoji.Emoji + "  " + m.selectedEmoji.Description
	sb.WriteString(HeaderTitleStyle.Render("📝 Compose Commit Message"))
	sb.WriteString("\n")
	sb.WriteString(HeaderSubStyle.Render("  Selected: " + emojiDisplay))
	sb.WriteString("\n\n")

	// Type (auto-filled, read-only display)
	typeLabel := FormLabelStyle.Render("Type")
	typeValue := TypeBadgeStyle.Render(m.selectedEmoji.Type)
	sb.WriteString(typeLabel + "  " + typeValue)
	sb.WriteString("  " + HeaderSubStyle.Render("(auto from emoji)"))
	sb.WriteString("\n\n")

	// Scope field
	scopeLabel := FormLabelStyle.Render("Scope")
	var scopeField string
	if m.activeField == fieldScope {
		scopeField = FormFieldActiveStyle.Render(m.inputs[fieldScope].View())
	} else {
		scopeField = FormFieldInactiveStyle.Render(m.inputs[fieldScope].View())
	}
	optional := OptionalBadge.Render(" optional")
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, scopeLabel, "  ", scopeField, optional))
	sb.WriteString("\n\n")

	// Message field
	msgLabel := FormLabelStyle.Render("Message")
	var msgField string
	if m.activeField == fieldMessage {
		msgField = FormFieldActiveStyle.Render(m.inputs[fieldMessage].View())
	} else {
		msgField = FormFieldInactiveStyle.Render(m.inputs[fieldMessage].View())
	}
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, msgLabel, "  ", msgField))
	sb.WriteString("\n\n")

	// Live preview
	if m.message() != "" {
		sb.WriteString(SectionTitleStyle.Render("Preview"))
		preview := buildPreviewString(
			m.selectedEmoji.Emoji,
			m.commitType(),
			m.scope(),
			m.message(),
		)
		sb.WriteString("  " + PreviewCommitStyle.Render(preview))
		sb.WriteString("\n\n")
	}

	sb.WriteString(Divider(m.width - 4))
	sb.WriteString("\n")

	// Help bar
	help := strings.Join([]string{
		HelpItem("Tab", "next field"),
		HelpItem("  Shift+Tab", "prev field"),
		HelpItem("  Enter", "confirm"),
		HelpItem("  Esc", "back"),
	}, "")
	sb.WriteString(HelpStyle.Render(help))

	return sb.String()
}

func buildPreviewString(emoji, commitType, scope, message string) string {
	if scope != "" {
		return emoji + " " + commitType + "(" + scope + "): " + message
	}
	return emoji + " " + commitType + ": " + message
}
