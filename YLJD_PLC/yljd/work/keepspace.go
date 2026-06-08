package work

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/gogf/gf/os/gproc"
)

func KeepSpace(path string, max int, fileType string) (bool, error) {
	cmd := fmt.Sprintf("du -sm %s | cut -f 1", path)
	res, err := gproc.ShellExec(cmd)
	if err == nil {
		numStr := strings.TrimSpace(res)
		fileSize, err := strconv.Atoi(numStr)
		if err == nil {
			if fileSize > max {
				cmd = fmt.Sprintf("ls -rt %s%s | head -n 1 | xargs rm -rf", path, fileType)
				_, err = gproc.ShellExec(cmd)
				logtool.Handler.Info("the size of this directory is %dM, more than %dM, execute : %s,err : %v", fileSize, max, cmd, err)
				if err == nil {
					return true, err
				}
			}
		}
	}
	return false, err
}

func keep_task() {

	// gcron.AddSingleton("0/5 * * * * ?", func() {
	// 	imgPath := utilstool.GetAbsPath() + "/etc/img/"
	// 	if _, err := os.Stat(imgPath); os.IsNotExist(err) {
	// 		//创建目录
	// 		os.MkdirAll(imgPath, 0x666)
	// 	}
	// 	KeepSpace(imgPath, 200, "*.jpg")
	// })

	go func() {
		logPath := utilstool.GetAbsPath() + "/etc/logs/"
		for {
			if _, err := os.Stat(logPath); os.IsNotExist(err) {
				//创建目录
				os.MkdirAll(logPath, 0x666)
			}
			KeepSpace(logPath, 15, "*.log")
			time.Sleep(time.Second * 20)
		}
	}()
}
