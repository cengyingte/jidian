package upgrade

import (
	"os"
	"os/exec"
	"yljd/internal/protocol"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/astaxie/beego"
)

var dowmtemp string = ""
var uploadName = beego.AppConfig.String("appname") + ".tar.gz"
var shName = "temp.sh"

func init() {
	dowmtemp = utilstool.GetAbsPath() + "/etc/shell/"

}

func UpgradeTask(req *protocol.UpgradeReq) {
	localversion := getlocalVersion()
	var upflag bool = false
	if !upflag && utilstool.StringCompare(req.Version, localversion) {
		logtool.Handler.Info("localversion [%s] upgrade to nowversion [%s]", localversion, req.Version)

		if utilstool.GetFile(req.FileUrl, uploadName, dowmtemp, req.FileMd5, req.Md5Flag) {
			logtool.Handler.Info("GetFile to %s%s", dowmtemp, uploadName)
			if req.ShUrl == "" {
				upflag = true
			} else {
				if utilstool.GetFile(req.ShUrl, shName, dowmtemp, req.ShMd5, req.Md5Flag) {
					os.Chmod(dowmtemp+shName, 0777)
					upflag = true
				}
			}
			if upflag {
				if req.ShUrl != "" {
					exe := exec.Command(dowmtemp + shName)
					exe.Start()
					exe.Wait()
				}
				exe2 := exec.Command(dowmtemp + "upload.sh")
				exe2.Start()

				if req.ShUrl != "" {
					os.Remove(dowmtemp + shName)
				}
				//os.Remove(dowmtemp + uploadName)
			}
		}

		upflag = false
	}
}
