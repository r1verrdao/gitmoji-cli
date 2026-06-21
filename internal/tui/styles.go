package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorPrimary    = lipgloss.Color("#7C3AED") // violet
	colorAccent     = lipgloss.Color("#A78BFA") // light violet
	colorSuccess    = lipgloss.Color("#10B981") // emerald
	colorWarning    = lipgloss.Color("#F59E0B") // amber
	colorMuted      = lipgloss.Color("#6B7280") // gray
	colorText       = lipgloss.Color("#F3F4F6") // near white
	colorBackground = lipgloss.Color("#111827") // dark gray
	colorSurface    = lipgloss.Color("#1F2937") // slightly lighter
	colorBorder     = lipgloss.Color("#374151") // border gray
	colorSelected   = lipgloss.Color("#4C1D95") // dark violet (selected bg)

	// Base styles
	BaseStyle = lipgloss.NewStyle().
			Background(colorBackground).
			Foreground(colorText)

	// Header
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			Background(colorSurface).
			Padding(0, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary)

	HeaderTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorAccent)

	HeaderSubStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	// Search bar
	SearchLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary)

	SearchActiveStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Background(colorSurface).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(0, 1)

	SearchInactiveStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Background(colorSurface).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorder).
				Padding(0, 1)

	// List items
	ListItemStyle = lipgloss.NewStyle().
			Foreground(colorText).
			Padding(0, 1)

	ListItemSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorText).
				Background(colorSelected).
				Padding(0, 1)

	EmojiStyle = lipgloss.NewStyle().
			Width(4)

	CodeStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Width(24)

	DescStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	TypeBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBackground).
			Background(colorPrimary).
			Padding(0, 1)

	// Form
	FormLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			Width(10)

	FormFieldActiveStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Background(colorSurface).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(0, 1).
				Width(50)

	FormFieldInactiveStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Background(colorSurface).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorder).
				Padding(0, 1).
				Width(50)

	OptionalBadge = lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true)

	// Preview
	PreviewBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorSuccess).
			Padding(1, 3).
			Margin(1, 0)

	PreviewCommitStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorText).
				Background(colorSurface).
				Padding(0, 2)

	DryRunBadgeStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorBackground).
				Background(colorWarning).
				Padding(0, 1)

	// Help bar
	HelpStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Background(colorSurface).
			Padding(0, 1).
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(colorBorder)

	HelpKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	// Status / error
	SuccessStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSuccess)

	ErrorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#EF4444"))

	// Section title
	SectionTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary).
				MarginBottom(1)

	// Divider
	DividerStyle = lipgloss.NewStyle().
			Foreground(colorBorder)

	// Cursor indicator
	CursorStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)
)

// HelpItem renders a key + description pair.
func HelpItem(key, desc string) string {
	return HelpKeyStyle.Render(key) + " " + HelpDescStyle.Render(desc)
}

// Divider returns a horizontal divider string.
func Divider(width int) string {
	line := ""
	for i := 0; i < width; i++ {
		line += "─"
	}
	return DividerStyle.Render(line)
}
