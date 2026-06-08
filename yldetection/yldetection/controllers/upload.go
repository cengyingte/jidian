package controllers

import (
	"os"
	"os/exec"
	"strings"
	"time"
	"yldetection/models"
	"yldetection/work/autogetversion"
	"yldetection/work/autoupload"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"github.com/astaxie/beego"
)

type RebootCon struct {
	beego.Controller
}

func (c *RebootCon) Reboot() {
	value := c.GetString("sys_call")
	ret := strings.Contains(value, "hardware")
	if ret {
		//硬件重启
		beego.Info("硬件重启")
		utils.RebootSystem()
	} else {
		//软件重启
		beego.Info("软件重启")
		go func() {
			time.Sleep(time.Second * 2)
			os.Exit(0)
		}()
	}

	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
	}

	c.ServeJSON()

}

const uploadName = "yldetection.tar.gz"

// 升级接口
type UploadCon struct {
	beego.Controller
}

func (c *UploadCon) Upload() {
	f, h, err := c.GetFile("file")
	if err == nil {
		defer f.Close()

		platform := utils.GetPlatformValue()

		if platform == utils.Windows {
			path := "./etc/shell/" + h.Filename
			if h.Filename == uploadName {
				c.SaveToFile("file", path)
			}
		} else {
			shell := utils.GetWorkPath() + "/etc/shell/"
			path := shell + h.Filename
			if h.Filename == uploadName {
				c.SaveToFile("file", path)
				loglog.Handler.Info("nohup %s", shell+"upload.sh")
				exe := exec.Command("nohup", shell+"upload.sh")
				err = exe.Start()
				loglog.Handler.Info("nohup %s,end %v", shell+"upload.sh", err)
			}
		}
	}
	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
	}
	c.ServeJSON()
}

func (c *UploadCon) GetVersion() {

	var msg models.VersionInfo
	msg.Read()
	c.Data["json"] = map[string]interface{}{
		"message": msg,
		"code":    models.SUCCSE,
	}
	beego.Info("GetVersion :", msg)

	c.ServeJSON()

}

// 升级接口
type AutoUploadCon struct {
	beego.Controller
}

func (c *AutoUploadCon) Upload() {
	url := c.Ctx.Input.Query("url")
	var versionInfo models.VersionInfo
	versionInfo.Read()
	err := autoupload.AutoDo(url, versionInfo)

	c.Data["json"] = map[string]interface{}{
		"message": err.Error(),
		"code":    models.SUCCSE,
	}
	c.ServeJSON()
}

func (c *AutoUploadCon) GetNewVersion() {
	var msg interface{}
	url := c.Ctx.Input.Query("url")
	var versionInfo models.VersionInfo
	versionInfo.Read()
	err, firmwareVersion := autogetversion.GetNewVersion(
		url,
		versionInfo.AppName,
		"linux",
		versionInfo.Hardware,
		"",
	)
	if err == nil {
		msg = firmwareVersion
	} else {
		loglog.Handler.Warn(" url :%s, GetNewVersion %v", url, err)
		msg = err.Error()
	}

	c.Data["json"] = map[string]interface{}{
		"message": msg,
		"code":    models.SUCCSE,
	}

	c.ServeJSON()

}
