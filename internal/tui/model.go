package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"
	"github.com/local/gitmoji-cli/internal/gitmoji"
)

// State represents which screen is currently shown.
type State int

const (
	StateList    State = iota // Emoji selection screen
	StateForm                 // Message input screen
	StatePreview              // Preview & confirm screen
	StateDone                 // Finished (commit done or dry-run shown)
)

// Model is the top-level Bubble Tea model.
type Model struct {
	state  State
	dryRun bool
	width  int
	height int

	// list state
	listModel ListModel

	// form state
	formModel FormModel

	// preview state
	previewModel PreviewModel

	// final result
	commitResult string
	commitErr    error
}

// New creates a new top-level model.
func New(dryRun bool) Model {
	return Model{
		state:     StateList,
		dryRun:    dryRun,
		listModel: newListModel(),
		formModel: newFormModel(),
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.listModel.width = msg.Width
		m.listModel.height = msg.Height
		m.formModel.width = msg.Width
		m.previewModel.width = msg.Width
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.state {
	case StateList:
		return m.updateList(msg)
	case StateForm:
		return m.updateForm(msg)
	case StatePreview:
		return m.updatePreview(msg)
	}

	return m, nil
}

func (m Model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	newList, cmd, selected := m.listModel.Update(msg)
	m.listModel = newList

	if selected != nil {
		// Transition to form
		m.formModel = newFormModelWithEmoji(*selected)
		m.formModel.width = m.width
		m.state = StateForm
		return m, m.formModel.Init()
	}

	return m, cmd
}

func (m Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Check for ESC to go back
	if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyEsc {
		m.state = StateList
		return m, nil
	}

	newForm, cmd, done := m.formModel.Update(msg)
	m.formModel = newForm

	if done {
		// Transition to preview
		m.previewModel = newPreviewModel(
			m.formModel.selectedEmoji,
			m.formModel.commitType(),
			m.formModel.scope(),
			m.formModel.message(),
			m.dryRun,
		)
		m.previewModel.width = m.width
		m.state = StatePreview
		return m, nil
	}

	return m, cmd
}

func (m Model) updatePreview(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Check for 'b' to go back to form
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "b" {
		m.state = StateForm
		return m, m.formModel.Init()
	}

	newPreview, cmd, quit := m.previewModel.Update(msg)
	m.previewModel = newPreview

	if quit {
		return m, tea.Quit
	}

	return m, cmd
}

func (m Model) View() string {
	switch m.state {
	case StateList:
		return m.listModel.View()
	case StateForm:
		return m.formModel.View()
	case StatePreview:
		return m.previewModel.View()
	}
	return ""
}

// Result returns the commit result after the TUI exits.
func (m Model) Result() (PreviewModel, bool) {
	return m.previewModel, m.state == StatePreview || m.state == StateDone
}

// SelectedGitmoji is passed between screens.
type SelectedGitmoji = gitmoji.Gitmoji
