package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/gitmoji-cli/internal/gitmoji"
)

const (
	listVisibleItems = 10
)

// ListModel handles the emoji selection screen.
type ListModel struct {
	items    []gitmoji.Gitmoji
	filtered []gitmoji.Gitmoji
	cursor   int
	offset   int // for scrolling
	search   textinput.Model
	width    int
	height   int
}

func newListModel() ListModel {
	ti := textinput.New()
	ti.Placeholder = "Search emoji or description..."
	ti.Focus()
	ti.CharLimit = 40
	ti.Width = 44

	all := gitmoji.All()
	return ListModel{
		items:    all,
		filtered: all,
		search:   ti,
	}
}

// Update handles keyboard events. Returns (updated model, cmd, selected emoji or nil).
func (m ListModel) Update(msg tea.Msg) (ListModel, tea.Cmd, *gitmoji.Gitmoji) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			// Quit handled by parent model (ctrl+c)
			return m, tea.Quit, nil

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.offset {
					m.offset--
				}
			}
			return m, nil, nil

		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				if m.cursor >= m.offset+listVisibleItems {
					m.offset++
				}
			}
			return m, nil, nil

		case "enter":
			if len(m.filtered) > 0 {
				selected := m.filtered[m.cursor]
				return m, nil, &selected
			}
			return m, nil, nil

		case "/":
			// Already focused but just make sure
			m.search.Focus()
			return m, nil, nil
		}
	}

	// Update search input
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)

	// Re-filter
	query := m.search.Value()
	m.filtered = gitmoji.Search(query)
	// Reset cursor if needed
	if m.cursor >= len(m.filtered) {
		m.cursor = 0
		m.offset = 0
	}

	return m, cmd, nil
}

func (m ListModel) View() string {
	var sb strings.Builder

	// Header
	title := HeaderTitleStyle.Render("🌟 Gitmoji Commit")
	hint := HeaderSubStyle.Render("  Interactive commit message builder")
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, title, hint))
	sb.WriteString("\n\n")

	// Search bar
	searchLabel := SearchLabelStyle.Render("🔍 ")
	sb.WriteString(searchLabel + m.search.View())
	sb.WriteString("\n\n")

	// Results count
	countStr := fmt.Sprintf("  %d emoji found", len(m.filtered))
	sb.WriteString(HeaderSubStyle.Render(countStr))
	sb.WriteString("\n")
	sb.WriteString(Divider(m.width - 4))
	sb.WriteString("\n")

	// List items
	if len(m.filtered) == 0 {
		sb.WriteString(lipgloss.NewStyle().Foreground(colorMuted).Italic(true).Padding(1, 2).Render("No emoji found. Try a different search term."))
		sb.WriteString("\n")
	} else {
		end := m.offset + listVisibleItems
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		for i := m.offset; i < end; i++ {
			g := m.filtered[i]
			emoji := EmojiStyle.Render(g.Emoji)
			code := CodeStyle.Render(g.Code)
			desc := DescStyle.Render(g.Description)
			typeBadge := TypeBadgeStyle.Render(g.Type)

			row := lipgloss.JoinHorizontal(lipgloss.Top, emoji, code, desc, "  ", typeBadge)

			if i == m.cursor {
				cursor := CursorStyle.Render("▶ ")
				sb.WriteString(cursor + ListItemSelectedStyle.Render(row))
			} else {
				sb.WriteString("  " + ListItemStyle.Render(row))
			}
			sb.WriteString("\n")
		}

		// Scroll indicator
		if len(m.filtered) > listVisibleItems {
			scrollInfo := fmt.Sprintf("  [ %d–%d of %d ]", m.offset+1, end, len(m.filtered))
			sb.WriteString(HeaderSubStyle.Render(scrollInfo))
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString(Divider(m.width - 4))
	sb.WriteString("\n")

	// Help bar
	help := strings.Join([]string{
		HelpItem("↑/↓", "navigate"),
		HelpItem("  /", "search"),
		HelpItem("  Enter", "select"),
		HelpItem("  q/Ctrl+C", "quit"),
	}, "")
	sb.WriteString(HelpStyle.Render(help))

	return sb.String()
}
