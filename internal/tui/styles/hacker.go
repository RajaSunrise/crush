package styles

import (
	"github.com/charmbracelet/lipgloss/v2"
)

func NewHackerTheme() *Theme {
	t := &Theme{
		Name:   "Hacker",
		IsDark: true,

		Primary:   lipgloss.Color("#00ff00"), // Bright Green
		Secondary: lipgloss.Color("#00dd00"), // Slightly darker green
		Tertiary:  lipgloss.Color("#00bb00"), // Even darker green
		Accent:    lipgloss.Color("#00ff00"), // Bright Green

		// Backgrounds
		BgBase:        lipgloss.Color("#000000"), // Black
		BgBaseLighter: lipgloss.Color("#111111"), // Slightly lighter black
		BgSubtle:      lipgloss.Color("#222222"), // Dark grey
		BgOverlay:     lipgloss.Color("#333333"), // Grey

		// Foregrounds
		FgBase:      lipgloss.Color("#00ff00"), // Bright Green
		FgMuted:     lipgloss.Color("#00dd00"), // Slightly darker green
		FgHalfMuted: lipgloss.Color("#00bb00"), // Even darker green
		FgSubtle:    lipgloss.Color("#009900"), // Dark green
		FgSelected:  lipgloss.Color("#000000"), // Black

		// Borders
		Border:      lipgloss.Color("#005500"), // Dark green
		BorderFocus: lipgloss.Color("#00ff00"), // Bright Green

		// Status
		Success: lipgloss.Color("#00ff00"), // Bright Green
		Error:   lipgloss.Color("#ff0000"), // Bright Red
		Warning: lipgloss.Color("#ffff00"), // Bright Yellow
		Info:    lipgloss.Color("#00ffff"), // Bright Cyan

		// Colors
		White: lipgloss.Color("#ffffff"), // White

		BlueLight: lipgloss.Color("#00ffff"), // Bright Cyan
		Blue:      lipgloss.Color("#00aaff"), // Bright Blue

		Yellow: lipgloss.Color("#ffff00"), // Bright Yellow

		Green:      lipgloss.Color("#00ff00"), // Bright Green
		GreenDark:  lipgloss.Color("#00bb00"), // Dark green
		GreenLight: lipgloss.Color("#00dd00"), // Light green

		Red:      lipgloss.Color("#ff0000"), // Bright Red
		RedDark:  lipgloss.Color("#dd0000"), // Dark red
		RedLight: lipgloss.Color("#ff5555"), // Light red
		Cherry:   lipgloss.Color("#ff0055"), // Cherry red
	}

	// LSP and MCP status.
	t.ItemOfflineIcon = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).SetString("●")
	t.ItemBusyIcon = t.ItemOfflineIcon.Foreground(lipgloss.Color("#ffff00"))
	t.ItemErrorIcon = t.ItemOfflineIcon.Foreground(lipgloss.Color("#ff0000"))
	t.ItemOnlineIcon = t.ItemOfflineIcon.Foreground(lipgloss.Color("#00ff00"))

	return t
}
