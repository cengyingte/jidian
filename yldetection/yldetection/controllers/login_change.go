package controllers

import (
	"yldetection/middleware"
	"yldetection/models"

	"github.com/astaxie/beego"
)

// 用户名,密码修改
type LoginChange struct {
	beego.Controller
}

func (c *LoginChange) Change() {

	//beego.Info("UserChange : ", c)
	ret := 0
	code := models.ERROR

	username := c.GetString("user")
	password := c.GetString("pass")
	newUser := c.GetString("newuser")
	newPass := c.GetString("newpass")
	newPassTwo := c.GetString("newpasstwo")
	tokenHeader := c.Ctx.Request.Header.Get("Authorization")
	currentUser := middleware.FromTokenGetName(tokenHeader, "xmrbiUser")
	if currentUser == username {
		ret = models.CheckLogin(username, password)
		if ret == models.SUCCSE || ret == models.ERROR_USER_NO_RIGHT {
			if newPass == newPassTwo {
				if username == newUser {
					//名字相同
					u, err := models.GetUser(username)
					if err == nil {
						u.Password = newPass
						models.ChangePwd(u.Role, &u)
						code = models.SUCCSE
					}
				} else {
					//名字不相同
					_, err := models.GetUser(newUser)
					if err != nil {
						u, _ := models.GetUser(username)
						u.Username = newUser
						models.EditUser(u.Role, &u)
						u.Password = newPass
						models.ChangePwd(u.Role, &u)
						code = models.SUCCSE
					}
				}
			}
		}
	}

	c.Data["json"] = map[string]interface{}{
		"code": code,
	}
	c.ServeJSON()
}
