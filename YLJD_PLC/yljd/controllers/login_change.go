package controllers

import (
	"yljd/models"

	"github.com/astaxie/beego"
)

// 账号修改
type LoginChange struct {
	beego.Controller
}

func (c *LoginChange) Change() {
	code := models.ERROR

	username := c.GetString("user")
	password := c.GetString("pass")

	newUser := c.GetString("newuser")
	newPass := c.GetString("newpass")
	newPassTwo := c.GetString("newpasstwo")

	code = models.CheckLogin(username, password)
	if code == models.SUCCSE && newPass == newPassTwo {
		persionInfo := models.PersionInfo{}
		persionInfo.Read()
		persionInfo.User = newUser
		persionInfo.Password = models.ScryptPw(newPass)
		persionInfo.Change()
	}

	c.Data["json"] = map[string]interface{}{
		"code": code,
	}
	c.ServeJSON()
}
