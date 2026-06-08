package modedef

import (
	"fmt"
	"strconv"
	"time"
	"yljd/internal/mplatform"
	"yljd/internal/noqM"
	"yljd/internal/protocol"
	"yljd/models"
	"yljd/pkg/globe"
	"yljd/pkg/logtool"
	"yljd/work/task"
)

type modedef struct {
	node_userdata string
	status        bool
	count         int
	last_upload   time.Time
	// last_upstatus time.Time //最后数据更新的时间
}

func get_post(n *models.NodeTable) *protocol.NodeCon {
	// var deviceCont []string
	deviceCont := make([]string, 0)
	var device_modbus string
	var p protocol.NodeCon
	//组包成平台需要的数据
	p.CmdType = protocol.D_Node_Upload
	p.FormIndex = n.FormIndex
	p.NodeDescription = n.NodeDescription
	p.NodeUserdata = n.NodeUserdata
	p.ClientId = globe.GetImei()
	for i := 0; i < len(n.RegisterTable); i++ {
		reg := &n.RegisterTable[i]
		// logtool.Handler.Info("reg %+v", reg.ModbusId)
		if reg.PlatformUserdata == "" {
			continue
		}
		device_modbus = ""
		// logtool.Handler.Info("reg read %+v", reg.ModbusId)
		device_modbus = fmt.Sprintf("%s_%s", reg.DeviceUserdata, reg.ModbusId)
		if len(deviceCont) == 0 {
			// deviceCont = append(deviceCont, reg.DeviceUserdata)
			deviceCont = append(deviceCont, device_modbus)
			// fmt.Printf("deviceCont : %v\n", deviceCont)
		} else {
			//查询所有的设备
			for k, v := range deviceCont {
				// if v == reg.DeviceUserdata {
				if v == device_modbus {
					break
				}
				if k+1 == len(deviceCont) {
					// deviceCont = append(deviceCont, reg.DeviceUserdata)
					deviceCont = append(deviceCont, device_modbus)
					// fmt.Printf("deviceCont : %v\n", deviceCont)
					break
				}
			}
		}
		//
		// platform, err := models.GetPlatformByUser(reg.PlatformUserdata, false)
		// if err != nil {
		// 	continue
		// }
		platform := mplatform.GetPlatformByUser(reg.PlatformUserdata)
		if platform == nil {
			continue
		}
		// var r protocol.RegCon
		r := protocol.RegCon{
			RegLable: reg.PlatformUserdata,
			// RegCan:         platform.MapOneToOne, //只读的不上报内容
			RegDescription: platform.PlatformDescription,
		}
		if platform.UpStatus != "" {
			r.UpStatus = platform.UpStatus
		} else {
			r.UpStatus = platform.PlatformUserdata
		}
		if reg.RegisterLimit == models.Register_LIMIT_READ {
			r.RegLimit = "读"
		} else if reg.RegisterLimit == models.Register_LIMIT_WRITE {
			r.RegLimit = "写"
			r.RegCan = platform.MapOneToOne
		} else if reg.RegisterLimit == models.Register_LIMIT_READ_AND_WRITE {
			r.RegLimit = "读写"
			r.RegCan = platform.MapOneToOne
		}
		//新增单位和系数
		r.Unit = platform.Unit
		if platform.Factor == 0 {
			r.Factor = 1
		} else {
			r.Factor = platform.Factor
		}
		//add by xqm 22:31:00
		var regValue string = ""
		if reg.DataType == models.RegDataType_FLOAT {
			// r.RegValue = fmt.Sprintf("%.4f", reg.Datafloat32)
			// regValue = fmt.Sprintf("%.4f", reg.Datafloat32)
			regValue = fmt.Sprintf("%.4f", float64(reg.Datafloat32)*r.Factor)
			// logtool.Handler.Info("regValue %v", regValue)
		} else {
			// r.RegValue = strconv.Itoa(reg.DataInt)
			// regValue = strconv.Itoa(reg.DataInt)
			dataInt := (reg.DataInt)
			if platform.Operate == 1 {
				dataInt, _ = strconv.Atoi(fmt.Sprintf("%x", dataInt))
			}
			if r.Factor < 1 {
				//如果小于1,那么必定有小数,取4位小数
				regValue = fmt.Sprintf("%.4f", float64(dataInt)*r.Factor)
			} else {
				regValue = strconv.Itoa(int(float64(dataInt) * r.Factor))
			}
		}
		// platform.MapOneToOne
		var u map[string]string
		err := protocol.DecodeCmd([]byte(platform.MapOneToOne), &u)
		if err == nil {
			if v, ok := u[regValue]; ok {
				regValue = v
			}
		}
		r.RegValue = regValue
		p.RegCons = append(p.RegCons, r)
	}
	p.Live = "off"
	// logtool.Handler.Info("node %s devices %v", n.NodeUserdata, deviceCont)
	for _, v := range deviceCont {
		// if task.GetLive(v) {
		if task.GetLive_userdata_Modbus(v) {
			p.Live = "on"
			break
		}
	}

	return &p
}
func (m *modedef) auto_upload() bool {
	ret := false

	n, err := models.GetNodeByUser(m.node_userdata, true)
	if err != nil {
		logtool.Handler.Warn("%s not found , err %v", m.node_userdata, err)
		return ret
	}
	now_time := time.Now()
	if m.last_upload.Add(time.Second * 60).Before(now_time) {
		ret = true
	} else {
		//循环读取数据库,如果数据有更新
		for i := 0; i < len(n.RegisterTable); i++ {
			reg := &n.RegisterTable[i]
			// if reg.UpdatedAt.Add(time.Second * 10).After(now_time) {
			if reg.UpdatedAt.After(m.last_upload) {
				ret = true
				break
			}
		}
	}

	if ret {
		// logtool.Handler.Info("node %s start", n.NodeUserdata)
		//执行上传
		nodeCon := get_post(&n)
		// logtool.Handler.Info("node %s end", n.NodeUserdata)
		if nodeCon.Live == "on" {
			//需要在线才会上传
			data, err := protocol.EncodeCmd(nodeCon)
			if err == nil {
				noqM.PubMsg(noqM.PLATFORM_SEND, data)
			}
			if !m.status {
				logtool.Handler.Info("node %s status change ,on live %v", n.NodeUserdata, !m.status)
			}
			m.status = true
			m.last_upload = now_time
		} else {

			// //调试临时开启
			// data, err := protocol.EncodeCmd(nodeCon)
			// if err == nil {
			// 	noqM.PubMsg(noqM.PLATFORM_SEND, data)
			// }
			// //调试临时开启
			if m.status {
				logtool.Handler.Info("node %s status change ,lost live %v", n.NodeUserdata, !m.status)
			}
			m.status = false
			ret = false
		}
	}

	return ret
}

func (m *modedef) taskStatusLive() bool {
	m.count++
	if m.count%30 != 0 {
		return false
	}

	// n, err := models.GetNodeByUser(m.node_userdata, true)
	n, err := models.GetNodeByUser(m.node_userdata, false)
	if err != nil {
		logtool.Handler.Warn("%s not found , err %v", m.node_userdata, err)
		return false
	}

	var p protocol.NodeCon
	//组包成平台需要的数据
	p.CmdType = protocol.D_Node_Heart
	p.FormIndex = n.FormIndex
	p.NodeDescription = n.NodeDescription
	p.NodeUserdata = n.NodeUserdata
	p.ClientId = globe.GetImei()
	// p.Live = "off"
	// if task.GetLive(node_userdata) {
	// 	p.Live = "on"
	// }
	if m.status {
		p.Live = "on"
		// logtool.Handler.Info("taskStatusLive heart: %+v", p)
	} else {
		p.Live = "off"
		// logtool.Handler.Info("taskStatusLive lost: %+v", p)
	}
	// p.Live = "on"
	data, err := protocol.EncodeCmd(p)
	if err == nil {
		noqM.PubMsg(noqM.PLATFORM_SEND, data)
	}
	return true
}

// func firstupload(node_userdata string) bool {
// 	n, err := models.GetNodeByUser(node_userdata, true)
// 	if err != nil {
// 		logtool.Handler.Warn("%s not found , err %v", node_userdata, err)
// 		return false
// 	}
// 	if !n.Enable {
// 		return false
// 	}
// 	nodeCon := get_post(&n)
// 	data, err := protocol.EncodeCmd(nodeCon)
// 	if err == nil {
// 		noqM.PubMsg(noqM.PLATFORM_SEND, data)
// 	}
// 	return true
// }

// func (m *modedef) upload_detection() bool {
// 	ret := false
// 	now_time := time.Now()
// 	if m.last_upload.Add(time.Second * 60).Before(now_time) {
// 		ret = true
// 	} else {
// 		reg, err := models.GetRegisterLastUpdatedByNodeUser(m.node_userdata)
// 		if err == nil {
// 			if reg.UpdatedAt.After(m.last_upload) {
// 				ret = true
// 				// logtool.Handler.Info("node %s change upload_detection", m.node_userdata)
// 			}
// 		}
// 	}

// 	return ret
// }

func Task(node_userdata string) {
	var m modedef
	m.node_userdata = node_userdata
	m.status = false
	m.count = -1
	m.last_upload = time.Now().Add(-time.Second * 30)
	time.Sleep(time.Second * 5)

	for {

		m.taskStatusLive()
		time.Sleep(time.Second * 2)
		// if m.upload_detection() {
		m.auto_upload()
		// }
		// m.auto_upload()

		// auto_upload(node_userdata, &last_upload, &status)

	}
}
