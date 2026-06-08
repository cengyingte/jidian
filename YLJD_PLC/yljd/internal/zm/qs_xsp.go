package zm

import (
	"yljd/models"
)

func AddxspDB(device_userdata string, node *models.NodeTable) {
	//寄存器地址1000- 1999:
	//1000-1499：控制寄存器
	//1500-1999：状态寄存器

	// 标志显示控制
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1000, device_userdata, "KBXSB_CONTROL", "",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"2":  "20",  //
			"3":  "30",  //
			"4":  "40",  //
			"5":  "50",  //
			"6":  "60",  //
			"8":  "80",  //
			"9":  "90",  //
			"10": "100", //
			"11": "110", //
			"12": "120", //
		})

	// 亮度显示控制
	addRegister_v2(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1001, device_userdata, "KBXSB_CONTROL_BRIGHTNESS", "", models.Register_LIMIT_READ_AND_WRITE)

	// 标志显示状态(对应显示控制)
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1500, device_userdata, "KBXSB_STATUS", "",
		models.Register_LIMIT_READ,
		"status",
		map[string]string{
			"2":  "20",  //
			"3":  "30",  //
			"4":  "40",  //
			"5":  "50",  //
			"6":  "60",  //
			"8":  "80",  //
			"9":  "90",  //
			"10": "100", //
			"11": "110", //
			"12": "120", //
		})

	// 亮度状态(对应亮度控制)
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1501, device_userdata, "KBXSB_BRIGHTNESS_STATUS", "",
		models.Register_LIMIT_READ,
		"brightness",
		map[string]string{})

	// 短错误状态码
	//PIXEL ERR坏点错误，置高为1表示LED坏点大于阈值
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSB_PIXEL_ERROR", "", models.Register_LIMIT_READ,
		0, 1,
		"pixel", map[string]string{})
	//Module Signal ERR模块信号错误，置高为1表示LED模块信号大于阈值
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSB_MODULESIGNAL_ERROR", "", models.Register_LIMIT_READ,
		1, 1,
		"moduleSignal", map[string]string{})
	//Temperature High 温度过高，置高为1表示温度高于高温阈值
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSB_TEMPERATUREHIGH", "", models.Register_LIMIT_READ,
		2, 1,
		"temperatureHigh", map[string]string{})
	//Temperature Low 温度过低，置高为1表示温度低于低温阈值
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSP_TEMPERATURELOW", "", models.Register_LIMIT_READ,
		3, 1,
		"temperatureLow", map[string]string{})
	//Light Sensor ERR光控损坏，置高为1表示光控存在损坏
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSP_LIGHTSENSORERR", "", models.Register_LIMIT_READ,
		4, 1,
		"lightSensor", map[string]string{})
	//Door Open箱体门被打开，置高为1表示箱体门被打开
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSP_DOOROPEN", "", models.Register_LIMIT_READ,
		5, 1,
		"doorOpen", map[string]string{})
	//Display Error显示错误，置高为1表示显示控制寄存器与显示状态寄存器不一致
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1502, device_userdata, "KBXSP_DISPLAYERR", "", models.Register_LIMIT_READ,
		6, 1,
		"displayError", map[string]string{})

	// 计数器0~65535, 每1秒自增
	addRegister_v4_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1503, device_userdata, "KBXSP_COUNTER", "", models.Register_LIMIT_READ, 1000*30,
		"counter", map[string]string{})

	// 设备类型
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1504, device_userdata, "KBXSP_DEVICETYPE", "", models.Register_LIMIT_READ,
		0, 4,
		"deviceType", map[string]string{})

}
