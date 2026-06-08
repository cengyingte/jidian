package controllers

import (
	"yljd/models"

	"github.com/astaxie/beego"
)

// 测试接口
type TestCon struct {
	beego.Controller
}

func (c *TestCon) TestPost() {
	// buf := make([]byte, 20*1025)
	// c.Ctx.Request.Body.Read(buf)
	// beego.Info("TestPost : ", string(buf))
	beego.Info("TestPost : ", c.GetString("EventType"))
	beego.Info("TestPost : ", c.GetString("VidiconNumber"))
	beego.Info("TestPost : ", c.GetString("EventAddress"))
	// beego.Info("TestPost : ", c.GetString("EventImg"))
	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
	}
	c.ServeJSON()
}

func (c *TestCon) TestGet() {

	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
	}

	c.ServeJSON()

}
