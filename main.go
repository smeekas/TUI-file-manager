package main

import (
	"file-system/core"
	models "file-system/ui"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	homeDir, homeError := os.UserHomeDir()
	if homeError != nil {
		panic(homeError)
	}

	p := tea.NewProgram(models.InitialModel(core.GetDirectoryData(homeDir), homeDir), tea.WithAltScreen(), tea.WithMouseAllMotion())
	_, err := p.Run()
	if err != nil {
		fmt.Println(err)
	}
}
