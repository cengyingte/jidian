package zm

import (
	"strings"
	"yljd/models"
)

func addRegister(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string) {
	register_userdata := node.NodeUserdata + "_" + platformUserdata
	register, err := models.GetRegisterByUser(register_userdata)
	if err != nil {
		register.Enable = true
		register.RegisterDescription = register_userdata
		register.RegisterUserdata = register_userdata

		register.RegisterType = registerType
		register.ModbusId = node.ModbusId
		// register.RegName = ""
		register.RegName = regName
		register.RegType = ""
		register.DataType = dataType

		register.RegisterIndex = index
		if register.RegisterType == models.RegisterType_IOWord || register.RegisterType == models.RegisterType_IOShort {
			register.RegisterNum = 2
		} else if register.RegisterType == models.RegisterType_IODWord || register.RegisterType == models.RegisterType_IOFloat || register.RegisterType == models.RegisterType_IOLong {
			register.RegisterNum = 4
		} else {
			register.RegisterNum = 1
		}
		register.RegisterLimit = models.Register_LIMIT_READ

		register.DeviceUserdata = deviceUserdata
		register.NodeUserdata = node.NodeUserdata
		register.PlatformUserdata = strings.ToUpper(platformUserdata)
		_, err = models.GetPlatformByUser(register.PlatformUserdata, false)
		if err != nil {
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", register.PlatformUserdata, map[string]string{})
		}
		register.Create()
	}

}

func addRegister_v2(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT) {
	register_userdata := node.NodeUserdata + "_" + platformUserdata
	register, err := models.GetRegisterByUser(register_userdata)
	if err != nil {
		register.Enable = true
		register.RegisterDescription = register_userdata
		register.RegisterUserdata = register_userdata

		register.RegisterType = registerType
		register.ModbusId = node.ModbusId
		// register.RegName = ""
		register.RegName = regName
		register.RegType = ""
		register.DataType = dataType

		register.RegisterIndex = index
		if register.RegisterType == models.RegisterType_IOWord || register.RegisterType == models.RegisterType_IOShort {
			register.RegisterNum = 2
		} else if register.RegisterType == models.RegisterType_IODWord || register.RegisterType == models.RegisterType_IOFloat || register.RegisterType == models.RegisterType_IOLong {
			register.RegisterNum = 4
		} else {
			register.RegisterNum = 1
		}
		register.RegisterLimit = limit

		register.DeviceUserdata = deviceUserdata
		register.NodeUserdata = node.NodeUserdata
		register.PlatformUserdata = strings.ToUpper(platformUserdata)
		_, err = models.GetPlatformByUser(register.PlatformUserdata, false)
		if err != nil {
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", register.PlatformUserdata, map[string]string{})
		}
		register.Create()
	}

}

func addRegister_v3(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT,
	registerBit, registerBitNum int) {
	register_userdata := node.NodeUserdata + "_" + platformUserdata
	register, err := models.GetRegisterByUser(register_userdata)
	if err != nil {
		register.Enable = true
		register.RegisterDescription = register_userdata
		register.RegisterUserdata = register_userdata

		register.RegisterType = registerType
		register.ModbusId = node.ModbusId
		// register.RegName = ""
		register.RegName = regName
		register.RegType = ""
		register.DataType = dataType

		register.RegisterIndex = index
		if register.RegisterType == models.RegisterType_IOWord || register.RegisterType == models.RegisterType_IOShort {
			register.RegisterNum = 2
		} else if register.RegisterType == models.RegisterType_IODWord || register.RegisterType == models.RegisterType_IOFloat || register.RegisterType == models.RegisterType_IOLong {
			register.RegisterNum = 4
		} else {
			register.RegisterNum = 1
			register.RegisterBit = registerBit
			register.RegisterBitNum = registerBitNum
		}
		register.RegisterLimit = limit

		register.DeviceUserdata = deviceUserdata
		register.NodeUserdata = node.NodeUserdata
		register.PlatformUserdata = strings.ToUpper(platformUserdata)
		_, err = models.GetPlatformByUser(register.PlatformUserdata, false)
		if err != nil {
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", register.PlatformUserdata, map[string]string{})
		}
		register.Create()
	}

}

func addRegister_v4(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT,
	timeout int) {
	register_userdata := node.NodeUserdata + "_" + platformUserdata
	register, err := models.GetRegisterByUser(register_userdata)
	if err != nil {
		register.Enable = true
		register.RegisterDescription = register_userdata
		register.RegisterUserdata = register_userdata

		register.RegisterType = registerType
		register.ModbusId = node.ModbusId
		// register.RegName = ""
		register.RegName = regName
		register.RegType = ""
		register.DataType = dataType

		register.RegisterIndex = index
		if register.RegisterType == models.RegisterType_IOWord || register.RegisterType == models.RegisterType_IOShort {
			register.RegisterNum = 2
		} else if register.RegisterType == models.RegisterType_IODWord || register.RegisterType == models.RegisterType_IOFloat || register.RegisterType == models.RegisterType_IOLong {
			register.RegisterNum = 4
		} else {
			register.RegisterNum = 1
		}
		register.RegisterLimit = limit

		register.DeviceUserdata = deviceUserdata
		register.NodeUserdata = node.NodeUserdata
		register.PlatformUserdata = strings.ToUpper(platformUserdata)
		register.RegisterCycle = timeout
		_, err = models.GetPlatformByUser(register.PlatformUserdata, false)
		if err != nil {
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", register.PlatformUserdata, map[string]string{})
		}
		register.Create()
	}

}

func AddGZY(device_userdata string, node *models.NodeTable) {
	//添加寄存器
	addRegister(node, models.RegisterType_IODWord, models.RegDataType_LONG, 0, device_userdata, "gzd", "")
}

func AddDb(device_userdata string, node *models.NodeTable) {
	//添加寄存器
	addRegister(node, models.RegisterType_IOShort, models.RegDataType_SHORT, 8, device_userdata, "zt", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 9, device_userdata, "ua", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 11, device_userdata, "ub", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 13, device_userdata, "uc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 15, device_userdata, "ia", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 17, device_userdata, "ib", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 19, device_userdata, "ic", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 21, device_userdata, "ipavg", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 23, device_userdata, "pt", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 25, device_userdata, "qt", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 27, device_userdata, "pf", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 29, device_userdata, "fre", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 31, device_userdata, "eppep", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 33, device_userdata, "epnrep", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 35, device_userdata, "eqpeq", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 37, device_userdata, "eqnreq", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 39, device_userdata, "pa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 41, device_userdata, "pb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 43, device_userdata, "pc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 45, device_userdata, "qa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 47, device_userdata, "qb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 49, device_userdata, "qc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 51, device_userdata, "sa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 53, device_userdata, "sb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 55, device_userdata, "sc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 57, device_userdata, "st", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 59, device_userdata, "pfa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 61, device_userdata, "pfb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 63, device_userdata, "pfc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 65, device_userdata, "uab", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 67, device_userdata, "ubc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 69, device_userdata, "uac", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 71, device_userdata, "wppEP2", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 73, device_userdata, "wpnREP2", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 75, device_userdata, "wqpEQ2", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 77, device_userdata, "wqnREQ2", "")

}

// QS300多功能电表添加寄存器
func AddQsDb(device_userdata string, node *models.NodeTable) {
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 10, device_userdata, "ua", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 12, device_userdata, "ub", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 14, device_userdata, "uc", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 16, device_userdata, "uab", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 18, device_userdata, "ubc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 20, device_userdata, "uca", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 22, device_userdata, "ia", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 24, device_userdata, "ib", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 26, device_userdata, "ic", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 28, device_userdata, "pa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 30, device_userdata, "pb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 32, device_userdata, "pc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 34, device_userdata, "pt", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 36, device_userdata, "qa", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 38, device_userdata, "qb", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 40, device_userdata, "qc", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 42, device_userdata, "qt", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 44, device_userdata, "st", "")

	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 46, device_userdata, "cosq", "")
}

// 温湿度变送器添加寄存器
func AddhumitureDB(device_userdata string, node *models.NodeTable) {
	//addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 0, device_userdata, "humid", "")
	//addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 1, device_userdata, "temp", "")
	//湿度
	addRegister_v4_add_add(node, models.RegisterType_IOFloat, models.RegDataType_SHORT, 0, device_userdata, "humidity", "", models.Register_LIMIT_READ,
		1000*1,
		"humidity",
		map[string]string{},
		"RH", 0.1) // 单位RH 数值为value*0.1
	// 温度
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1, device_userdata, "temperature", "", models.Register_LIMIT_READ,
		1000*1,
		"temperature",
		map[string]string{},
		"℃", 0.1) // 单位℃ 数值为value*0.1
	// 校准温湿度
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 80, device_userdata, "control_humidity", "", models.Register_LIMIT_READ_AND_WRITE,
		1000*5,
		"control_humidity",
		map[string]string{},
		"RH", 0.1) // 单位RH 数值为value*0.1
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 81, device_userdata, "control_temperature", "", models.Register_LIMIT_READ_AND_WRITE,
		1000*5,
		"control_temperature",
		map[string]string{},
		"℃", 0.1) // 单位℃ 数值为value*0.1
}

// 火灾漏电报警添加寄存器
func AddFireDB(device_userdata string, node *models.NodeTable) {
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 0, device_userdata, "leak", "leak")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1, device_userdata, "leak2", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 2, device_userdata, "leak3", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 3, device_userdata, "leak4", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 4, device_userdata, "leak5", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 5, device_userdata, "leak6", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 6, device_userdata, "leak7", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 7, device_userdata, "leak8", "")

	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 8, device_userdata, "tempA", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 9, device_userdata, "tempB", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 10, device_userdata, "tempC", "")
	// addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 11, device_userdata, "tempN", "")
	// 默认接一路漏电 四路温度
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 0, device_userdata, "leak1", "", models.Register_LIMIT_READ,
		1000*5,
		"leak",
		map[string]string{},
		"mA", 1) // 单位mA
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 8, device_userdata, "tempA", "", models.Register_LIMIT_READ,
		1000*5,
		"tempA",
		map[string]string{},
		"℃", 1) // 单位℃
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 9, device_userdata, "tempB", "", models.Register_LIMIT_READ,
		1000*5,
		"tempB",
		map[string]string{},
		"℃", 1) // 单位℃
	addRegister_v4_add_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 10, device_userdata, "tempC", "", models.Register_LIMIT_READ,
		1000*5,
		"tempC",
		map[string]string{},
		"℃", 1) // 单位℃
	addRegister_v4_add_add(node, models.RegisterType_IOByte, models.RegDataType_SHORT, 11, device_userdata, "tempD", "", models.Register_LIMIT_READ,
		1000*5,
		"tempD",
		map[string]string{},
		"℃", 1) // 单位℃
}

// 多回路监控单元
func AddethDB(device_userdata string, node *models.NodeTable, deth_list []string) {
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 0, device_userdata, "Input0.0_感温1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1, device_userdata, "Input0.1_感温2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 2, device_userdata, "Input0.2_感温3", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 3, device_userdata, "Input0.3_水浸1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 4, device_userdata, "Input0.4_水浸2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 5, device_userdata, "Input0.5_烟感1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 6, device_userdata, "Input0.6_烟感2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 7, device_userdata, "Input0.7_烟感3", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 8, device_userdata, "Input1.0_红外1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 9, device_userdata, "Input1.1_红外2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 10, device_userdata, "Input1.2_红外3", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 0, device_userdata, "Input0.0_GW1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 1, device_userdata, "Input0.1_GW2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 2, device_userdata, "Input0.2_GW3", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 3, device_userdata, "Input0.3_SJ1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 4, device_userdata, "Input0.4_SJ2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 5, device_userdata, "Input0.5_YG1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 6, device_userdata, "Input0.6_YG2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 7, device_userdata, "Input0.7_YG3", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 8, device_userdata, "Input1.0_HW1", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 9, device_userdata, "Input1.1_HW2", "2")
	// addRegister(node, models.RegisterType_IODisc, models.RegDataType_BIT, 10, device_userdata, "Input1.2_HW3", "2")
	if deth_list == nil {
		return
	}
	// 24/05/07 zytz 多回路单元修改
	for i := 0; i < len(deth_list); i++ {
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, i, device_userdata, deth_list[i], "2", models.Register_LIMIT_READ,
			0, 1,
			"",
			map[string]string{},
		)
	}
}

// func AddUPS(device_userdata string, node *models.NodeTable) {
// 	//添加寄存器
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 0, device_userdata, "DTU1", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1, device_userdata, "DTU2", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 2, device_userdata, "DTU3", "")
// 	// time.Sleep(time.Millisecond * 100)
// 	for i, j := 3, 1; i <= 34; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "U"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 306, 1; i <= 337; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "R"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 606, 1; i <= 637; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "SOH"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 909, 1; i <= 940; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "TEMP"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 1212, 1; i <= 1243; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "ResCAP"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 1365, 1; i <= 1396; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "IniCAP"+fmt.Sprintf("%d", j), "")
// 	}
// 	for i, j := 1515, 1; i <= 1546; i, j = i+1, j+1 {
// 		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, "WARMING"+fmt.Sprintf("%d", j), "")
// 	}
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1816, device_userdata, "TotalU", "")
// 	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 1817, device_userdata, "TotalI", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1819, device_userdata, "FcCurrent", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1820, device_userdata, "OutTEMP1", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1821, device_userdata, "OutTEMP2", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1822, device_userdata, "HighCharge", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1823, device_userdata, "LowCharge", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1824, device_userdata, "LOwResis", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1825, device_userdata, "DMeanValue", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1826, device_userdata, "RangeValue", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1827, device_userdata, "Capforcap", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1828, device_userdata, "Timeforcap", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1829, device_userdata, "Capforpress", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1830, device_userdata, "Timeforpress", "")
// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1832, device_userdata, "TotalWarm", "")

// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1900, device_userdata, "BatteryNum", "")
// }
