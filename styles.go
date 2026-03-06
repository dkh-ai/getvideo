package main

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary   = lipgloss.Color("#7D56F4")
	colorSuccess   = lipgloss.Color("#04B575")
	colorError     = lipgloss.Color("#FF4672")
	colorMuted     = lipgloss.Color("#626262")
	colorHighlight = lipgloss.Color("#FAFAFA")

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(0, 1).
			MarginBottom(1)

	panelTitleStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	doneStyle    = lipgloss.NewStyle().Foreground(colorSuccess)
	activeStyle  = lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
	pendingStyle = lipgloss.NewStyle().Foreground(colorMuted)
	errorStyle   = lipgloss.NewStyle().Foreground(colorError).Bold(true)

	labelStyle = lipgloss.NewStyle().Foreground(colorMuted).Width(10)
	valueStyle = lipgloss.NewStyle().Foreground(colorHighlight)

	headerStyle = lipgloss.NewStyle().
			Foreground(colorHighlight).
			Background(colorPrimary).
			Bold(true).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().Foreground(colorMuted)
)
