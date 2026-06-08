package controllers

import (
	"os"
	"strings"
	"time"
	"yljd/models"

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
		// gproc.ShellExec(`reboot`)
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
