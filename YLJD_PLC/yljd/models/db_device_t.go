package models

import "gorm.io/gorm"

type LiveTable struct {
	Live    bool //是否离线
	LostNum int  //离线统计
}

//设备表
type DeviceTable struct {

	// 表字段
	gorm.Model
	// UserModel

	Enable bool //是否启用

	// DeviceName        string `json:"device_name"`                         // 设备名
	DeviceDescription string `json:"device_description"`           // 设备描述
	DeviceUserdata    string `json:"device_userdata" gorm:"index"` // 设备用户信息

	DeviceType Device_Type `json:"device_type"` // 设备用户类型
	// DeviceType string `json:"device_type"` // 设备用户类型

	OpcUrl string `json:"opc_url"` // 配置的IP

	SitesIp   string `json:"sites_ip"`   // 配置的IP
	SitesPort uint16 `json:"sites_port"` // 配置的端口
	Uart      string `json:"uart"`       // 串口号码
	Baud      int    `json:"baud"`       // 串口波特率

	MaxCache int `json:"max_cache"` // max_cache最大缓存数
	Timeout  int `json:"timeout"`   // 读取间隔

	// ModbusId  uint8  `json:"modbus_id"`  // modbus的编号

	Rack string `json:"rack"` // plc机架号
	Slot uint16 `json:"slot"` // plc插槽号

	//连接两个数据库的链接
	// NodeTable     []NodeTable     `gorm:"FOREIGNKEY:DeviceTable;ASSOCIATION_FOREIGNKEY:ID"` //节点表
	//NodeTable []NodeTable `gorm:"FOREIGNKEY:DeviceUserdata;ASSOCIATION_FOREIGNKEY:DeviceUserdata;references:device_userdata"` //节点表
	// RegisterTable []RegisterTable `gorm:"FOREIGNKEY:DeviceTable;ASSOCIATION_FOREIGNKEY:ID"`
	RegisterTable []RegisterTable `gorm:"FOREIGNKEY:DeviceUserdata;ASSOCIATION_FOREIGNKEY:DeviceUserdata;references:device_userdata"` //寄存器表
	// NodeTable     []NodeTable     `gorm:"FOREIGNKEY:DeviceTable;ASSOCIATION_FOREIGNKEY:userdata"` //节点表
	// RegisterTable []RegisterTable `gorm:"FOREIGNKEY:DeviceTable;ASSOCIATION_FOREIGNKEY:userdata"` //寄存器表
}

//新建
func (device *DeviceTable) Create() (uint, error) {
	if err := DB.Create(device).Error; err != nil {
		return 0, err
	}
	return device.ID, nil
}

//删除
func (device *DeviceTable) Delete() (uint, error) {
	err := DB.Where("id = ?", device.ID).Unscoped().Delete(&DeviceTable{}).Error
	return device.ID, err
}

// 根据ID获取设备下面的信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
// func GetDeviceByID(id uint, nodeAuto bool, registerAuto bool) (DeviceTable, error) {
// 	var device DeviceTable
// 	var result *gorm.DB
// 	if !nodeAuto && !registerAuto {
// 		result = DB.First(&device, id)
// 	} else if nodeAuto && !registerAuto {
// 		result = DB.Preload("NodeTable").First(&device, id)
// 	} else if !nodeAuto && registerAuto {
// 		result = DB.Preload("RegisterTable").First(&device, id)
// 	} else {
// 		result = DB.Preload("NodeTable").Preload("RegisterTable").First(&device, id)
// 	}
// 	return device, result.Error
// }
//根据ID获取设备下面的信息,,registerAuto为true则自动推断设备下面的register
func GetDeviceByID(id uint, registerAuto bool) (DeviceTable, error) {
	var device DeviceTable
	var result *gorm.DB
	if !registerAuto {
		result = DB.First(&device, id)
	} else {
		result = DB.Preload("RegisterTable").First(&device, id)
	}
	return device, result.Error
}

// //根据user_data获取设备下面的信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
// func GetDeviceByUser(user_data string, nodeAuto bool, registerAuto bool) (DeviceTable, error) {
// 	var device DeviceTable
// 	var result *gorm.DB
// 	if !nodeAuto && !registerAuto {
// 		result = DB.Where("device_userdata = ?", user_data).First(&device)
// 	} else if nodeAuto && !registerAuto {
// 		result = DB.Where("device_userdata = ?", user_data).Preload("NodeTable").First(&device)
// 	} else if !nodeAuto && registerAuto {
// 		result = DB.Where("device_userdata = ?", user_data).Preload("RegisterTable").First(&device)
// 	} else {
// 		result = DB.Where("device_userdata = ?", user_data).Preload("NodeTable").Preload("RegisterTable").First(&device)
// 	}
// 	return device, result.Error
// }

//根据user_data获取设备下面的信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
func GetDeviceByUser(user_data string, registerAuto bool) (DeviceTable, error) {
	var device DeviceTable
	var result *gorm.DB
	if !registerAuto {
		result = DB.Where("device_userdata = ?", user_data).First(&device)
	} else {
		result = DB.Where("device_userdata = ?", user_data).Preload("RegisterTable").First(&device)
	}
	return device, result.Error
}

// //获取所有信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
// func GetAllDevice(nodeAuto bool, registerAuto bool) ([]DeviceTable, error) {
// 	var devices []DeviceTable
// 	var result *gorm.DB
// 	if !nodeAuto && !registerAuto {
// 		result = DB.Find(&devices)
// 	} else if nodeAuto && !registerAuto {
// 		result = DB.Preload("NodeTable").Find(&devices)
// 	} else if !nodeAuto && registerAuto {
// 		result = DB.Preload("RegisterTable").Find(&devices)
// 	} else {
// 		result = DB.Preload("NodeTable").Preload("RegisterTable").Find(&devices)
// 	}
// 	return devices, result.Error
// }

//获取所有信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
func GetAllDevice(registerAuto bool) ([]DeviceTable, error) {
	var devices []DeviceTable
	var result *gorm.DB
	if !registerAuto {
		result = DB.Find(&devices)
	} else {
		result = DB.Preload("RegisterTable").Find(&devices)
	}
	return devices, result.Error
}

//更新UpDevicePara的数据 (单个数据)
func (device *DeviceTable) UpDevicePara(para string, status interface{}) error {
	return DB.Model(&device).Update(para, status).Error
}

//更新UpDeviceParas的数据 (多个数据)
func (device *DeviceTable) UpDeviceParas(paras map[string]interface{}) error {
	return DB.Model(&device).Updates(paras).Error
}
