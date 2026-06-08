package controllers

import (
	"encoding/json"
	"strconv"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/internal/zm"
	"yljd/models"
	"yljd/work/task"

	"github.com/astaxie/beego"
)

// 设备的接口
type DeviceCon struct {
	beego.Controller
}

func (c *DeviceCon) DevicePost() {
	var msg interface{}
	code := models.ERROR
	tableForm := c.GetString("tableForm")
	beego.Info("DevicePost : ", tableForm)
	upflag := false
	t, err := ResolutionTableForm(tableForm)
	if err == nil {
		if t.Identify == "db" {
			if t.CmdTpye == "readall" {
				//获取db里面的数据,大类
				devices, _ := models.GetAllDevice(false)
				var deviceTable_ts []models.DeviceTable_t
				for i := 0; i < len(devices); i++ {
					deviceTable_ts = append(deviceTable_ts, models.DeviceTable_t{
						Live:        task.GetLive(devices[i].DeviceUserdata),
						DeviceTable: devices[i],
					})
				}
				nodes, _ := models.GetAllNode(false)
				var node_ts []models.NodeTable_t
				for i := 0; i < len(nodes); i++ {
					node_ts = append(node_ts, models.NodeTable_t{
						Live:      task.GetLiveModbus(nodes[i].FormDevice, nodes[i].ModbusId),
						NodeTable: nodes[i],
					})
				}
				regs, _ := models.GetRegisterByNodeUserAll("")
				platforms, _ := models.GetAllPlatform(false)
				msg = map[string]interface{}{
					// "devices":   devices,
					"devices": deviceTable_ts,
					// "nodes":     nodes,
					"nodes":     node_ts,
					"registers": regs,
					"platforms": platforms,
				}
				code = models.SUCCSE
			} else if t.CmdTpye == "readreg_by_node" {
				node_userdata := t.Msg
				regs, _ := models.GetRegisterByNodeUserAll(node_userdata)
				msg = regs
				code = models.SUCCSE
			} else if t.CmdTpye == "readreg_by_platform" {
				// plat_userdata := t.Msg
				// plats, _ := models.GetPlatformByUser(plat_userdata, true)
				// msg = plats
				// code = models.SUCCSE
			}
		} else if t.Identify == "control" {
			//控制某个寄存器
			u := protocol.ControlInfo_t{}
			err := json.Unmarshal([]byte(t.Msg), &u)
			if err == nil {
				if t.CmdTpye == "" {
					//未指定对应的设备,需要去查数据库
					reg, err := models.GetRegisterByUser(u.RegUserdata)
					if err == nil {
						noqM.PubMsgStr(
							reg.DeviceUserdata,
							protocol.ControlInfos_t{
								Count:        1,
								ControlInfos: []protocol.ControlInfo_t{u},
							})
					}
				} else {
					noqM.PubMsgStr(
						t.CmdTpye,
						protocol.ControlInfos_t{
							Count:        1,
							ControlInfos: []protocol.ControlInfo_t{u},
						})
					beego.Info("CmdTpye : ", t.CmdTpye)
					beego.Info("control : ", u)
				}
			}
			code = models.SUCCSE
		} else if t.Identify == "device" {
			var temp_deviceUserdata string
			//修改某个参数
			if t.CmdTpye == "add" {
				var u models.DeviceTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					_, err = u.Create()
					if err == nil {
						code = models.SUCCSE
					}
				}
			} else if t.CmdTpye == "del" {
				id, _ := strconv.Atoi(t.Msg)
				d, err := models.GetDeviceByID(uint(id), false)
				if err == nil {
					temp_deviceUserdata = d.DeviceUserdata
					d.Delete()
					//删除所有所属寄存器信息
					nregs, nregslen := models.GetRegisterByDeviceUserAll(temp_deviceUserdata)
					for i := 0; i < int(nregslen); i++ {
						_, err = nregs[i].Delete()
					}
					beego.Info("GetRegisterByDeviceUserAll nregslen : ", nregslen)
					code = models.SUCCSE
				}
			} else if t.CmdTpye == "edit" {
				var u models.DeviceTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					dt, err := models.GetDeviceByID(u.ID, false)
					if err == nil {
						temp_deviceUserdata = dt.DeviceUserdata

						paras := make(map[string]interface{})
						if dt.Enable != u.Enable {
							paras["enable"] = u.Enable
						}
						if dt.SitesIp != u.SitesIp {
							paras["sites_ip"] = u.SitesIp
						}
						if dt.SitesPort != u.SitesPort {
							paras["sites_port"] = u.SitesPort
						}
						if dt.DeviceDescription != u.DeviceDescription {
							paras["device_description"] = u.DeviceDescription
						}
						if dt.DeviceUserdata != u.DeviceUserdata {
							paras["device_userdata"] = u.DeviceUserdata
							//子键也需要更新
							upflag = true
						}
						if dt.DeviceType != u.DeviceType {
							paras["device_type"] = u.DeviceType
						}
						if dt.Uart != u.Uart {
							paras["uart"] = u.Uart
						}
						if dt.Baud != u.Baud {
							paras["baud"] = u.Baud
						}
						if dt.MaxCache != u.MaxCache {
							paras["max_cache"] = u.MaxCache
						}
						if dt.Timeout != u.Timeout {
							paras["timeout"] = u.Timeout
						}
						err = dt.UpDeviceParas(paras)
						if err == nil {
							code = models.SUCCSE

							if upflag {
								//当设备所属id修改之后，需要生效到子健
								nregs, nregslen := models.GetRegisterByDeviceUserAll(temp_deviceUserdata)
								for i := 0; i < int(nregslen); i++ {
									err = nregs[i].UpRegisterPara("device_userdata", u.DeviceUserdata)
								}
								beego.Info("GetRegisterByDeviceUserAll nregslen : ", nregslen)
							}
						}
					}
				}
			}
		} else if t.Identify == "platform" {
			var temp_PlatformUserdata string
			//修改某个参数
			if t.CmdTpye == "add" {
				var u models.PlatformTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					_, err = u.Create()
					if err == nil {
						code = models.SUCCSE
					}
				}
			} else if t.CmdTpye == "del" {
				id, _ := strconv.Atoi(t.Msg)
				p, err := models.GetPlatformByID(uint(id), false)
				if err == nil {
					p.Delete()
					code = models.SUCCSE
				}
			} else if t.CmdTpye == "edit" {
				var u models.PlatformTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					pt, err := models.GetPlatformByID(u.ID, false)
					if err == nil {
						temp_PlatformUserdata = pt.PlatformUserdata

						paras := make(map[string]interface{})
						if pt.PlatformDescription != u.PlatformDescription {
							paras["platform_description"] = u.PlatformDescription
						}
						if pt.PlatformUserdata != u.PlatformUserdata {
							paras["platform_userdata"] = u.PlatformUserdata
							//子键也需要更新
							upflag = true
						}
						if pt.MapOneToOne != u.MapOneToOne {
							var m_one map[string]string
							err = protocol.DecodeCmd([]byte(u.MapOneToOne), &m_one)
							if err == nil {
								paras["map_one_to_one"] = u.MapOneToOne
							}
							//paras["map_one_to_one"] = u.MapOneToOne
						}
						if pt.FormIndex != u.FormIndex {
							paras["form_index"] = u.FormIndex
						}
						if pt.UpStatus != u.UpStatus {
							paras["up_status"] = u.UpStatus
						}
						err = pt.UpPlatformParas(paras)
						if err == nil {
							code = models.SUCCSE

							if upflag {
								//当设备所属id修改之后，需要生效到子健
								nregs, nregslen := models.GetRegisterByPlatformUserdataAll(temp_PlatformUserdata)
								for i := 0; i < int(nregslen); i++ {
									err = nregs[i].UpRegisterPara("device_userdata", u.PlatformUserdata)
								}
								beego.Info("GetRegisterByDeviceUserAll nregslen : ", nregslen)
							}
						}
					}
				}
			}
		} else if t.Identify == "node" {
			var temp_nodeUserdata string
			//修改某个参数
			if t.CmdTpye == "add" {
				var u models.NodeTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					// _, err = u.Create()
					// if err == nil {
					// 	code = models.SUCCSE
					// 	//去执行中间层添加
					// 	zm.AddNodeDection(&u)
					// }
					code = models.SUCCSE
					zm.AddNodeDection(&u)
				}
			} else if t.CmdTpye == "del" {
				id, _ := strconv.Atoi(t.Msg)
				n, err := models.GetNodeByID(uint(id), false)
				if err == nil {
					temp_nodeUserdata = n.NodeUserdata
					n.Delete()
					//删除所有所属寄存器信息
					nregs, nregslen := models.GetRegisterByNodeUserAll(temp_nodeUserdata)
					for i := 0; i < int(nregslen); i++ {
						_, err = nregs[i].Delete()
						// beego.Info("up err : ", err)
					}
					beego.Info("GetRegisterByNodeUserAll nregslen : ", nregslen)
					code = models.SUCCSE
				}
			} else if t.CmdTpye == "edit" {
				var u models.NodeTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					pt, err := models.GetNodeByID(u.ID, false)
					if err == nil {
						paras := make(map[string]interface{})
						if pt.Enable != u.Enable {
							paras["enable"] = u.Enable
						}
						if pt.NodeDescription != u.NodeDescription {
							paras["node_description"] = u.NodeDescription
						}
						if pt.NodeUserdata != u.NodeUserdata {
							paras["node_userdata"] = u.NodeUserdata
							temp_nodeUserdata = pt.NodeUserdata
							//子键也需要更新
							upflag = true
						}
						if pt.ModbusId != u.ModbusId {
							paras["modbus_id"] = u.ModbusId
							temp_nodeUserdata = pt.NodeUserdata
							//子键也需要更新
							upflag = true
						}
						if pt.FormIndex != u.FormIndex {
							paras["form_index"] = u.FormIndex
						}
						if pt.FormDevice != u.FormDevice {
							paras["form_device"] = u.FormDevice
						}
						if pt.ChannelNumber != u.ChannelNumber {
							paras["channel_number"] = u.ChannelNumber
						}
						err = pt.UpNodeParas(paras)
						if err == nil {
							code = models.SUCCSE

							if upflag {
								//当平台ID修改之后，需要生效到子健
								nregs, nregslen := models.GetRegisterByNodeUserAll(temp_nodeUserdata)
								for i := 0; i < int(nregslen); i++ {
									// err = nregs[i].UpRegisterPara("node_userdata", u.NodeUserdata)
									err = nregs[i].UpRegisterParas(map[string]interface{}{
										"node_userdata": u.NodeUserdata,
										"modbus_id":     u.ModbusId,
									})
									// beego.Info("up err : ", err)
								}
								beego.Info("GetRegisterByNodeUserAll nregslen : ", nregslen)
							}
						}
					}
				}
			} else if t.CmdTpye == "getlists" {
				//获取允许的列表
				msg = map[string]interface{}{
					"Photometer":       "百城-照度仪",
					"lightingCircuits": "百城-LCD多功能电表",
					"qs300Circuits":    "芦澳-QS300多功能电表",
					"humiture":         "芦澳-温湿度变送器",
					"fireAlarm":        "芦澳-火灾报警器",
					"ethModbusI32":     "芦澳-多回路监控单元",
					"upsBattery":       "东孚-蓄电池在线检测装置",
					"gd_qt":            "工地-气体",
					"bc_dd":            "百城-单灯",
					"zsd":              "芦澳-指示灯",
					"xhd":              "芦澳-信号灯",
					"KBXSB":            "芦澳-限速板",
					"zm":               "芦澳-照明",
					"ctm":              "芦澳-卷帘门",
					"covi":             "芦澳-covi",
					"ws":               "芦澳-风向风速",
					"loli_lo":          "芦澳-光强检测器-洞外",
					"loli_li":          "芦澳-光强检测器-洞内",
					"fj":               "芦澳-风机",
					"fj_ruihuaying":    "芦澳-风机-瑞华赢",
					// "":                 "未定义",
				}
				code = models.SUCCSE
			}
		} else if t.Identify == "reg" {
			//修改某个参数
			if t.CmdTpye == "add" {
				var u models.RegisterTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					_, err = u.Create()
					if err == nil {
						code = models.SUCCSE
					}
				}
			} else if t.CmdTpye == "del" {
				id, _ := strconv.Atoi(t.Msg)
				r, err := models.GetRegisterById(uint(id))
				if err == nil {
					r.Delete()
					code = models.SUCCSE
				}
			} else if t.CmdTpye == "edit" {
				var u models.RegisterTable
				err = json.Unmarshal([]byte(t.Msg), &u)
				if err == nil {
					pt, err := models.GetRegisterById(u.ID)
					if err == nil {
						paras := make(map[string]interface{})
						if pt.Enable != u.Enable {
							paras["enable"] = u.Enable
						}
						if pt.RegisterDescription != u.RegisterDescription {
							paras["register_description"] = u.RegisterDescription
						}
						if pt.RegisterUserdata != u.RegisterUserdata {
							paras["register_userdata"] = u.RegisterUserdata
						}
						if pt.RegisterType != u.RegisterType {
							paras["register_type"] = u.RegisterType
						}
						if pt.MaxRawValue != u.MaxRawValue {
							paras["max_rawValue"] = u.MaxRawValue
						}
						if pt.MinRawValue != u.MinRawValue {
							paras["min_rawValue"] = u.MinRawValue
						}
						if pt.MaxValue != u.MaxValue {
							paras["max_value"] = u.MaxValue
						}
						if pt.MinValue != u.MinValue {
							paras["min_value"] = u.MinValue
						}
						if pt.RegName != u.RegName {
							paras["reg_name"] = u.RegName
						}
						if pt.RegType != u.RegType {
							paras["reg_type"] = u.RegType
						}
						if pt.DataType != u.DataType {
							paras["data_type"] = u.DataType
						}
						if pt.RegisterIndex != u.RegisterIndex {
							paras["register_index"] = u.RegisterIndex
						}
						if pt.RegisterNum != u.RegisterNum {
							paras["register_num"] = u.RegisterNum
						}
						if pt.RegisterBit != u.RegisterBit {
							paras["register_bit"] = u.RegisterBit
						}
						if pt.RegisterBitNum != u.RegisterBitNum {
							paras["register_bit_num"] = u.RegisterBitNum
						}
						if pt.RegisterLimit != u.RegisterLimit {
							paras["register_limit"] = u.RegisterLimit
						}
						if pt.DeviceUserdata != u.DeviceUserdata {
							paras["device_userdata"] = u.DeviceUserdata
						}
						if pt.NodeUserdata != u.NodeUserdata {
							paras["node_userdata"] = u.NodeUserdata
						}
						if pt.PlatformUserdata != u.PlatformUserdata {
							paras["platform_userdata"] = u.PlatformUserdata
						}
						if pt.Negation != u.Negation {
							paras["negation"] = u.Negation
						}
						if pt.ModbusId != u.ModbusId {
							paras["modbus_id"] = u.ModbusId
						}
						err = pt.UpRegisterParas(paras)
						if err == nil {
							code = models.SUCCSE
						}
					}
				}
			}
		}
	}

	c.Data["json"] = map[string]interface{}{
		"code":    code,
		"message": msg,
	}
	c.ServeJSON()
}

func (c *DeviceCon) DeviceGet() {

	c.Data["json"] = map[string]interface{}{
		"message": task.GetAllDevice(),
		// "nodes":   task.GetAllDevice(),
		"code": models.SUCCSE,
	}

	c.ServeJSON()

}
