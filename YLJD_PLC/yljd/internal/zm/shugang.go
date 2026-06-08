package zm

import (
	"yljd/models"
)

// 疏港指示灯
func AddzsdDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "ZSD_CONTROL", "HR", models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"18": "fb", //封闭
			"10": "fx", //反向
			"17": "tx", //通行
			"20": "zx", //转向
			"34": "bz", //被转
		})
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "ZSD_FEEDBACK", "HR", models.Register_LIMIT_READ,
		"status",
		map[string]string{
			"18": "fb",  //封闭
			"10": "fx",  //反向
			"17": "tx",  //通行
			"20": "zx",  //转向
			"34": "bz",  //被转
			"0":  "err", //错误
		})
}

// 疏港信号灯
func AddxhdDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "XHD_CONTROL", "HR", models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"1": "R", //
			"2": "Y", //
			"4": "G", //
			"8": "T", //
		})
	// addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "XHD_FEEDBACK", "HR", models.Register_LIMIT_READ,
	// 	"status",
	// 	map[string]string{
	// 		"0": "E", //
	// 		"1": "R", //
	// 		"2": "Y", //
	// 		"4": "G", //
	// 		"8": "T", //
	// 	})
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "XHD_FEEDBACK", "HR", models.Register_LIMIT_READ,
		5*1000,
		"status",
		map[string]string{
			"0": "E", //
			"1": "R", //
			"2": "Y", //
			"4": "G", //
			"8": "T", //
		}, "", 0)
}

// 疏港照明
func AddzmDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "ZM_CONTROL", "HR",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "ZM_FEEDBACK_ATUO", "HR", models.Register_LIMIT_READ,
		0, 1,
		"auto", map[string]string{})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "ZM_FEEDBACK_STATUS", "HR", models.Register_LIMIT_READ,
		1, 1,
		"status", map[string]string{})
}

// 疏港卷帘门
func AddctmDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "CTM_CONTROL", "HR",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"1": "open",  // 1:卷帘门上升
			"2": "close", // 2:卷帘门下降
			"4": "stop",  // 4:卷帘门停止
		})
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "CTM_FEEDBACK", "HR",
		models.Register_LIMIT_READ,
		"status",
		map[string]string{
			"0": "halfOpen", // 2:半开
			"2": "close",    // 0:关闭
			"1": "open",     // 1:全开
		})
}

// 疏港covi
func AddcoviDB(device_userdata string, node *models.NodeTable) {

	//co 一氧化碳 浓度
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "COVI_CO", "DM",
		models.Register_LIMIT_READ,
		"co",
		map[string]string{},
		"ppm", //单位ppm
		1)
	//能见度 vi
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "COVI_VI", "DM",
		models.Register_LIMIT_READ,
		// "vi",
		"visibility",
		map[string]string{},
		"m", //单位km
		1)
	//CO断线/限位
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+2, device_userdata, "COVI_CO_UNLIVE", "DM",
		models.Register_LIMIT_READ,
		"co_unlive",
		map[string]string{},
		"",
		0)
	// VI断线/限位
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+3, device_userdata, "COVI_VI_UNLIVE", "DM",
		models.Register_LIMIT_READ,
		"vi_unlive",
		map[string]string{},
		"",
		0)
}

// 疏港ws风速风向
func AddwsDB(device_userdata string, node *models.NodeTable) {
	//风速
	// addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "WS_WINDSPEED", "DM",
	// 	models.Register_LIMIT_READ,
	// 	"windSpeed",
	// 	map[string]string{},
	// 	"m/s",
	// 	1)
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "WS_WINDSPEED", "DM",
		models.Register_LIMIT_READ, 1000*30,
		"windSpeed", map[string]string{},
		"m/s",
		0)

	//风向
	// addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "WS_WIND", "DM",
	// 	models.Register_LIMIT_READ,
	// 	"wind",
	// 	map[string]string{})
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "WS_WIND", "DM",
		models.Register_LIMIT_READ, 1000*30,
		"wind",
		map[string]string{}, "", 0)

	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+2, device_userdata, "WS_UNLIVE", "DM",
		models.Register_LIMIT_READ,
		"unlive",
		map[string]string{})

	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+3, device_userdata, "WS_REVERSE", "DM",
		models.Register_LIMIT_READ,
		"reverse",
		map[string]string{})
}

// 疏港洞外光强
func Addloli_lo_sDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId, device_userdata, "LOLI_LO", "DM",
		models.Register_LIMIT_READ,
		"value",
		map[string]string{},
	)

	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+2, device_userdata, "LOLI_LO_UNLIVE", "DM",
		models.Register_LIMIT_READ,
		"unlive",
		map[string]string{})

}

// 疏港洞内光强
func Addloli_li_sDB(device_userdata string, node *models.NodeTable) {

	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+1, device_userdata, "LOLI_LI", "DM",
		models.Register_LIMIT_READ,
		"value",
		map[string]string{})

	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, node.CommId+3, device_userdata, "LOLI_LI_UNLIVE", "DM",
		models.Register_LIMIT_READ,
		"unlive",
		map[string]string{})
}

// 疏港风机
func Add_FJcontrol(device_userdata string, node *models.NodeTable) {
	//控制
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId, device_userdata, "FJ_CONTROL", "HR", models.Register_LIMIT_READ_AND_WRITE,
		// 0, 2,
		0, 3,
		"",
		map[string]string{
			"0": "0", //停止0
			// "2": "2", //反转2
			// "1": "1", //正转1
			"1": "2", //反转2
			"2": "1", //正转1
		},
	)
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "FJ_FEEDBACK_AUTO", "HR", models.Register_LIMIT_READ,
		0, 1,
		"auto",
		map[string]string{})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "FJ_FEEDBACK_DIRECTION", "HR", models.Register_LIMIT_READ,
		1, 2,
		"status",
		map[string]string{
			// "0": "0", //停止0
			// "2": "2", //反转2
			// "1": "1", //正转1
			"1": "0", //停止0
			"2": "2", //反转2
			"4": "1", //正转1
		})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "FJ_FEEDBACK_FAULT", "HR", models.Register_LIMIT_READ,
		3, 1,
		"fault",
		map[string]string{})

	//FJ_FEEDBACK_RUNTIME
}

// 风阀设备
func Add_FFcontrol(device_userdata string, node *models.NodeTable) {
	// 控制
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId, device_userdata, "FF_CONTROL_OPEN", "HR", models.Register_LIMIT_READ_AND_WRITE,
		0, 1,
		"",
		// 打开风阀 1：打开
		map[string]string{})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId, device_userdata, "FF_CONTROL_CLOSE", "HR", models.Register_LIMIT_READ_AND_WRITE,
		1, 1,
		"",
		// 关闭风阀  1：关闭
		map[string]string{})
	// 反馈
	// 运行状态
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "FF_FEEDBACK_STATUS", "HR", models.Register_LIMIT_READ,
		0, 2,
		"status",
		map[string]string{
			"1": "2", // 1打开
			"2": "1", // 2关闭
		})
	// 故障信号
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "FF_FEEDBACK_FAULT", "HR", models.Register_LIMIT_READ,
		2, 1,
		"fault",
		map[string]string{})
}

// 疏港轴流的风阀
func Add_Axielfj_ff(device_userdata string, node *models.NodeTable) {
	// 风阀开关
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_FEEDBACK_VALVE", "HR", models.Register_LIMIT_READ,
		1, 2,
		"status",
		map[string]string{
			"1": "2", // 1打开
			"2": "1", // 2关闭
		})
}

// 疏港轴流
func Add_Axielfj(device_userdata string, node *models.NodeTable) {
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId, device_userdata, "AXIEL_FJ_CONTROL", "HR", models.Register_LIMIT_READ_AND_WRITE,
		0, 1,
		"",
		map[string]string{
			"0": "0", //停止0
			"1": "1", //运行1
		})
	// 反馈
	// 自动信号
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_FEEDBACK_AUTO", "HR", models.Register_LIMIT_READ,
		0, 1,
		"auto",
		map[string]string{})
	// 风阀开关
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_FEEDBACK_VALVE", "HR", models.Register_LIMIT_READ,
		1, 2,
		"valve",
		map[string]string{
			"1": "2", // 1打开
			"2": "1", // 2关闭
		})
	// 运行状态
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_FEEDBACK_STATUS", "HR", models.Register_LIMIT_READ,
		3, 1,
		"status",
		map[string]string{
			"0": "0", // 停止0
			"1": "1", // 运行1
		})
	// 故障信号
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_FEEDBACK_FAULT", "HR", models.Register_LIMIT_READ,
		4, 1,
		"fault",
		map[string]string{})
	// 传感器报警 0:正常 1:报警
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_VIBRATION_ALARM", "HR", models.Register_LIMIT_READ,
		5, 1,
		"vibration_alarm",
		map[string]string{})
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, node.CommId+1, device_userdata, "AXIEL_FJ_TEMPERATURE_ALARM", "HR", models.Register_LIMIT_READ,
		6, 1,
		"temperature_alarm",
		map[string]string{})
}
