package controllers

import (
	"yldetection/middleware"
	"yldetection/models"

	"github.com/astaxie/beego"
)

// 登录校验
type LoginCheck struct {
	beego.Controller
}

func (c *LoginCheck) Check() {

	code := models.ERROR
	var token string

	username := c.GetString("username")
	password := c.GetString("password")
	beego.Info("username:", username)
	beego.Info("password:", password)
	code = models.CheckLogin(username, password)
	if code == models.SUCCSE {
		token, code = middleware.SetToken(username)
		code = models.SUCCSE
	}
	c.Data["json"] = map[string]interface{}{
		"token":   token,
		"code":    code,
		"message": models.GetErrmsg(code),
	}
	c.ServeJSON()
}
