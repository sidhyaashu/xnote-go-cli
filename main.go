package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var vaultDir string

// ---------- Styles ----------
var (
	headerStyle = lipgloss.NewStyle().
		Border(lipgloss.ThickBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 4).
		Align(lipgloss.Center)

	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4"))

	subtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A1A1AA"))

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280"))

	statusStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#22C55E"))
)

// ---------- List Item ----------
type noteItem struct {
	title string
	desc  string
}

func (i noteItem) Title() string       { return i.title }
func (i noteItem) Description() string { return i.desc }
func (i noteItem) FilterValue() string { return i.title }

// ---------- Model ----------
type model struct {
	mode string // welcome | create | list | edit

	input    textinput.Model
	editor   textarea.Model
	list     list.Model
	file     *os.File
	filename string

	width  int
	height int
}

// ---------- Init ----------
func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	vaultDir = filepath.Join(home, ".xnote")
	os.MkdirAll(vaultDir, 0750)
}

func initialModel() model {
	// Input
	ti := textinput.New()
	ti.Placeholder = "Note title..."
	ti.Focus()

	// Editor
	ta := textarea.New()
	ta.Placeholder = "Start writing your note..."
	ta.ShowLineNumbers = false
	ta.Blur()

	// List
	l := list.New(loadNotes(), list.NewDefaultDelegate(), 50, 15)
	l.Title = "Your Notes"

	return model{
		mode:   "welcome",
		input: ti,
		editor: ta,
		list:  l,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

// ---------- Update ----------
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width-4, msg.Height-12)

	case tea.KeyMsg:
		switch msg.String() {

		case "ctrl+q":
			return m, tea.Quit

		case "ctrl+n":
			m.mode = "create"
			m.input.Focus()

		case "ctrl+l":
			m.mode = "list"
			m.list.SetItems(loadNotes())

		case "ctrl+s":
			if m.mode == "edit" && m.file != nil {
				m.file.Truncate(0)
				m.file.Seek(0, 0)
				m.file.WriteString(m.editor.Value())
				m.file.Sync()
			}

		case "enter":
			if m.mode == "create" {
				name := m.input.Value()
				if name != "" {
					path := filepath.Join(vaultDir, name+".md")
					file, _ := os.Create(path)
					m.file = file
					m.filename = name
					m.editor.SetValue("")
					m.editor.Focus()
					m.input.SetValue("")
					m.mode = "edit"
				}
			}

			if m.mode == "list" {
				item := m.list.SelectedItem().(noteItem)
				path := filepath.Join(vaultDir, item.title)
				content, _ := os.ReadFile(path)
				file, _ := os.OpenFile(path, os.O_RDWR, 0644)

				m.file = file
				m.editor.SetValue(string(content))
				m.editor.Focus()
				m.mode = "edit"
			}

		case "esc":
			m.mode = "welcome"
			m.editor.Blur()
			m.input.Blur()
		}
	}

	// Update active component
	switch m.mode {
	case "create":
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)

	case "edit":
		m.editor, cmd = m.editor.Update(msg)
		cmds = append(cmds, cmd)

	case "list":
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// ---------- View ----------
func (m model) View() string {
	header := headerStyle.Render(
		lipgloss.JoinVertical(
			lipgloss.Center,
			titleStyle.Render("Xnote"),
			subtitleStyle.Render("Smart terminal notes"),
		),
	)

	var body string

	switch m.mode {
	case "create":
		body = m.input.View()

	case "list":
		body = m.list.View()

	case "edit":
		body = m.editor.View()

	default:
		body = statusStyle.Render("Press Ctrl+n to create or Ctrl+l to open notes")
	}

	help := helpStyle.Render(
		"Ctrl+n New • Ctrl+l List • Ctrl+s Save • Esc Back • Ctrl+q Quit",
	)

	return fmt.Sprintf("\n%s\n\n%s\n\n%s\n", header, body, help)
}

// ---------- Helpers ----------
func loadNotes() []list.Item {
	items := []list.Item{}

	entries, _ := os.ReadDir(vaultDir)
	for _, e := range entries {
		if !e.IsDir() {
			info, _ := e.Info()
			items = append(items, noteItem{
				title: e.Name(),
				desc:  "Modified " + info.ModTime().Format(time.RFC822),
			})
		}
	}
	return items
}

// ---------- Main ----------
func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}