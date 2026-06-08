package controllers

import (
	"encoding/json"
	"yljd/models"

	"github.com/astaxie/beego"
)

// 系统信息
type BoardSysInfo struct {
	beego.Controller
}

// 获取系统信息
func (c *BoardSysInfo) GetBoardSysInfo() {
	c.Data["json"] = map[string]interface{}{
		"code": models.SUCCSE,
		//"message": models.GetBoardSystemInfo(),
	}
	c.ServeJSON()
}

// 设置系统信息
func (c *BoardSysInfo) SetBoardSysInfo() {
	var msg interface{}
	code := models.ERROR
	tableForm := c.GetString("tableForm")
	t, err := ResolutionTableForm(tableForm)
	if err == nil {
		if t.Identify == "lan" {
			if t.CmdTpye == "read" {
				u := models.LanInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改ip,mask,gateway
				u := models.LanInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo lan : ", u)
					u.Change()
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "device" {
			if t.CmdTpye == "read" {
				u := models.DeviceInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				u := models.DeviceInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo DeviceInfo : ", u)
					u.Change(false)
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "platform" {
			if t.CmdTpye == "read" {
				u := models.PlatfromInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				u := models.PlatfromInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo PlatfromInfo : ", u)
					u.Change()
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "whbs" {
			if t.CmdTpye == "read_cons" {

				// var selfs []protocol.Selfdevicecon
				// deviceCons := app.GetAllDeviceCons()
				// for i := 0; i < len(deviceCons); i++ {
				// 	self := protocol.Selfdevicecon{
				// 		Index:     i,
				// 		DeviceCon: deviceCons[i],
				// 	}
				// 	selfs = append(selfs, self)
				// }
				// msg = selfs
				// msg = app.GetAllDeviceCons()
				// msg = manage.GetAllDevice()
				// fmt.Println("GetAllDeviceCons : ", msg)
				code = models.SUCCSE
			} else if t.CmdTpye == "write_cons" {
				//模拟控制指令
				// if usermock.MockUnmarshal([]byte(t.Msg)) {
				// 	code = models.SUCCSE
				// }
			}
		}
	}

	c.Data["json"] = map[string]interface{}{
		"code":    code,
		"message": msg,
	}
	c.ServeJSON()
}
