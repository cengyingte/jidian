package utilstool

import (
	"os"
	"os/exec"
	"path/filepath"
)

var absPath string

func pathInit() {
	path, _ := exec.LookPath(os.Args[0])
	fileFullPath, _ := filepath.Abs(path)
	absPath = filepath.Dir(fileFullPath)
}

func GetAbsPath() string {
	return absPath
}
