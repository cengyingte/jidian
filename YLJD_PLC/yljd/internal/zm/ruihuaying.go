package zm

import (
	"strconv"
	"strings"
	"yljd/models"
)

// 瑞华赢风机
func Add_FJcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	//7_113_200.00_200 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 4 {
		return
	}
	arry_1, _ := strconv.Atoi(arrys[0]) // 7
	//控制
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_1, device_userdata, "FJ_CONTROL", "DM", models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"0": "0", //停止0
			"2": "2", //反转2
			"1": "1", //正转1
		},
	)
	arry_2, _ := strconv.Atoi(arrys[1]) // 113
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "FJ_FEEDBACK_DIRECTION", "WR", models.Register_LIMIT_READ,
		"status",
		map[string]string{
			"0": "0", //停止0
			"2": "2", //反转2
			"1": "1", //正转1
		},
	)
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "FJ_FEEDBACK_FAULT", "WR", models.Register_LIMIT_READ,
		"fault",
		map[string]string{
			"0": "0", //正常
			"2": "0", //正常
			"1": "0", //正常
			"3": "1", //故障
		},
	)
	arrys_2 := strings.Split(arrys[2], ".")
	arry_3, _ := strconv.Atoi(arrys_2[0])     // 200
	arry_3_bit, _ := strconv.Atoi(arrys_2[1]) // 0
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_3, device_userdata, "FJ_FEEDBACK_AUTO", "WR", models.Register_LIMIT_READ,
		arry_3_bit, 1,
		"auto",
		map[string]string{})

	//FJ_FEEDBACK_RUNTIME
	// 累次运行时长 DM
	arry_4, _ := strconv.Atoi(arrys[3]) // 200
	addRegister_v2_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, arry_4, device_userdata, "FJ_TOTAL_RunningTime", "DM", models.Register_LIMIT_READ,
		"totalRunningTime",
		map[string]string{})
	// 单次运行时长 DM
	addRegister_v2_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, arry_4+2, device_userdata, "FJ_SINGLE_RunningTime", "DM", models.Register_LIMIT_READ,
		"singleRunningTime",
		map[string]string{})

}

// 瑞华赢轴流风机
func Add_Axiel_FJcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	//1.00_101_200.00_41.00.4_208 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 5 {
		return
	}
	arry_temp := strings.Split(arrys[0], ".")
	arry_1, _ := strconv.Atoi(arry_temp[0])     // 1
	arry_1_bit, _ := strconv.Atoi(arry_temp[1]) // 0
	//控制 DM 修改为IODisc
	// addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_1, device_userdata, "AXIEL_FJ_CONTROL", "DM", models.Register_LIMIT_READ_AND_WRITE,
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "AXIEL_FJ_CONTROL", "DM", models.Register_LIMIT_READ_AND_WRITE,
		arry_1_bit, 1,
		"",
		map[string]string{
			"0": "0", //停止0
			"2": "2", //反转2
			"1": "1", //正转1
		},
	)
	arry_2, _ := strconv.Atoi(arrys[1]) // 101
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "AXIEL_FJ_FEEDBACK_DIRECTION", "WR", models.Register_LIMIT_READ,
		"status",
		map[string]string{
			"0": "0", //停止0
			"2": "2", //反转2
			"1": "1", //正转1
		},
	)
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "AXIEL_FJ_FEEDBACK_FAULT", "WR", models.Register_LIMIT_READ,
		"fault",
		map[string]string{
			"0": "0", //正常
			"2": "0", //正常
			"1": "0", //正常
			"3": "1", //故障
		},
	)
	arrys_2 := strings.Split(arrys[2], ".")
	arry_3, _ := strconv.Atoi(arrys_2[0])     // 200
	arry_3_bit, _ := strconv.Atoi(arrys_2[1]) // 0
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_3, device_userdata, "AXIEL_FJ_FEEDBACK_AUTO", "WR", models.Register_LIMIT_READ,
		arry_3_bit, 1,
		"auto",
		map[string]string{})

	//FJ_FEEDBACK_RUNTIME
	arrys_4 := strings.Split(arrys[3], ".")
	arry_4, _ := strconv.Atoi(arrys_4[0])     // 41
	arry_4_bit, _ := strconv.Atoi(arrys_4[1]) // 0
	arry_4_num, _ := strconv.Atoi(arrys_4[2]) // 4
	if arry_4_num > 1 {
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_4, device_userdata, "FF_CONTROL_STATUS", "WR",
			models.Register_LIMIT_READ_AND_WRITE,
			arry_4_bit, 2,
			"status",
			map[string]string{
				"1": "2", //读到1是关
				"2": "1", //读到2是开
			})
	}
	if arry_4_num > 2 {
		// 风阀故障反馈	WR
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_4, device_userdata, "FF_FEEDBACK_FAULT", "WR",
			models.Register_LIMIT_READ,
			arry_4_bit+2, 1,
			"fault",
			map[string]string{})
	}
	if arry_4_num > 3 {
		// 风阀自动反馈 WR
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_4, device_userdata, "FF_FEEDBACK_AUTO", "WR",
			models.Register_LIMIT_READ,
			arry_4_bit+3, 1,
			"auto",
			map[string]string{})
	}
	// Axiel_FJ_FEEDBACK_RUNTIME
	// 累次运行时长 DM
	arry_5, _ := strconv.Atoi(arrys[3]) // 208
	addRegister_v2_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, arry_5, device_userdata, "AXIEL_FJ_TOTAL_RunningTime", "DM", models.Register_LIMIT_READ,
		"totalRunningTime",
		map[string]string{})
	// 单次运行时长 DM
	addRegister_v2_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, arry_5+2, device_userdata, "AXIEL_FJ_SINGLE_RunningTime", "DM", models.Register_LIMIT_READ,
		"singleRunningTime",
		map[string]string{})
}

// 瑞华赢照明
func Add_ZMcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	//1.01_5_30.00_30.01 : channelNumber
	channalNumber := node.ChannelNumber
	arrys := strings.Split(channalNumber, "_")
	if len(arrys) < 4 {
		return
	}
	arry_temp := strings.Split(arrys[0], ".")
	arry_1, _ := strconv.Atoi(arry_temp[0])     // 1
	arry_1_bit, _ := strconv.Atoi(arry_temp[1]) // 0
	// 控制 HR
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "ZM_CONTROL", "HR",
		models.Register_LIMIT_READ_AND_WRITE,
		arry_1_bit, 1,
		"",
		map[string]string{})
	arry_2, _ := strconv.Atoi(arrys[1]) // 5
	// 照明时控 HR
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "ZM_TIME_CONTROL", "HR",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{})
	// 自动/手动 WR
	arry_temp2 := strings.Split(arrys[2], ".")
	arry_3, _ := strconv.Atoi(arry_temp2[0])     // 30
	arry_3_bit, _ := strconv.Atoi(arry_temp2[1]) // 0
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_3, device_userdata, "ZM_FEEDBACK_ATUO", "WR",
		models.Register_LIMIT_READ,
		arry_3_bit, 1,
		"auto",
		map[string]string{})
	// 状态 WR
	arry_temp3 := strings.Split(arrys[3], ".")
	arry_4, _ := strconv.Atoi(arry_temp3[0])     //30
	arry_4_bit, _ := strconv.Atoi(arry_temp3[1]) // 1
	// addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_4, device_userdata, "ZM_FEEDBACK_STATUS", "HR",
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_4, device_userdata, "ZM_FEEDBACK_STATUS", "WR",
		models.Register_LIMIT_READ,
		arry_4_bit, 1,
		"status",
		map[string]string{})
}

// 瑞华赢风阀
func Add_FFcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	//41.08.2 : channelNumber
	ChannelNumber := node.ChannelNumber
	arry_temp := strings.Split(ChannelNumber, ".")
	arry_1, _ := strconv.Atoi(arry_temp[0])     // 41
	arry_1_bit, _ := strconv.Atoi(arry_temp[1]) // 8
	arry_1_num, _ := strconv.Atoi(arry_temp[2])
	// if arry_1_num > 0 {
	// 	// 风阀开 WR
	// 	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "FF_CONTROL_OPEN", "WR",
	// 		models.Register_LIMIT_READ_AND_WRITE,
	// 		arry_1_bit, 1,
	// 		"open",
	// 		map[string]string{})
	// }
	// if arry_1_num > 1 {
	// 	// 风阀关 WR
	// 	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "FF_CONTROL_CLOSE", "WR",
	// 		models.Register_LIMIT_READ_AND_WRITE,
	// 		arry_1_bit+1, 1,
	// 		"close",
	// 		map[string]string{})
	// }
	// addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "FF_CONTROL_OPEN", "DM", models.Register_LIMIT_READ_AND_WRITE,
	// 	"",
	// 	map[string]string{
	// 		"1": "1", //发1是开
	// 	},
	// )
	// addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_2, device_userdata, "FF_CONTROL_CLOSE", "DM", models.Register_LIMIT_READ_AND_WRITE,
	// 	"",
	// 	map[string]string{
	// 		"0": "1", //发1是关
	// 	},
	// )
	if arry_1_num > 1 {
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "FF_CONTROL_STATUS", "WR",
			models.Register_LIMIT_READ_AND_WRITE,
			arry_1_bit, 2,
			"status",
			map[string]string{
				"1": "2", //读到1是关
				"2": "1", //读到2是开
			})
	}
	if arry_1_num > 2 {
		// 风阀故障反馈	WR
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "FF_FEEDBACK_FAULT", "WR",
			models.Register_LIMIT_READ,
			arry_1_bit+2, 1,
			"fault",
			map[string]string{})
	}
	if arry_1_num > 3 {
		// 风阀自动反馈 WR
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "FF_FEEDBACK_AUTO", "WR",
			models.Register_LIMIT_READ,
			arry_1_bit+3, 1,
			"auto",
			map[string]string{})
	}
}

// 瑞华赢指示灯
func Add_ZSDcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	//1_101_102 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 1 {
		return
	}
	arry_1, _ := strconv.Atoi(arrys[0]) // 1
	// 控制 DM
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_1, device_userdata, "ZSD_CONTROL", "DM",
		models.Register_LIMIT_READ_AND_WRITE,
		"status",
		map[string]string{
			"0": "tx", //通行
			"1": "fb", //禁行 封闭
			"2": "fx", //逆行 反向
			"3": "zx", //转向
		})
	array_2, _ := strconv.Atoi(arrys[1]) // 101
	// 正面状态反馈 WR
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, array_2, device_userdata, "ZSD_FEEDBACK_FRONT", "WR",
		models.Register_LIMIT_READ,
		"front_status",
		map[string]string{
			"1": "tx", // 1：通行
			"2": "fb", // 2：禁行 封闭
			"3": "fx", // 3：逆行 反向
			"4": "zx", // 4：转向
		})
	array_3, _ := strconv.Atoi(arrys[2]) // 102
	// 反面状态反馈 WR
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, array_3, device_userdata, "ZSD_FEEDBACK_REAR", "WR",
		models.Register_LIMIT_READ,
		"rear_status",
		map[string]string{
			"1": "fx", // 1：逆行 反向
			"2": "fb", // 2：禁行 封闭
			"3": "tx", // 3：通行
			"4": "zx", // 4：转向
		})
}

// 瑞华赢车通门
func Add_CTMcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	// 4_41.00 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 2 {
		return
	}
	arry_1, _ := strconv.Atoi(arrys[0]) // 1
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_1, device_userdata, "CTM_CONTROL", "DM",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{
			"1": "open",  // 1:卷帘门上升
			"2": "close", // 2:卷帘门下降
			"3": "stop",  // 3:卷帘门停止
		})

	arry_temp := strings.Split(arrys[1], ".")
	arry_2, _ := strconv.Atoi(arry_temp[0])     // 41
	arry_2_bit, _ := strconv.Atoi(arry_temp[1]) // 0
	// 卷帘门开到位状态反馈 WR
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_2, device_userdata, "CTM_FEEDBACK", "WR",
		models.Register_LIMIT_READ,
		arry_2_bit, 3,
		"status",
		map[string]string{
			// "0": "halfOpen", // 2:半开
			// // "4": "stop",     // 停止
			// "4": "halfOpen", // 4:半开
			// "2": "close",    // 0:关闭
			// "1": "open",     // 1:全开

			"0": "halfOpen", // 2:半开
			"4": "open",     // 4:全开
			"2": "close",    // 0:关闭
			"1": "halfOpen", // 1:半开
		})
	// 故障反馈 WR
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "CTM_FEEDBACK_FAULT", "WR",
		models.Register_LIMIT_READ,
		arry_2_bit+3, 1,
		"fault",
		map[string]string{
			"0": "0", // 0：正常
			"1": "1", // 1：故障
		})
}

// 瑞华赢能见度检测器
func Add_COVIcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	// 404_406 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 2 {
		return
	}
	arry_1, _ := strconv.Atoi(arrys[0]) // 404
	// CO浓度反馈 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, arry_1, device_userdata, "COVI_CO", "DM",
		models.Register_LIMIT_READ,
		"co",
		map[string]string{})
	// VI浓度反馈 DM
	arry_2, _ := strconv.Atoi(arrys[1]) // 406
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, arry_2, device_userdata, "COVI_VI", "DM",
		models.Register_LIMIT_READ,
		"visibility",
		map[string]string{})
}

// 瑞华赢风速风向
func Add_WScontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	// 408_40.00 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 2 {
		return
	}
	arry_1, _ := strconv.Atoi(arrys[0]) // 408
	// 风速值 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, arry_1, device_userdata, "WS_WINDSPEED", "DM",
		models.Register_LIMIT_READ,
		"windSpeed",
		map[string]string{})
	// 风向反馈 WR
	arry_temp := strings.Split(arrys[1], ".")
	arry_2, _ := strconv.Atoi(arry_temp[0])     // 40
	arry_2_bit, _ := strconv.Atoi(arry_temp[1]) // 0
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_2, device_userdata, "WS_WIND", "WR",
		models.Register_LIMIT_READ,
		arry_2_bit, 1,
		"wind",
		map[string]string{
			"0": "1", // 正向无风
			"1": "0", // 正向有风
		})
}

// 瑞华赢洞外光强
func Add_LOcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	// 402 : channelNumber
	array, _ := strconv.Atoi(node.ChannelNumber)
	// 洞外光强反馈 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array, device_userdata, "LOLI_LO", "DM",
		models.Register_LIMIT_READ,
		"value",
		map[string]string{})
}

// 瑞华赢洞内光强
func Add_LIcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {
	// 400 : channelNumber
	array, _ := strconv.Atoi(node.ChannelNumber)
	// 洞内光强反馈 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array, device_userdata, "LOLI_LI", "DM",
		models.Register_LIMIT_READ,
		"value",
		map[string]string{})
}

// 泵机
func Add_XFBcontrol(device_userdata string, node *models.NodeTable) {
	// 1.00_10.00_21_200 : channelNumber
	channelNumber := node.ChannelNumber
	arrys := strings.Split(channelNumber, "_")
	if len(arrys) < 4 {
		return
	}
	arry_tempv := strings.Split(arrys[0], ".")
	arry_1, _ := strconv.Atoi(arry_tempv[0])     // 1
	arry_1_bit, _ := strconv.Atoi(arry_tempv[1]) // 0
	// 泵开关控制 WR
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_1, device_userdata, "XFB_CONTROL", "WR",
		models.Register_LIMIT_READ_AND_WRITE,
		arry_1_bit, 1,
		"",
		map[string]string{})
	arry_temp2 := strings.Split(arrys[1], ".")
	arry_2, _ := strconv.Atoi(arry_temp2[0])     // 10
	arry_2_bit, _ := strconv.Atoi(arry_temp2[1]) // 0
	// 泵运行反馈 WR
	addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, arry_2, device_userdata, "XFB_FEEDBACK_RUN", "WR",
		models.Register_LIMIT_READ,
		arry_2_bit, 1,
		"status",
		map[string]string{
			"0": "0", // 停止
			"1": "1", // 运行
		})
	arry_3, _ := strconv.Atoi(arrys[2]) // 21
	// 泵状态反馈 DM
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_3, device_userdata, "XFB_FEEDBACK_AUTO", "DM",
		models.Register_LIMIT_READ,
		"auto",
		map[string]string{
			"0": "0", // 手动
			"1": "1", // 自动
		})
	//PUMP_FEEDBACK_RUNTIME
	// 累次运行时长 DM
	arry_4, _ := strconv.Atoi(arrys[3]) // 200
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_4, device_userdata, "XFB_TOTAL_RunningTime", "DM", models.Register_LIMIT_READ,
		"totalRunningTime",
		map[string]string{})
	// 单次运行时长 DM
	addRegister_v2_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, arry_4+2, device_userdata, "XFB_SINGLE_RunningTime", "DM", models.Register_LIMIT_READ,
		"singleRunningTime",
		map[string]string{})

}

// 液位
func Add_YWJcontrol(device_userdata string, node *models.NodeTable) {
	// 100 : channelNumber
	array, _ := strconv.Atoi(node.ChannelNumber)
	// 液位低反馈 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array, device_userdata, "YWJ_LOW", "DM",
		models.Register_LIMIT_READ,
		"status",
		map[string]string{})
}

// 泵房水位设置 DM
func Add_SWSZ(device_userdata string, node *models.NodeTable) {
	// 404 : channelNumber
	array, _ := strconv.Atoi(node.ChannelNumber)
	// 低液位设定 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array, device_userdata, "LOW_STATUS_SET", "DM",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{})
	// 高液位设定1 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array+2, device_userdata, "HIGH_STATUS_SET_1", "DM",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{})
	// 高液位设定2 DM
	addRegister_v2_add(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, array+4, device_userdata, "HIGH_STATUS_SET_2", "DM",
		models.Register_LIMIT_READ_AND_WRITE,
		"",
		map[string]string{})
}

// // 瑞华赢信号灯
// func Add_XHDcontrol_ruihuaying(device_userdata string, node *models.NodeTable) {}

// // plc状态
// func Add_plc_status(device_userdata string, node *models.NodeTable) {}
