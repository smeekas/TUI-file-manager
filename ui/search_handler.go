package ui

import (
	"file-system/core"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func HandleSearchKeys(key tea.KeyMsg, m *ListModel) {
	switch key.String() {

	case tea.KeyBackspace.String():
		// handle search mode as well
		if len(m.searchStr) != 0 {

			m.searchStr = m.searchStr[0 : len(m.searchStr)-1]
			filteredView := make([]core.DirInfo, 0)
			for _, file := range m.Files {
				if strings.Contains(strings.ToLower(file.Name), strings.ToLower(m.searchStr)) {
					filteredView = append(filteredView, file)
				}
			}
			m.FilteredView = filteredView
		}
		resetIndexes(m)
		return
	default:
		if len(key.String()) == 1 {
			intRune := int(key.String()[0])
			if intRune >= 97 && intRune <= 122 || intRune >= 65 && intRune <= 91 {

				m.searchStr += string(key.String()[0])
				filteredView := make([]core.DirInfo, 0)
				for _, file := range m.Files {
					if strings.Contains(strings.ToLower(file.Name), strings.ToLower(m.searchStr)) {
						filteredView = append(filteredView, file)
					}
				}
				m.FilteredView = filteredView
			}
			resetIndexes(m)
		}
	}
}
