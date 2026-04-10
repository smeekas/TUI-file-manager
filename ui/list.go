package ui

import (
	"file-system/constant"
	"file-system/core"
	"file-system/utils"
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ListModel struct {
	Files         []core.DirInfo
	FilteredView  []core.DirInfo
	SelectedIndex int
	CurrentDir    string
	StartIndex    int
	EndIndex      int
	mode          constant.MODES
	searchStr     string
}

func InitialModel(dirs []core.DirInfo, currDir string) ListModel {
	return ListModel{
		Files:         dirs,
		FilteredView:  dirs,
		SelectedIndex: 0,
		CurrentDir:    currDir,
		StartIndex:    0,
		EndIndex:      constant.MaxLength,
		mode:          constant.Navigation,
		searchStr:     "",
	}
}

func (m ListModel) Init() tea.Cmd {
	return nil
}
func (m ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if m.mode == constant.Navigation {

			HandleNavigationKeys(keyMsg, &m)

		} else {
			HandleSearchKeys(keyMsg, &m)

		}

		switch keyMsg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "alt+m":
			if m.mode == constant.Navigation {
				m.mode = constant.Search
			} else {
				m.mode = constant.Navigation
			}

		}
	}

	if m.SelectedIndex < m.StartIndex {
		m.StartIndex = m.SelectedIndex
		m.EndIndex = m.StartIndex + constant.MaxLength
	} else if m.SelectedIndex >= m.EndIndex {
		m.EndIndex = m.SelectedIndex
		m.StartIndex = int(max(0, m.EndIndex-constant.MaxLength))
	}
	m.EndIndex = (min(m.EndIndex, len(m.FilteredView)-1))
	return m, nil
}

func (m ListModel) View() string {
	style := lipgloss.NewStyle().Background(lipgloss.Color("#2FA4D7")).Foreground(lipgloss.Color("#ffffff"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#2FA4D7"))
	currDirStyle := lipgloss.NewStyle().Width(100).Border(lipgloss.Border{Top: "-", Bottom: "-"})
	activeModeStyle := lipgloss.NewStyle().Background(lipgloss.Color("#ffffff"))
	inActiveModeStyle := lipgloss.NewStyle()

	s := fmt.Sprintln(currDirStyle.Render(m.CurrentDir))

	s += fmt.Sprintln(headerStyle.Render(fmt.Sprintf("%-75s %s", "NAME", "SIZE")))
	for i, file := range m.FilteredView[m.StartIndex : m.EndIndex+1] {
		size := ""
		if file.IsDir {
			size = fmt.Sprint(strconv.Itoa(file.Len), " files")
		} else {
			size = utils.FormatFileSize(file.Size)
		}
		if i+m.StartIndex == m.SelectedIndex {
			s += fmt.Sprintln(style.Render(fmt.Sprintf("%-75s %.10s", file.Name, size)))
		} else {
			s += fmt.Sprintln(fmt.Sprintf("%-75s %.10s", file.Name, size))
		}
	}

	allModes := []constant.MODES{constant.Navigation, constant.Search}
	myStr := ""
	for _, mode := range allModes {
		if mode == (m.mode) {
			myStr += activeModeStyle.Render(string(mode) + " ")
		} else {
			myStr += inActiveModeStyle.Render(string(mode) + " ")
		}
	}
	s += fmt.Sprintln("\nMODE: " + myStr + " (press alt+m to change mode.)")
	if m.mode == constant.Navigation {
		s += "use up/down arrow key to navigate. Enter to go in directory, Backspace to go back."
	} else {
		s += "search: " + m.searchStr
	}
	return s
}

func resetIndexes(m *ListModel) {
	m.StartIndex = 0
	m.EndIndex = constant.MaxLength
}
func findIndex(files []core.DirInfo, file string) int {
	for i, ifile := range files {
		if ifile.PathFromHome == file {
			return i
		}
	}
	return 0
}
