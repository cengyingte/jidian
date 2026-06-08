package controllers

import (
	"yldetection/models"

	"github.com/astaxie/beego"
)

type LoginLogout struct {
	beego.Controller
}

func (c *LoginLogout) Logout() {
	code := models.SUCCSE
	c.Data["json"] = map[string]interface{}{
		"code":    code,
		"message": models.GetErrmsg(code),
	}
	c.ServeJSON()
}
