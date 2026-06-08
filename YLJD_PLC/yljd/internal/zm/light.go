package zm

import (
	"strings"
	"yljd/models"
)

// 单灯控制器
func AddlightDB(device_userdata string, node *models.NodeTable) {

	//即时调光,可供大部分场景
	platformUserdata := strings.ToUpper("DD_CONTROL")
	addRegister_v2(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 0, device_userdata, platformUserdata, "c125", models.Register_LIMIT_WRITE)

	//这个是指设备单独的功能
	if len(node.NodeUserdata) == 12 && node.NodeUserdata[6:12] == "999999" {
		//自动时间表下发,需要转换
		platformUserdata = strings.ToUpper("DD_ILLUMINATION")
		addRegister_v2_add_add_add(node, models.RegisterType_IOAnyByte, models.RegDataType_AnyByte, 0, device_userdata, platformUserdata, "c001",
			models.Register_LIMIT_WRITE,
			"",
			map[string]string{},
			"",
			0,
			18)
		//恢复控制,需要转换
		platformUserdata = strings.ToUpper("DD_RECOVERY")
		addRegister_v2(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 0, device_userdata, platformUserdata, "c103", models.Register_LIMIT_WRITE)
		//按组调光,需要转换
		platformUserdata = strings.ToUpper("DD_GROUP_CONTROL")
		addRegister_v2_add_add_add(node, models.RegisterType_IOAnyByte, models.RegDataType_AnyByte, 0, device_userdata, platformUserdata, "c127",
			models.Register_LIMIT_WRITE,
			"",
			map[string]string{},
			"",
			0,
			18)

		//用于时间同步
		platformUserdata = strings.ToUpper("DD_SYNCTIME")
		addRegister_v2_add_add_add(node, models.RegisterType_IOAnyByte, models.RegDataType_AnyByte, 0, device_userdata, platformUserdata, "0x08",
			models.Register_LIMIT_WRITE,
			"",
			map[string]string{},
			"",
			0,
			6)
		// platformUserdata = strings.ToUpper("DD_ChangeEPowerState")
		// addRegister_v2(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 0, device_userdata, platformUserdata, "c034", models.Register_LIMIT_WRITE)

	} else {
		//当前调光值 1位 亮度 LX
		platformUserdata = strings.ToUpper("DD_Lux")
		_, err := models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "illumination",
				map[string]string{},
				"LX",
				0)
		}
		addRegister_v2(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 1, device_userdata, "DD_Lux", "cf01", models.Register_LIMIT_READ)
		//当前有功功率 4位 单位W 一位小数
		platformUserdata = strings.ToUpper("DD_P")
		_, err = models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "power",
				map[string]string{},
				"W",
				0.1)
		}
		addRegister_v2(node, models.RegisterType_IODWord, models.RegDataType_LONG, 2, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ)
		//当前电压 2位 单位V 一位小数
		platformUserdata = strings.ToUpper("DD_V")
		_, err = models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "voltage",
				map[string]string{},
				"V",
				0.1)
		}
		addRegister_v2(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 6, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ)
		//当前电流 2位 单位A 2位小数
		platformUserdata = strings.ToUpper("DD_I")
		_, err = models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "current",
				map[string]string{},
				"mA",
				10)
		}
		addRegister_v2(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 8, device_userdata, "DD_I", "cf01", models.Register_LIMIT_READ)
		//当前温度的值 1位 0代表正温度 1代表负
		platformUserdata = strings.ToUpper("DD_TemperatureValue")
		_, err = models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "temperature",
				map[string]string{},
				"°C",
				0)
		}
		addRegister_v2(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 11, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ)
		//灯具故障
		platformUserdata = strings.ToUpper("DD_LampMalFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			0, 1,
			"lampMalfault", map[string]string{})
		//温度故障
		platformUserdata = strings.ToUpper("DD_TemperatureFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			1, 1,
			"temperatureWarning", map[string]string{})
		//超负荷故障
		platformUserdata = strings.ToUpper("DD_overFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			2, 1,
			"overFault", map[string]string{})
		//功率因数过低故障
		platformUserdata = strings.ToUpper("DD_lowPowerFactorFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			3, 1,
			"lowPowerFactorFault", map[string]string{})
		//灯珠故障
		platformUserdata = strings.ToUpper("DD_lampBeadFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			6, 1,
			"lampBeadFault", map[string]string{})
		//电源故障
		platformUserdata = strings.ToUpper("DD_powerFault")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 12, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			7, 1,
			"powerFault", map[string]string{})
		//灯杆倾斜预警
		platformUserdata = strings.ToUpper("DD_poleTiltWarning")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			0, 1,
			"poleTiltWarning", map[string]string{})
		//温度预警
		platformUserdata = strings.ToUpper("DD_temperatureWarning")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			2, 1,
			"temperatureWarning", map[string]string{})
		//漏电流预警
		platformUserdata = strings.ToUpper("DD_leakageCurrentWarning")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			3, 1,
			"leakageCurrentWarning", map[string]string{})
		//寿命预警
		platformUserdata = strings.ToUpper("DD_lifeExpiration")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 13, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			7, 1,
			"lifeExpiration", map[string]string{})
		//是否手动自动
		platformUserdata = strings.ToUpper("DD_ManualScene")
		addRegister_v3_add(node, models.RegisterType_IODisc, models.RegDataType_BIT, 14, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
			1, 1,
			"manualScene", map[string]string{})
		//当前组号
		platformUserdata = strings.ToUpper("DD_GROUP")
		_, err = models.GetPlatformByUser(platformUserdata, false)
		if err != nil {
			models.Create_Platform_V2(platformUserdata, platformUserdata, "", "DD_GROUP",
				map[string]string{},
				"",
				0)
		}
		addRegister_v2(node, models.RegisterType_IOByte, models.RegDataType_BYTE, 0, device_userdata, "DD_GROUP", "c035", models.Register_LIMIT_READ_AND_WRITE)

		// platformUserdata = strings.ToUpper("DD_ALLSTATUS")
		// addRegister_v3_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 14, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
		// 	0, 0,
		// 	"allstatus", map[string]string{})

		// platformUserdata = strings.ToUpper("DD_ALLSTATUS2")
		// addRegister_v3_add(node, models.RegisterType_IOWord, models.RegDataType_SHORT, 16, device_userdata, platformUserdata, "cf01", models.Register_LIMIT_READ,
		// 	0, 0,
		// 	"allstatus2", map[string]string{})
	}

}
