package controllers

import (
	"encoding/json"
	"strings"
	"yldetection/models"

	"github.com/astaxie/beego"
)

// 系统信息
type BoardSysInfo struct {
	beego.Controller
}

// 获取系统信息
func (c *BoardSysInfo) GetBoardSysInfo() {
	c.Data["json"] = map[string]interface{}{
		"code":    models.SUCCSE,
		"message": models.GetBoardSystemInfo(),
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
		if t.Identify == "wan" {
			if t.CmdTpye == "read" {
				u := models.WanInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改ip,mask,gateway
				u := models.WanInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo wan : ", u)
					u.Change(true)
					code = models.SUCCSE
				}
			}

		} else if t.Identify == "mqtt_paras" {
			if t.CmdTpye == "read" {
				u := models.PlatInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改连接平台的参数
				u := models.PlatInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo mqtt_paras : ", u)
					//
					last := models.PlatInfo{}
					last.Read()
					if last.Mqtt_Switch != u.Mqtt_Switch ||
						last.Mqtt_sslUrl != u.Mqtt_sslUrl ||
						last.Mqtt_clientId != u.Mqtt_clientId ||
						last.Mqtt_userName != u.Mqtt_userName ||
						last.Mqtt_passWord != u.Mqtt_passWord {
						last.Mqtt_Switch = u.Mqtt_Switch
						last.Mqtt_sslUrl = u.Mqtt_sslUrl
						last.Mqtt_clientId = u.Mqtt_clientId
						last.Mqtt_userName = u.Mqtt_userName
						last.Mqtt_passWord = u.Mqtt_passWord
						last.Change()
					}
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "gb_paras" {
			if t.CmdTpye == "read" {
				u := models.PlatInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改连接国标平台的参数
				u := models.PlatInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo server : ", u)
					//
					last := models.PlatInfo{}
					last.Read()
					if last.GbSwitch != u.GbSwitch ||
						last.ServerID != u.ServerID ||
						last.Realm != u.Realm ||
						last.ServerIp != u.ServerIp ||
						last.ServerPort != u.ServerPort ||
						last.UserName != u.UserName ||
						last.Password != u.Password ||
						last.Transport != strings.ToUpper(u.Transport) ||
						last.RtpType != strings.ToUpper(u.RtpType) ||
						last.GBID != u.GBID {
						last.GbSwitch = u.GbSwitch
						last.ServerID = u.ServerID
						last.Realm = u.Realm
						last.ServerIp = u.ServerIp
						last.ServerPort = u.ServerPort
						last.UserName = u.UserName
						last.Password = u.Password
						last.Transport = strings.ToUpper(u.Transport)
						last.RtpType = strings.ToUpper(u.RtpType)
						last.GBID = u.GBID
						last.Change()
					}
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "server_paras" {
			if t.CmdTpye == "read" {
				u := models.PlatInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改保存参数和识别摄像头的参数
				u := models.PlatInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo server : ", u)
					last := models.PlatInfo{}
					last.Read()
					if last.Imei != u.Imei ||
						last.MaxSaveSize != u.MaxSaveSize ||
						last.CAMERA != u.CAMERA ||
						last.Url != u.Url ||
						last.Num != u.Num ||
						last.ConnectUrl != u.ConnectUrl {
						last.Imei = u.Imei
						last.MaxSaveSize = u.MaxSaveSize
						last.CAMERA = u.CAMERA
						last.Url = u.Url
						last.Num = u.Num
						last.ConnectUrl = u.ConnectUrl
						last.Change()
					}
					code = models.SUCCSE
				}
			}
		} else if t.Identify == "jpge_paras" {
			if t.CmdTpye == "read" {
				u := models.JpgeInfo{}
				u.Read()
				msg = u
				code = models.SUCCSE
			} else if t.CmdTpye == "edit" {
				//修改保存参数和识别摄像头的参数
				u := models.JpgeInfo{}
				err := json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					beego.Info("SetBoardSysInfo jpge_paras : ", u)
					last := models.JpgeInfo{}
					last.Read()
					if last.File != u.File ||
						last.Maxcache != u.Maxcache ||
						last.MaxMediaCache != u.MaxMediaCache ||
						last.MaxFps != u.MaxFps ||
						last.MaxGpu != u.MaxGpu ||
						last.MaxHandler != u.MaxHandler {
						last.File = u.File
						last.Maxcache = u.Maxcache
						last.MaxMediaCache = u.MaxMediaCache
						last.MaxFps = u.MaxFps
						last.MaxGpu = u.MaxGpu
						last.MaxHandler = u.MaxHandler
						last.Change()
					}
					code = models.SUCCSE
				}
			}
		}
		// else if t.Identify == "lan" {
		// 	if t.CmdTpye == "read" {
		// 		u := models.LanInfo{}
		// 		u.Read()
		// 		msg = u
		// 		code = models.SUCCSE
		// 	} else if t.CmdTpye == "edit" {
		// 		//修改ip,mask,gateway
		// 		u := models.LanInfo{}
		// 		err := json.Unmarshal([]byte(t.Msg), &u)
		// 		if err == nil {
		// 			beego.Info("SetBoardSysInfo lan : ", u)
		// 			u.Change(true)
		// 			code = models.SUCCSE
		// 		}
		// 	}
		// }
	}

	c.Data["json"] = map[string]interface{}{
		"code":    code,
		"message": msg,
	}
	c.ServeJSON()
}
