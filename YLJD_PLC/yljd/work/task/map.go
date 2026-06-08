package task

import (
	"strings"
)

func Get(device_user_data string) (TaskInfo, bool) {
	var taskinfoT TaskInfo
	if value, ok := taskhandler.m.Load(device_user_data); ok {
		if taskinfoT, ok = value.(TaskInfo); ok {
			return taskinfoT, true
		}
	}

	return taskinfoT, false
}

// 设置
func Set(device_user_data string, taskinfo TaskInfo) {
	taskhandler.m.Store(device_user_data, taskinfo)
}

// 获取所有数据
func GetAllDevice() []TaskInfo {
	var taskInfos []TaskInfo
	taskhandler.m.Range(func(key, value interface{}) bool {
		if taskInfo, ok := value.(TaskInfo); ok {
			taskInfos = append(taskInfos, taskInfo)
		}
		return true
	})
	return taskInfos
}

func GetLive(device_user_data string) bool {
	ret := false
	d, ok := Get(device_user_data)
	if ok {
		ret = d.Live
	}
	return ret
}

func GetLiveModbus(device_user_data string, modbusId string) bool {
	ret := false
	d, ok := Get(device_user_data)
	if ok {

		ret = d.Live
		d.m.RLock()
		m, ok2 := d.liveModbusId[(modbusId)]
		d.m.RUnlock()
		if ok2 {
			// logtool.Handler.Info("%s [%v]modbus %d [%v]", device_user_data, ret, modbusId, m)
			// ret = ret && m
			// ret = ret && m.Live
			return m.Live
		}
	}
	return ret
}

func GetLive_userdata_Modbus(device_user_data_add_modbusId string) bool {
	arrys := strings.Split(device_user_data_add_modbusId, "_")
	if len(arrys) < 2 {
		// logtool.Handler.Info("GetLive_userdata_Modbus %s", device_user_data_add_modbusId)
		return false
	}
	var device_user_data string
	var modbusId string
	if len(arrys) == 2 {
		device_user_data = arrys[0]
		modbusId = arrys[1]
	} else {
		new := arrys[:len(arrys)-1]
		device_user_data = strings.Join(new, "_")
		modbusId = arrys[len(arrys)-1]
		// fmt.Printf("%v %s\n", new, strings.Join(new, "_"))
	}

	// fmt.Printf("GetLive_userdata_Modbus %s %d\n", device_user_data, modbusId)

	return GetLiveModbus(device_user_data, (modbusId))
}
