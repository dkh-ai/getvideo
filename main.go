package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type phase int

const (
	phaseInputURL phase = iota
	phaseFetchingMetadata
	phaseShowMetadata
	phaseDownloading
	phaseAskTranscribe
	phaseExtractAudio
	phaseTranscribing
	phaseWritingFiles
	phaseDone
	phaseError
)

type model struct {
	phase phase
	url   string
	err   error
}

func initialModel(url string) model {
	m := model{}
	if url != "" {
		m.url = url
		m.phase = phaseFetchingMetadata
	} else {
		m.phase = phaseInputURL
	}
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	return fmt.Sprintf("getvideo TUI\nPhase: %d\nURL: %s\n\nPress q to quit.\n", m.phase, m.url)
}

func main() {
	url := ""
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	p := tea.NewProgram(initialModel(url))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
