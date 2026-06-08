package zm

import (
	"strings"
	"yljd/models"
)

func addRegister_v2_add(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT,
	up_status string, paras map[string]string) {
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
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", up_status, paras)
		}
		register.Create()
	}

}

func addRegister_v3_add(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT,
	registerBit, registerBitNum int,
	up_status string, paras map[string]string) {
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
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", up_status, paras)
		}
		register.Create()
	}

}

func addRegister_v4_add(
	node *models.NodeTable,
	registerType models.Register_Type,
	dataType models.Reg_DataType,
	index int,
	deviceUserdata, platformUserdata string,
	regName string,
	limit models.Register_LIMIT,
	timeout int,
	up_status string, paras map[string]string) {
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
			models.Create_Platform(register.PlatformUserdata, register.PlatformUserdata, "", up_status, paras)
		}
		register.Create()
	}

}
