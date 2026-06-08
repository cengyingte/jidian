package zm

import "yljd/models"

func Add_qt(device_userdata string, node *models.NodeTable) {
	//单位
	_, err := models.GetPlatformByUser("QT_UNIT", false)
	if err != nil {
		models.Create_Platform("QT_UNIT", "QT_UNIT", "", "QT_UNIT", map[string]string{
			"0.0000": "%/vol",
			"1.0000": "ppm",
			"2.0000": "%LEL",
			"3.0000": "MPa",
		})
	}
	//气体类型
	_, err = models.GetPlatformByUser("QT_TYPE", false)
	if err != nil {
		models.Create_Platform("QT_TYPE", "QT_TYPE", "", "QT_TYPE", map[string]string{
			// "0.0000":  "氧气",
			// "1.0000":  "一氧化碳",
			// "2.0000":  "硫化氢",
			// "3.0000":  "氨气",
			// "4.0000":  "氢气",
			// "5.0000":  "氯气",
			// "6.0000":  "二氧化硫",
			// "7.0000":  "一氧化氮",
			// "8.0000":  "二氧化氮",
			// "9.0000":  "甲醛",
			// "10.0000": "臭氧",
			// "11.0000": "可燃气",
			// "30.0000": "瓦斯",     //2
			// "33.0000": "PM10粉尘", //5
			"0.0000":  "oxygen",
			"1.0000":  "carbonicOxide",
			"2.0000":  "sulfurettedHydrogen",
			"3.0000":  "ammoniaGas",
			"4.0000":  "hydrogen",
			"5.0000":  "chlorine",
			"6.0000":  "sulfurDioxide",
			"7.0000":  "nitricOxide",
			"8.0000":  "nitrogenDioxide",
			"9.0000":  "methanal",
			"10.0000": "ozone",
			"11.0000": "combustibleGas",
			"30.0000": "gas",  //2
			"33.0000": "pm10", //5
		})
	}
	//报警类型
	_, err = models.GetPlatformByUser("QT_ALARMTYPE", false)
	if err != nil {
		models.Create_Platform("QT_ALARMTYPE", "QT_ALARMTYPE", "", "QT_ALARMTYPE", map[string]string{
			// "0.0000": "正常",
			// "1.0000": "一级报警(低报)",
			// "2.0000": "二级报警(高报)",
			// "3.0000": "故障",
			// "4.0000": "超量程",
			"0.0000": "normal",
			"1.0000": "lowAlarm",
			"2.0000": "highAlarm",
			"3.0000": "error",
			"4.0000": "overTest",
		})
	}
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7000, device_userdata, "QT_ONEALARMTHRESHOLD", "", models.Register_LIMIT_READ_AND_WRITE)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7002, device_userdata, "QT_TWOALARMTHRESHOLD", "", models.Register_LIMIT_READ_AND_WRITE)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7004, device_userdata, "QT_RANGE", "", models.Register_LIMIT_READ)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7006, device_userdata, "QT_FACTOR", "", models.Register_LIMIT_READ)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7008, device_userdata, "QT_UNIT", "", models.Register_LIMIT_READ)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7010, device_userdata, "QT_TYPE", "", models.Register_LIMIT_READ)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7012, device_userdata, "QT_VALUE", "", models.Register_LIMIT_READ)
	addRegister_v2(node, models.RegisterType_IOFloat, models.RegDataType_FLOAT, 7014, device_userdata, "QT_ALARMTYPE", "", models.Register_LIMIT_READ)
}
