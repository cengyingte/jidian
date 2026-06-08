package jd

import "gorm.io/gorm"

//节点表
type NodeTable struct {

	// 表字段
	gorm.Model
	// UserModel

	Enable bool //是否启用

	// NodeName        string `json:"node_name"`                         // 设备名
	NodeDescription string `json:"node_description"`           // 设备描述
	NodeUserdata    string `json:"node_userdata" gorm:"index"` // 设备用户信息

	// ModbusId uint8 `json:"modbus_id"` // modbus的id序列号
	ModbusId string `json:"modbus_id"` // modbus的id序列号

	ChannelNumber string `json:"channel_number"` // 通道号
	CommId        int    `json:"comm_id"`        // 通信id

	FormIndex  string `json:"form_index"`  // 设备类型所属
	FormDevice string `json:"form_device"` // 所属的主设备
	// UpDevice string `json:"up_device"` //上报的标识符
	// RegParas  string `json:"reg_paras"`  // 所保存的寄存器信息
	// DeviceTable   uint            `gorm:"index:device_table"`                                 //对应device的id
	// RegisterTable []RegisterTable `gorm:"FOREIGNKEY:RegisterTable;ASSOCIATION_FOREIGNKEY:ID"` //寄存器表

	//DeviceUserdata   string          `gorm:"index:device_userdata"`
	//PlatformUserdata string          `gorm:"index:platform_userdata"`                                                              //对应device的id
	RegisterTable []RegisterTable `gorm:"FOREIGNKEY:NodeUserdata;ASSOCIATION_FOREIGNKEY:NodeUserdata;references:node_userdata"` //寄存器表

	// DeviceTable   string          `gorm:"index:device_table"`                                       //对应device的id
	// RegisterTable []RegisterTable `gorm:"FOREIGNKEY:RegisterTable;ASSOCIATION_FOREIGNKEY:USERDATA"` //寄存器表

}

//新建
func (node *NodeTable) Create(db *gorm.DB) (uint, error) {
	if err := db.Create(node).Error; err != nil {
		return 0, err
	}
	return node.ID, nil
}

//删除
func (node *NodeTable) Delete(db *gorm.DB) (uint, error) {
	err := db.Where("id = ?", node.ID).Unscoped().Delete(&NodeTable{}).Error
	return node.ID, err
}

//根据ID获取节点下面的信息,如果registerAuto为true则自动推断设备下面的register
func GetNodeByID(db *gorm.DB, id uint, registerAuto bool) (NodeTable, error) {
	var node NodeTable
	var result *gorm.DB
	if !registerAuto {
		result = db.First(&node, id)
	} else {
		result = db.Preload("RegisterTable").First(&node, id)
	}
	return node, result.Error
}

//根据user_data获取设备下面的信息,如果nodeAuto,registerAuto为true则自动推断设备下面的node和register
func GetNodeByUser(db *gorm.DB, user_data string, registerAuto bool) (NodeTable, error) {
	var node NodeTable
	var result *gorm.DB
	if !registerAuto {
		result = db.Where("node_userdata = ?", user_data).First(&node)
	} else {
		result = db.Where("node_userdata = ?", user_data).Preload("RegisterTable").First(&node)
	}
	return node, result.Error
}

//获取所有信息,如果registerAuto为true则自动推断设备下面的register
func GetAllNode(db *gorm.DB, registerAuto bool) ([]NodeTable, error) {
	var nodes []NodeTable
	var result *gorm.DB
	if !registerAuto {
		result = db.Find(&nodes)
	} else {
		result = db.Preload("RegisterTable").Find(&nodes)
	}
	return nodes, result.Error
}

// //根据device_userdata获取个数
// func GetNodesByDeviceUser(device_userdata string) ([]NodeTable, error) {
// 	var nodes []NodeTable
// 	var result *gorm.DB
// 	result = DB.Where("device_userdata = ?", device_userdata).Find(&nodes)
// 	return nodes, result.Error
// }

//更新UpNodePara的数据 (单个数据)
func (node *NodeTable) UpNodePara(db *gorm.DB, para string, status interface{}) error {
	return db.Model(&node).Update(para, status).Error
}

//更新UpNodeParas的数据 (多个数据)
func (node *NodeTable) UpNodeParas(db *gorm.DB, paras map[string]interface{}) error {
	return db.Model(&node).Updates(paras).Error
}
