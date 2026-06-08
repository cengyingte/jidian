package zm

import (
	"fmt"
	"yljd/models"
)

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

func AddUPS_V2(device_userdata string, node *models.NodeTable) {
	for i, j := 3, 1; i <= 34; i, j = i+1, j+1 {
		platformUserdata := "U" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"V",
				0.001)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}
	for i, j := 306, 1; i <= 337; i, j = i+1, j+1 {
		platformUserdata := "R" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"uΩ",
				1)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}
	//健康值
	for i, j := 606, 1; i <= 637; i, j = i+1, j+1 {
		platformUserdata := "SOH" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"%",
				1)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}
	//温度
	for i, j := 909, 1; i <= 940; i, j = i+1, j+1 {
		platformUserdata := "TEMP" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"°C",
				0.1)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}
	//剩余容量
	for i, j := 1212, 1; i <= 1243; i, j = i+1, j+1 {
		platformUserdata := "RESCAP" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"%",
				1)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}
	//初始的容量
	for i, j := 1365, 1; i <= 1396; i, j = i+1, j+1 {
		platformUserdata := "INICAP" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{},
				"%",
				1)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}

	//报警
	for i, j := 1515, 1; i <= 1546; i, j = i+1, j+1 {
		platformUserdata := "WARMING" + fmt.Sprintf("%d", j)
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
				map[string]string{
					// "0":    "正常",        //2个字节,
					// "1":    "电压模块通信异常",  //0bit
					// "2":    "单体电压低",     //1bit
					// "4":    "单体电压高",     //2bit
					// "8":    "内阻模块通信异常",  //3bit
					// "16":   "单体内阻高",     //4bit
					// "32":   "连接条电阻",     //5bit
					// "64":   "电压超限",      //6bit
					// "128":  "放电流超限",     //7bit
					// "192":  "浮充电流超限",    //6-7bit
					// "256":  "电池温度通信异常",  //8bit
					// "512":  "电池温度高",     //9bit
					// "1024": "电池温度传感器故障", //10bit
					// "2048": "剩余容量低",     //11bit
					// "4096": "初始容量低",     //12bit
				},
				"",
				0)
		}
		addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	}

	// for i, j := 1515, 1; i <= 1546; i, j = i+1, j+1 {
	// 	platformUserdata := "WARMING" + fmt.Sprintf("%d", j)
	// 	_, err := models.GetPlatformByUser(platformUserdata, false)
	// 	if err != nil {
	// 		models.Create_Platform_V2(platformUserdata, platformUserdata, "", platformUserdata,
	// 			map[string]string{
	// 				"0": "电压模块通信正常", //2个字节,
	// 				"1": "电压模块通信异常", //0bit
	// 			},
	// 			"",
	// 			0)
	// 	}
	// 	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, i, device_userdata, platformUserdata, "")
	// }
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1816, device_userdata, "TotalU", "")
	addRegister(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 1817, device_userdata, "TotalI", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1819, device_userdata, "FcCurrent", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1820, device_userdata, "OutTEMP1", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1821, device_userdata, "OutTEMP2", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1822, device_userdata, "HighCharge", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1823, device_userdata, "LowCharge", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1824, device_userdata, "LOwResis", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1825, device_userdata, "DMeanValue", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1826, device_userdata, "RangeValue", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1827, device_userdata, "Capforcap", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1828, device_userdata, "Timeforcap", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1829, device_userdata, "Capforpress", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1830, device_userdata, "Timeforpress", "")
	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1832, device_userdata, "TotalWarm", "")

	addRegister(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 1900, device_userdata, "BatteryNum", "")
}
