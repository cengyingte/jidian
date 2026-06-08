package controllers

import (
	"strconv"
	"yldetection/work/pushFlow"

	"github.com/astaxie/beego"
)

//flv的地址
//http://192.168.179.25:18880/live?port=1935&app=live&stream=stream
//http://%s:8080/live/stream%d.flv

type CameraFlvCon struct {
	beego.Controller
}

func (c *CameraFlvCon) PostCameraFlvCon() {

	flvID := c.GetString("flvID")
	//fmt.Println("PostCameraFlvCon:", flvID)
	userId, err := strconv.Atoi(flvID)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"code": 503,
			"msg":  "",
		}
		c.ServeJSON()
		return
	}
	var req pushFlow.ControlPub
	req.UserID = uint(userId)
	req.Status = pushFlow.Start

	rsp := pushFlow.ReqFlvPushFlow(req)
	c.Data["json"] = map[string]interface{}{
		"code": 200,
		"msg":  rsp,
	}

	c.ServeJSON()

}
