package pages

import "github.com/charmbracelet/lipgloss"

var (
	ItemStyle     = lipgloss.NewStyle().Padding(0, 2)
	SelectedStyle = lipgloss.NewStyle().
			Background(lipgloss.AdaptiveColor{Light: "#E6F3FF", Dark: "#5F5FFF"}).
			Foreground(lipgloss.AdaptiveColor{Light: "#003366", Dark: "#FFFFD7"}).
			Padding(0, 2)
	CheckedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#006600", Dark: "#00FF00"}).
			Padding(0, 2)
	HelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#808080"}).
			Align(lipgloss.Center)
	SpinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#1E90FF"})
	PreviewStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#999999", Dark: "#808080"}).
			Padding(1, 2)
	ResultStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#1E90FF"}).
			Padding(1, 2)

	TabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#999999", Dark: "#808080"})

	ActiveTabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#1E90FF"}).
			Background(lipgloss.AdaptiveColor{Light: "#0066CC", Dark: "#1E90FF"}).
			Foreground(lipgloss.Color("#FFFFFF"))

	PopupStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#006600", Dark: "#00FF00"}).
			Background(lipgloss.AdaptiveColor{Light: "#F0F0F0", Dark: "#1a1a1a"}).
			Padding(1, 2).
			Width(40).
			Align(lipgloss.Center)
)
