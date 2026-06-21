package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/gitmoji-cli/internal/git"
	"github.com/local/gitmoji-cli/internal/gitmoji"
)

// PreviewModel handles the preview & confirm screen.
type PreviewModel struct {
	emoji      gitmoji.Gitmoji
	commitType string
	scope      string
	message    string
	dryRun     bool
	width      int

	// After commit
	committed     bool
	commitOutput  string
	commitErr     error
	commitCommand string
}

func newPreviewModel(g gitmoji.Gitmoji, commitType, scope, message string, dryRun bool) PreviewModel {
	return PreviewModel{
		emoji:      g,
		commitType: commitType,
		scope:      scope,
		message:    message,
		dryRun:     dryRun,
	}
}

// FullMessage returns the final commit message string.
func (m PreviewModel) FullMessage() string {
	return git.BuildMessage(m.emoji.Emoji, m.commitType, m.scope, m.message)
}

// Update handles keys on the preview screen. Returns (model, cmd, quit).
func (m PreviewModel) Update(msg tea.Msg) (PreviewModel, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", "y":
			if m.committed {
				return m, tea.Quit, true
			}
			// Perform the commit
			fullMsg := m.FullMessage()
			result := git.Commit(fullMsg, m.dryRun)
			m.committed = true
			m.commitOutput = result.Output
			m.commitErr = result.Err
			m.commitCommand = result.Command
			return m, nil, false

		case "q", "ctrl+c":
			return m, tea.Quit, true

		case "b":
			// Handled in parent model
			return m, nil, false
		}
	}
	return m, nil, false
}

func (m PreviewModel) View() string {
	var sb strings.Builder

	if m.committed {
		return m.viewResult()
	}

	// Header
	sb.WriteString(HeaderTitleStyle.Render("✅ Preview Commit"))
	if m.dryRun {
		sb.WriteString("  " + DryRunBadgeStyle.Render("DRY RUN"))
	}
	sb.WriteString("\n\n")

	// Commit message preview box
	fullMsg := m.FullMessage()
	previewContent := lipgloss.NewStyle().
		Bold(true).
		Foreground(colorText).
		Render(fullMsg)

	sb.WriteString(PreviewBoxStyle.Render(previewContent))
	sb.WriteString("\n")

	// Details breakdown
	sb.WriteString(SectionTitleStyle.Render("Breakdown"))
	details := []string{
		FormLabelStyle.Render("Emoji") + "   " + m.emoji.Emoji + "  " + HeaderSubStyle.Render(m.emoji.Code),
		FormLabelStyle.Render("Type") + "    " + TypeBadgeStyle.Render(m.commitType),
	}
	if m.scope != "" {
		details = append(details, FormLabelStyle.Render("Scope") + "   " + lipgloss.NewStyle().Foreground(colorAccent).Render(m.scope))
	}
	details = append(details, FormLabelStyle.Render("Message") + " " + lipgloss.NewStyle().Foreground(colorText).Render(m.message))
	for _, d := range details {
		sb.WriteString("  " + d + "\n")
	}
	sb.WriteString("\n")

	// Dry run notice
	if m.dryRun {
		sb.WriteString(lipgloss.NewStyle().
			Foreground(colorWarning).
			Italic(true).
			Render("  ⚠️  Dry run mode: the commit command will be printed but NOT executed."))
		sb.WriteString("\n\n")
	}

	sb.WriteString(Divider(m.width - 4))
	sb.WriteString("\n")

	// Help bar
	var helpItems []string
	if m.dryRun {
		helpItems = []string{
			HelpItem("Enter/y", "print command"),
			HelpItem("  b", "go back"),
			HelpItem("  q", "quit"),
		}
	} else {
		helpItems = []string{
			HelpItem("Enter/y", "commit now"),
			HelpItem("  b", "go back"),
			HelpItem("  q", "quit"),
		}
	}
	sb.WriteString(HelpStyle.Render(strings.Join(helpItems, "")))

	return sb.String()
}

func (m PreviewModel) viewResult() string {
	var sb strings.Builder

	if m.dryRun {
		// Dry run: show the command
		sb.WriteString(HeaderTitleStyle.Render("🔍 Dry Run — Command Preview"))
		sb.WriteString("\n\n")
		sb.WriteString(SectionTitleStyle.Render("Run this command:"))
		sb.WriteString("\n")

		cmdBox := lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorSurface).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorWarning).
			Padding(0, 2).
			Render(m.commitCommand)
		sb.WriteString(cmdBox)
		sb.WriteString("\n\n")
		sb.WriteString(DryRunBadgeStyle.Render(" DRY RUN ") + " " + HeaderSubStyle.Render("No commit was made."))
	} else if m.commitErr != nil {
		// Error
		sb.WriteString(ErrorStyle.Render("❌ Commit Failed"))
		sb.WriteString("\n\n")

		errBox := lipgloss.NewStyle().
			Foreground(colorText).
			Background(lipgloss.Color("#1F0A0A")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#EF4444")).
			Padding(0, 2).
			Render(m.commitOutput)
		sb.WriteString(errBox)
		sb.WriteString("\n\n")
		sb.WriteString(HeaderSubStyle.Render("Tip: Make sure you have staged changes (git add ...)"))
	} else {
		// Success
		sb.WriteString(SuccessStyle.Render("🎉 Committed successfully!"))
		sb.WriteString("\n\n")

		outBox := lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorSurface).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorSuccess).
			Padding(0, 2).
			Render(m.commitOutput)
		sb.WriteString(outBox)
	}

	sb.WriteString("\n\n")
	sb.WriteString(HelpStyle.Render(HelpItem("Enter/q", "exit")))

	return sb.String()
}
