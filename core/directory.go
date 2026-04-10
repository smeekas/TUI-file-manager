package core

import (
	"file-system/utils"
	"os"
	"path"
)

func GetDirectoryData(currPath string) []DirInfo {
	fs, error := os.ReadDir(currPath)
	if error != nil {
		return make([]DirInfo, 1)
	}
	directoryInfo := make([]DirInfo, 0)
	for i := 0; i < len(fs); i++ {
		isDir := fs[i].IsDir()
		currDirInfo := DirInfo{Name: fs[i].Name(), IsDir: isDir}
		currDirInfo.PathFromHome = path.Join(currPath, fs[i].Name())
		if isDir {
			currDirInfo.Len = utils.GetDirLen(fs[i].Name())
		} else {
			fileInfo, error := fs[i].Info()
			if error != nil {
				panic(error)
			}
			currDirInfo.Size = int(fileInfo.Size())
		}
		currDirInfo.ParentDir = currPath
		directoryInfo = append(directoryInfo, currDirInfo)
	}
	return directoryInfo
}
