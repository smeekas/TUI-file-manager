package utils

import (
	"fmt"
	"os"
	"path"
)

func GetPath(currPath string) string {
	homeDir, homeError := os.UserHomeDir()
	if homeError != nil {
		panic(homeError)
	}
	return path.Join(homeDir, currPath)
	// return fmt.Sprintln(strings.Trim(homeDir, " "), "/", strings.Trim(path, " "))
}

func GetHomePath() string {
	homeDir, homeError := os.UserHomeDir()
	if homeError != nil {
		panic(homeError)
	}
	return homeDir
}

func GetDirLen(path string) int {
	var dirPath string = GetPath(path)
	fs, err := os.ReadDir(dirPath)
	if err != nil {
		return 0
	}
	return len(fs)
}

func FormatFileSize(size int) string {
	kb := 1024 // bytes/ 1024=> KB
	mb := kb * 1024
	gb := mb * 1024

	if size >= gb {
		return fmt.Sprintf("%.2f GiB", (float32(size) / float32(gb)))
	} else if size >= mb {
		return fmt.Sprintf("%.2f MiB", float32(size)/float32(mb))
	} else if size >= kb {
		return fmt.Sprintf("%.2f KiB", float32(size)/float32(kb))
	}
	return fmt.Sprintf("%d B", size)
}
