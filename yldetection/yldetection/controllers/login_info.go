package controllers

import (
	"yldetection/models"

	"github.com/astaxie/beego"
)

type LoginInfo struct {
	beego.Controller
}

func (c *LoginInfo) GetInfo() {
	code := models.SUCCSE
	//token:= c.GetString("token")
	c.Data["json"] = map[string]interface{}{
		"code":    code,
		"message": models.GetErrmsg(code),
		"name":    "admin",
		"avatar":  "./favicon.ico",
		"roles":   "admin",
	}
	c.ServeJSON()
}
