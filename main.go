package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

// Messages
type metadataMsg struct{ meta *videoMetadata }
type downloadDoneMsg struct{}
type extractDoneMsg struct{}
type transcribeDoneMsg struct{ text string }
type writeFilesDoneMsg struct{}
type errMsg struct{ err error }

type model struct {
	phase     phase
	url       string
	meta      *videoMetadata
	folderDir string

	textInput textinput.Model
	spinner   spinner.Model
	progress  progress.Model

	cursor         int
	logs           []string
	err            error
	width          int
	quitting       bool
	transcriptText string
	startTime      time.Time
}

func initialModel(arg string) model {
	ti := textinput.New()
	ti.Placeholder = "https://www.youtube.com/watch?v=..."
	ti.CharLimit = 500
	ti.Width = 60

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(colorPrimary)

	p := progress.New(progress.WithDefaultGradient())

	m := model{
		textInput: ti,
		spinner:   s,
		progress:  p,
		width:     80,
	}

	if arg == "" {
		m.phase = phaseInputURL
		ti.Focus()
		m.textInput = ti
	} else if isResumePath(arg) {
		dir := resolveResumePath(arg)
		if dir == "" || !fileExists(dir) {
			m.phase = phaseError
			m.err = fmt.Errorf("folder not found: %s", arg)
		} else {
			m.folderDir = dir
			m.phase = detectResumeState(dir)
			m.addLog(fmt.Sprintf("Resuming from %s", dir))
		}
	} else {
		m.url = arg
		m.phase = phaseFetchingMetadata
	}

	return m
}

func (m *model) addLog(msg string) {
	m.logs = append(m.logs, msg)
	if len(m.logs) > 5 {
		m.logs = m.logs[len(m.logs)-5:]
	}
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spinner.Tick}
	switch m.phase {
	case phaseInputURL:
		cmds = append(cmds, textinput.Blink)
	case phaseFetchingMetadata:
		cmds = append(cmds, m.cmdFetchMetadata())
	case phaseTranscribing:
		cmds = append(cmds, m.cmdTranscribe())
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.progress.Width = msg.Width - 20
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		return m.handleKeyPress(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		p, cmd := m.progress.Update(msg)
		m.progress = p.(progress.Model)
		return m, cmd

	case metadataMsg:
		return m.handleMetadata(msg)
	case downloadDoneMsg:
		return m.handleDownloadDone()
	case extractDoneMsg:
		return m.handleExtractDone()
	case transcribeDoneMsg:
		return m.handleTranscribeDone(msg)
	case writeFilesDoneMsg:
		return m.handleWriteFilesDone()
	case errMsg:
		m.phase = phaseError
		m.err = msg.err
		return m, nil
	}
	return m, nil
}

func (m model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.phase {
	case phaseInputURL:
		switch msg.String() {
		case "enter":
			m.url = m.textInput.Value()
			if m.url == "" {
				return m, nil
			}
			m.phase = phaseFetchingMetadata
			m.addLog("Fetching metadata...")
			return m, m.cmdFetchMetadata()
		case "esc":
			return m, tea.Quit
		default:
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}

	case phaseShowMetadata:
		if msg.String() == "enter" {
			m.phase = phaseDownloading
			m.addLog("Starting download...")
			return m, m.cmdDownload()
		}

	case phaseAskTranscribe:
		switch msg.String() {
		case "left", "right", "h", "l", "tab":
			m.cursor = 1 - m.cursor
		case "enter":
			if m.cursor == 0 {
				m.phase = phaseExtractAudio
				m.addLog("Extracting audio...")
				return m, m.cmdExtractAudio()
			}
			m.phase = phaseWritingFiles
			m.addLog("Writing files...")
			return m, m.cmdWriteFiles()
		}

	case phaseDone, phaseError:
		if msg.String() == "q" || msg.String() == "enter" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) handleMetadata(msg metadataMsg) (model, tea.Cmd) {
	m.meta = msg.meta
	home, _ := os.UserHomeDir()
	folderName := buildFolderName(m.meta)
	m.folderDir = filepath.Join(home, "getvideo", folderName)
	m.phase = phaseShowMetadata
	m.addLog(fmt.Sprintf("Found: %s (%s)", m.meta.Title, m.meta.Duration))
	return m, nil
}

func (m model) handleDownloadDone() (model, tea.Cmd) {
	m.addLog("Download complete")
	m.phase = phaseAskTranscribe
	m.cursor = 0
	return m, nil
}

func (m model) handleExtractDone() (model, tea.Cmd) {
	m.addLog("Audio extracted")
	m.phase = phaseTranscribing
	m.startTime = time.Now()
	m.addLog("Transcribing with mlx-whisper turbo...")
	return m, m.cmdTranscribe()
}

func (m model) handleTranscribeDone(msg transcribeDoneMsg) (model, tea.Cmd) {
	m.transcriptText = msg.text
	elapsed := time.Since(m.startTime).Round(time.Second)
	m.addLog(fmt.Sprintf("Transcription done (%s)", elapsed))
	m.phase = phaseWritingFiles
	return m, m.cmdWriteFiles()
}

func (m model) handleWriteFilesDone() (model, tea.Cmd) {
	m.addLog("Files written")
	m.phase = phaseDone
	return m, nil
}

// Commands

func (m model) cmdFetchMetadata() tea.Cmd {
	url := m.url
	return func() tea.Msg {
		meta, err := fetchMetadata(url)
		if err != nil {
			return errMsg{err}
		}
		return metadataMsg{meta}
	}
}

func (m model) cmdDownload() tea.Cmd {
	url := m.url
	dir := m.folderDir
	return func() tea.Msg {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return errMsg{fmt.Errorf("create folder: %w", err)}
		}
		outPath := filepath.Join(dir, "video.mp4")
		cmd := exec.Command("yt-dlp",
			"-f", "bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/best",
			"-o", outPath,
			url,
		)
		if err := cmd.Run(); err != nil {
			return errMsg{fmt.Errorf("download: %w", err)}
		}
		return downloadDoneMsg{}
	}
}

func (m model) cmdExtractAudio() tea.Cmd {
	dir := m.folderDir
	return func() tea.Msg {
		videoPath := filepath.Join(dir, "video.mp4")
		audioPath := filepath.Join(dir, "audio.m4a")
		if err := extractAudio(videoPath, audioPath); err != nil {
			return errMsg{fmt.Errorf("extract audio: %w", err)}
		}
		return extractDoneMsg{}
	}
}

func (m model) cmdTranscribe() tea.Cmd {
	dir := m.folderDir
	return func() tea.Msg {
		audioPath := filepath.Join(dir, "audio.m4a")
		if err := transcribeAudio(audioPath, dir); err != nil {
			return errMsg{fmt.Errorf("transcribe: %w", err)}
		}
		text, err := readTranscriptOutput(dir)
		if err != nil {
			return errMsg{err}
		}
		return transcribeDoneMsg{text}
	}
}

func (m model) cmdWriteFiles() tea.Cmd {
	meta := m.meta
	url := m.url
	dir := m.folderDir
	transcriptText := m.transcriptText
	return func() tea.Msg {
		aboutPath := filepath.Join(dir, "about.md")
		if !fileExists(aboutPath) && meta != nil {
			content := generateAbout(meta, url)
			if err := os.WriteFile(aboutPath, []byte(content), 0644); err != nil {
				return errMsg{fmt.Errorf("write about.md: %w", err)}
			}
		}
		if transcriptText != "" && meta != nil {
			tPath := filepath.Join(dir, "transcript_source.md")
			content := generateTranscript(meta.Title, url, transcriptText)
			if err := os.WriteFile(tPath, []byte(content), 0644); err != nil {
				return errMsg{fmt.Errorf("write transcript: %w", err)}
			}
		}
		return writeFilesDoneMsg{}
	}
}

// View renders the full TUI.
func (m model) View() string {
	if m.quitting {
		return ""
	}

	var sections []string
	sections = append(sections, headerStyle.Render(" getvideo "))

	if m.meta != nil {
		sections = append(sections, m.viewVideoPanel())
	}

	switch m.phase {
	case phaseInputURL:
		sections = append(sections, m.viewInputURL())
	case phaseAskTranscribe:
		sections = append(sections, m.viewAskTranscribe())
	}

	if m.phase != phaseInputURL {
		sections = append(sections, m.viewPipeline())
	}

	if len(m.logs) > 0 {
		sections = append(sections, m.viewLog())
	}

	if m.err != nil {
		sections = append(sections, errorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	}

	if m.phase == phaseDone {
		sections = append(sections, m.viewDone())
	}

	sections = append(sections, m.viewHelp())

	return strings.Join(sections, "\n") + "\n"
}

func (m model) viewVideoPanel() string {
	rows := []string{
		fmt.Sprintf("%s %s", labelStyle.Render("Title:"), valueStyle.Render(m.meta.Title)),
		fmt.Sprintf("%s %s", labelStyle.Render("Channel:"), valueStyle.Render(m.meta.Channel)),
		fmt.Sprintf("%s %s", labelStyle.Render("Duration:"), valueStyle.Render(m.meta.Duration)),
		fmt.Sprintf("%s %s", labelStyle.Render("Folder:"), valueStyle.Render(m.folderDir)),
	}
	content := strings.Join(rows, "\n")
	return panelStyle.Render(panelTitleStyle.Render("Video") + "\n" + content)
}

func (m model) viewPipeline() string {
	type step struct {
		name  string
		phase phase
	}
	steps := []step{
		{"Metadata", phaseFetchingMetadata},
		{"Download", phaseDownloading},
		{"Extract audio", phaseExtractAudio},
		{"Transcribe", phaseTranscribing},
		{"Write files", phaseWritingFiles},
	}

	var rows []string
	for _, s := range steps {
		var indicator string
		var style lipgloss.Style
		switch {
		case m.phase > s.phase || m.phase == phaseDone:
			indicator = doneStyle.Render("v")
			style = doneStyle
		case m.phase == s.phase:
			indicator = m.spinner.View()
			style = activeStyle
		default:
			indicator = pendingStyle.Render("o")
			style = pendingStyle
		}
		row := fmt.Sprintf("  %s %s", indicator, style.Render(s.name))

		if s.phase == phaseDownloading && m.phase == phaseDownloading {
			row += "\n    " + m.progress.View()
		}
		if s.phase == phaseTranscribing && m.phase == phaseTranscribing {
			elapsed := time.Since(m.startTime).Round(time.Second)
			row += fmt.Sprintf("  %s", pendingStyle.Render(elapsed.String()))
		}
		rows = append(rows, row)
	}
	content := strings.Join(rows, "\n")
	return panelStyle.Render(panelTitleStyle.Render("Pipeline") + "\n" + content)
}

func (m model) viewLog() string {
	content := strings.Join(m.logs, "\n")
	return panelStyle.Render(panelTitleStyle.Render("Log") + "\n" + content)
}

func (m model) viewInputURL() string {
	return panelStyle.Render(
		panelTitleStyle.Render("Enter video URL") + "\n\n" +
			m.textInput.View(),
	)
}

func (m model) viewAskTranscribe() string {
	yes := "[ Yes ]"
	no := "[ No ]"
	if m.cursor == 0 {
		yes = activeStyle.Render("[> Yes <]")
		no = pendingStyle.Render("[  No  ]")
	} else {
		yes = pendingStyle.Render("[ Yes ]")
		no = activeStyle.Render("[> No <]")
	}
	return panelStyle.Render(
		panelTitleStyle.Render("Transcribe video?") + "\n\n" +
			"  " + yes + "  " + no,
	)
}

func (m model) viewDone() string {
	lines := []string{
		doneStyle.Render("VIDEO DOWNLOADED SUCCESSFULLY"),
		"",
	}
	if m.meta != nil {
		lines = append(lines,
			fmt.Sprintf("Title:    %s", m.meta.Title),
			fmt.Sprintf("Channel:  %s", m.meta.Channel),
			fmt.Sprintf("Duration: %s", m.meta.Duration),
		)
	}
	lines = append(lines, fmt.Sprintf("Folder:   %s", m.folderDir))

	if entries, err := os.ReadDir(m.folderDir); err == nil {
		lines = append(lines, "", "Files:")
		for _, e := range entries {
			if !e.IsDir() {
				info, _ := e.Info()
				size := ""
				if info != nil {
					size = formatFileSize(info.Size())
				}
				lines = append(lines, fmt.Sprintf("  %-25s %s", e.Name(), size))
			}
		}
	}
	return panelStyle.Render(strings.Join(lines, "\n"))
}

func (m model) viewHelp() string {
	switch m.phase {
	case phaseInputURL:
		return helpStyle.Render("enter: submit  esc: quit")
	case phaseShowMetadata:
		return helpStyle.Render("enter: start download  ctrl+c: quit")
	case phaseAskTranscribe:
		return helpStyle.Render("left/right: toggle  enter: confirm  ctrl+c: quit")
	case phaseDone:
		return helpStyle.Render("q: quit")
	default:
		return helpStyle.Render("ctrl+c: cancel")
	}
}

func formatFileSize(bytes int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func main() {
	arg := ""
	if len(os.Args) > 1 {
		arg = strings.Join(os.Args[1:], " ")
	}
	p := tea.NewProgram(initialModel(arg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
