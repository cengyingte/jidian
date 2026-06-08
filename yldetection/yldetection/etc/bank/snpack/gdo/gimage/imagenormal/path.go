package imagenormal

import (
	"os"
	"os/exec"
	"path/filepath"
)

func pathGet() string {
	path, _ := exec.LookPath(os.Args[0])
	fileFullPath, _ := filepath.Abs(path)
	relativePath := filepath.Dir(fileFullPath)
	return relativePath + "/etc/stt/simsun.ttc"
}
