package zm

import (
	"fmt"
	"yljd/models"
)

// 蹲位设备 devicetype:dunwei
func AdddunweiDB(device_userdata string, node *models.NodeTable) {
	addRegister_v2_add(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 0, device_userdata, "OCCUPANCY", "", models.Register_LIMIT_READ,
		"occupancy",
		map[string]string{})
}

// DTSY1352电表 devicetype:MODBUS-RTU / DLT645-2007
func AddelectricityDB(device_userdata string, node *models.NodeTable) {
	// 当前总有功电能
	addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 0, device_userdata, "UA", "",
		models.Register_LIMIT_READ, "UA", map[string]string{}, "kWh", 0.01)
	// // 主通讯地址
	// addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, "modbusID", "",
	// 	models.Register_LIMIT_READ, 0, 8, "modbusID", map[string]string{})
	addRegister_v2_add_add(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 13, device_userdata, "modbusID", "",
		models.Register_LIMIT_READ, "modbusID", map[string]string{}, "", 0)
	// // 主通讯波特率
	// addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, "baud", "",
	// 	models.Register_LIMIT_READ, 8, 8, "BAUD", map[string]string{})
	addRegister_v2_add_add(node, models.RegisterType_IOChar, models.RegDataType_BYTE, 14, device_userdata, "baud", "",
		models.Register_LIMIT_READ, "BAUD", map[string]string{}, "", 0)

	// A相电压
	// addRegister_v5(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 46, device_userdata, "EPPEP", "",
	// 	models.Register_LIMIT_READ, "EPPEP", map[string]string{}, "V", 0.1, 5)
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 46, device_userdata, "EPPEP", "",
		models.Register_LIMIT_READ, "EPPEP", map[string]string{}, "V", 0.1)

	// B相电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 47, device_userdata, "UB", "",
		models.Register_LIMIT_READ, "UB", map[string]string{}, "V", 0.1)
	// C相电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 48, device_userdata, "UC", "",
		models.Register_LIMIT_READ, "UC", map[string]string{}, "V", 0.1)
	// A相电流
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 49, device_userdata, "IA", "",
		models.Register_LIMIT_READ, "IA", map[string]string{}, "A", 0.01)
	// B相电流
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 50, device_userdata, "IB", "",
		models.Register_LIMIT_READ, "IB", map[string]string{}, "A", 0.01)
	// C相电流
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 51, device_userdata, "IC", "",
		models.Register_LIMIT_READ, "IC", map[string]string{}, "A", 0.01)
	// AB线电压
	// addRegister_v5(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 52, device_userdata, "UAB", "",
	// 	models.Register_LIMIT_READ, "UAB", map[string]string{}, "V", 0.1, 5)
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 52, device_userdata, "UAB", "",
		models.Register_LIMIT_READ, "UAB", map[string]string{}, "V", 0.1)

	// BC线电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 53, device_userdata, "UBC", "",
		models.Register_LIMIT_READ, "UBC", map[string]string{}, "V", 0.1)
	// AC线电压
	// addRegister_v5(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 54, device_userdata, "UAC", "",
	// 	models.Register_LIMIT_READ, "UAC", map[string]string{}, "V", 0.1, 5)
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 54, device_userdata, "UAC", "",
		models.Register_LIMIT_READ, "UAC", map[string]string{}, "V", 0.1)

	// 2025/02/12 NK不支持
	// A相有功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 101, device_userdata, "PA", "",
	// 	models.Register_LIMIT_READ, "PA", map[string]string{}, "kW", 0.001)
	// // B相有功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 103, device_userdata, "PB", "",
	// 	models.Register_LIMIT_READ, "PB", map[string]string{}, "kW", 0.001)
	// // C相有功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 105, device_userdata, "PC", "",
	// 	models.Register_LIMIT_READ, "PC", map[string]string{}, "kW", 0.001)

	// // A相无功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 109, device_userdata, "QA", "",
	// 	models.Register_LIMIT_READ, "QA", map[string]string{}, "kvar", 0.001)
	// // B相无功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 111, device_userdata, "QB", "",
	// 	models.Register_LIMIT_READ, "QB", map[string]string{}, "kvar", 0.001)
	// // C相无功功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 113, device_userdata, "QC", "",
	// 	models.Register_LIMIT_READ, "QC", map[string]string{}, "kvar", 0.001)

	// // A相视在功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 117, device_userdata, "SA", "",
	// 	models.Register_LIMIT_READ, "SA", map[string]string{}, "kvar", 0.001)
	// // B相视在功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 119, device_userdata, "SB", "",
	// 	models.Register_LIMIT_READ, "SB", map[string]string{}, "kvar", 0.001)
	// // C相视在功率
	// addRegister_v2_add_add(node, models.RegisterType_IODWord, models.RegDataType_LONG, 121, device_userdata, "SC", "",
	// 	models.Register_LIMIT_READ, "SC", map[string]string{}, "kvar", 0.001)

}

// 电池监控模块 devicetype:Modebus-RTU
func AddBMSDB(device_userdata string, node *models.NodeTable) {
	for i := 0; i < 256; i++ {
		// 电池模块电压
		addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 0+3*(i-1), device_userdata, "batteryVoltage"+fmt.Sprintf("%02d", i), "",
			models.Register_LIMIT_READ,
			"batteryVoltage"+fmt.Sprintf("%02d", i),
			map[string]string{},
			"V",
			1)
		// 电池模块内阻
		addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1+3*(i-1), device_userdata, "batterryResistance"+fmt.Sprintf("%02d", i), "",
			models.Register_LIMIT_READ,
			"batterryResistance"+fmt.Sprintf("%02d", i),
			map[string]string{},
			"ohm",
			1)
		// 电池模块温度
		addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 2+3*(i-1), device_userdata, "batteryTemperature"+fmt.Sprintf("%02d", i), "",
			models.Register_LIMIT_READ,
			"batteryTemperature"+fmt.Sprintf("%02d", i),
			map[string]string{},
			"°C",
			1)

		// 电池组电压
		addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 900+3*(i-1), device_userdata, "batteryGroupVoltage"+fmt.Sprintf("%02d", i), "",
			models.Register_LIMIT_READ,
			"batteryGroupVoltage"+fmt.Sprintf("%02d", i),
			map[string]string{},
			"V",
			1)
		// 电池组电流
		addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 901+3*(i-1), device_userdata, "batteryGroupCurrent"+fmt.Sprintf("%02d", i), "",
			models.Register_LIMIT_READ,
			"batteryGroupCurrent"+fmt.Sprintf("%02d", i),
			map[string]string{},
			"A",
			1)
		// 电池组报警信息
		// 氢气报警 0：正常 1：报警
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 902+i, device_userdata, "hydrogenAlarm", "", models.Register_LIMIT_READ,
			0, 1,
			"hydrogenAlarm", map[string]string{})
		// 烟雾报警 0：正常 1：报警
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 902+i, device_userdata, "smokeAlarm", "", models.Register_LIMIT_READ,
			1, 1,
			"smokeAlarm", map[string]string{})
		// 火警报警 0：正常 1：报警
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 902+i, device_userdata, "fireAlarm", "", models.Register_LIMIT_READ,
			2, 1,
			"fireAlarm", map[string]string{})
		// 温度报警 0：正常 1：报警
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 902+i, device_userdata, "temperatureAlarm", "", models.Register_LIMIT_READ,
			3, 1,
			"temperatureAlarm", map[string]string{})
		// 传感器故障 0：正常 1：故障
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 902+i, device_userdata, "sensorFault", "", models.Register_LIMIT_READ,
			4, 1,
			"sensorFault", map[string]string{})
	}
}

// UPS deviceType:devicetype:Modebus
func AddUPSDB(device_userdata string, node *models.NodeTable) {
	// UPS working status
	// UPS输入电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 170, device_userdata, "inputVoltage", "",
		models.Register_LIMIT_READ,
		"inputVoltage",
		map[string]string{},
		"V",
		0.1)
	// UPS频率
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 171, device_userdata, "inputFrequency", "",
		models.Register_LIMIT_READ,
		"inputFrequency",
		map[string]string{},
		"Hz",
		0.1)
	// UPS输出电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 172, device_userdata, "outputVoltage", "",
		models.Register_LIMIT_READ,
		"outputVoltage",
		map[string]string{},
		"V",
		0.1)
	// UPS输出电流
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 174, device_userdata, "outputCurrent", "",
		models.Register_LIMIT_READ,
		"outputCurrent",
		map[string]string{},
		"A",
		0.1)
	// UPS输出负载
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 175, device_userdata, "outputLoad", "",
		models.Register_LIMIT_READ,
		"outputLoad",
		map[string]string{},
		"%",
		1)
	// UPS正母线电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 176, device_userdata, "busVoltage", "",
		models.Register_LIMIT_READ,
		"busVoltage",
		map[string]string{},
		"V",
		0.1)
	// UPS负母线电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 177, device_userdata, "busVoltage2", "",
		models.Register_LIMIT_READ,
		"busVoltage2",
		map[string]string{},
		"V",
		0.1)

	// UPS battery imformation
	// UPS电池电压
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 188, device_userdata, "batteryVoltage", "",
		models.Register_LIMIT_READ,
		"batteryVoltage",
		map[string]string{},
		"V",
		0.1)
	// UPS电池容量
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 191, device_userdata, "batteryCapacity", "",
		models.Register_LIMIT_READ,
		"batteryCapacity",
		map[string]string{},
		"%",
		1)
	// UPS电池剩余时间
	addRegister_v2_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 192, device_userdata, "batteryRemainingTime", "",
		models.Register_LIMIT_READ,
		"batteryRemainingTime",
		map[string]string{},
		"min",
		1)

	// UPS fault information
	// UPS故障信息 Note3
	addRegister_v2_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 675, device_userdata, "faultKind", "",
		models.Register_LIMIT_READ,
		"faultKind",
		map[string]string{})
}
