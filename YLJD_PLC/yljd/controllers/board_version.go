package controllers

import (
	"os/exec"
	"yljd/models"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/astaxie/beego"
)

var uploadName = beego.AppConfig.String("appname") + ".tar.gz"

// 升级接口
type UploadCon struct {
	beego.Controller
}

func (c *UploadCon) Upload() {
	f, h, err := c.GetFile("file")
	if err == nil {
		defer f.Close()

		shell := utilstool.GetAbsPath() + "/etc/shell/"
		path := shell + h.Filename
		if h.Filename == uploadName {
			c.SaveToFile("file", path)

			// exe := exec.Command(shell + "upload.sh")
			// exe.Start()
			exepara := shell + "upload.sh"
			// exe := exec.Command("nohup", shell+"upload.sh", "> /dev/null", "2>&1", "&")
			exe := exec.Command(shell+"upload.sh", "> /dev/null", "2>&1", "&")
			exe.Start()
			// exe.Wait()
			logtool.Handler.Info("up : %s,err:%v", "nohup "+exepara+" > /dev/null 2>&1 &", err)
		} else if h.Filename == "init.db" {
			c.SaveToFile("file", path)

			// exe := exec.Command(shell + "updb.sh")
			// exe.Start()
			// fmt.Println("init.db")
			exepara := shell + "updb.sh"
			// exe := exec.Command("nohup", shell+"updb.sh", "> /dev/null", "2>&1", "&")
			exe := exec.Command(shell+"updb.sh", "> /dev/null", "2>&1", "&")
			exe.Start()
			// exe.Wait()
			logtool.Handler.Info("up : %s,err:%v", "nohup "+exepara+" > /dev/null 2>&1 &", err)
		}
	}
	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
	}
	c.ServeJSON()
}

func (c *UploadCon) GetVersion() {

	var version models.VersionInfo
	version.Read()

	c.Data["json"] = map[string]interface{}{
		"message": version,
		"code":    models.SUCCSE,
	}
	beego.Info("GetVersion :", version)

	c.ServeJSON()

}
