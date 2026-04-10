package ui

import (
	"file-system/core"
	"file-system/utils"
	"path"

	tea "github.com/charmbracelet/bubbletea"
)

func HandleNavigationKeys(key tea.KeyMsg, m *ListModel) {
	switch key.String() {
	case "down":
		m.SelectedIndex = (min(m.SelectedIndex+1, len(m.FilteredView)-1))
	case "up":
		m.SelectedIndex = (max(m.SelectedIndex-1, 0))

	case tea.KeyEnter.String():
		if m.FilteredView[m.SelectedIndex].IsDir {
			m.CurrentDir = m.FilteredView[m.SelectedIndex].PathFromHome
			m.Files = core.GetDirectoryData(m.CurrentDir)
			m.FilteredView = m.Files
			m.SelectedIndex = 0
			m.searchStr = ""
			resetIndexes(m)
		}
	case tea.KeyBackspace.String():
		// handle search mode as well
		if m.CurrentDir == utils.GetHomePath() {
			return
		}
		prevDir := m.CurrentDir
		m.CurrentDir = path.Dir(m.CurrentDir)
		m.Files = core.GetDirectoryData(m.CurrentDir)
		m.FilteredView = m.Files
		m.searchStr = ""
		m.SelectedIndex = findIndex(m.FilteredView, prevDir)
		resetIndexes(m)
	}
}
