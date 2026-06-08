package models

import (
	"encoding/json"
	"strings"

	"gorm.io/gorm"
)

// 平台显示的信息
type PlatformTable struct {

	// 表字段
	gorm.Model

	// Enable bool //是否启用

	PlatformDescription string `json:"platform_description"`           // 设备描述
	PlatformUserdata    string `json:"platform_userdata" gorm:"index"` // 设备用户信息

	MapOneToOne string `json:"map_one_to_one"`
	FormIndex   string `json:"form_index"`
	UpStatus    string `json:"up_status"` //上报的标识符

	Unit string `json:"unit"` // 单位
	// Factor float32 `json:"factor"` // 系数 不配置默认为1
	Factor        float64         `json:"factor"`                                                                                           // 系数 不配置默认为1
	Operate       int             `json:"operate"`                                                                                          //后处理操作                                                                                     // 后处理操作
	RegisterTable []RegisterTable `gorm:"FOREIGNKEY:PlatformUserdata;ASSOCIATION_FOREIGNKEY:PlatformUserdata;references:platform_userdata"` //寄存器表
	//NodeTable []NodeTable `gorm:"FOREIGNKEY:PlatformUserdata;ASSOCIATION_FOREIGNKEY:PlatformUserdata;references:platform_userdata"` //节点表

}

// 新建
func (platform *PlatformTable) Create() (uint, error) {
	if err := DB.Create(platform).Error; err != nil {
		return 0, err
	}
	return platform.ID, nil
}

// 删除
func (platform *PlatformTable) Delete() (uint, error) {
	err := DB.Where("id = ?", platform.ID).Unscoped().Delete(&PlatformTable{}).Error
	return platform.ID, err
}

// 更新UpPlatformPara的数据 (单个数据)
func (platform *PlatformTable) UpPlatformPara(para string, status interface{}) error {
	return DB.Model(&platform).Update(para, status).Error
}

// 更新UpPlatformParas的数据 (多个数据)
func (platform *PlatformTable) UpPlatformParas(paras map[string]interface{}) error {
	return DB.Model(&platform).Updates(paras).Error
}

// 根据ID获取节点下面的信息,如果nodeAuto为true则自动推断设备下面的node
func GetPlatformByID(id uint, regAuto bool) (PlatformTable, error) {
	var platform PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = DB.First(&platform, id)
	} else {
		result = DB.Preload("RegisterTable").First(&platform, id)
	}
	return platform, result.Error
}

func GetPlatformByUser(user_data string, regAuto bool) (PlatformTable, error) {
	var platformTable PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = DB.Where("platform_userdata = ?", user_data).First(&platformTable)
	} else {
		result = DB.Preload("RegisterTable").Where("platform_userdata = ?", user_data).First(&platformTable)
	}
	// result = DB.Where("platform_userdata = ?", user_data).First(&platformTable)

	return platformTable, result.Error
}

func GetPlatformByDescription(description string) (string, error) {
	var platformTable PlatformTable
	var result *gorm.DB

	result = DB.Where("platform_description = ?", description).First(&platformTable)

	// result = DB.Where("platform_userdata = ?", user_data).First(&platformTable)

	return platformTable.PlatformUserdata, result.Error
}

func Create_Platform(platform_description, platform_userdata, form_index string, up_status string, paras map[string]string) {
	var platform PlatformTable
	platform.PlatformDescription = platform_description
	// platform.PlatformUserdata = platform_userdata
	platform.PlatformUserdata = strings.ToUpper(platform_userdata)
	platform.FormIndex = form_index
	map_onetoone_str, _ := json.Marshal(paras)
	platform.MapOneToOne = string(map_onetoone_str)
	// platform.UpStatus = strings.ToUpper(up_status)
	platform.UpStatus = up_status
	platform.Create()
}

func Create_Platform_V2(
	platform_description, platform_userdata, form_index string,
	up_status string, paras map[string]string,
	unit string, factor float64) {
	var platform PlatformTable
	platform.PlatformDescription = platform_description
	// platform.PlatformUserdata = platform_userdata
	platform.PlatformUserdata = strings.ToUpper(platform_userdata)
	platform.FormIndex = form_index
	map_onetoone_str, _ := json.Marshal(paras)
	platform.MapOneToOne = string(map_onetoone_str)
	// platform.UpStatus = strings.ToUpper(up_status)
	platform.UpStatus = up_status
	platform.Unit = unit
	platform.Factor = factor
	platform.Create()
}

// func DecodeCmd(date []byte, b interface{}) error {
// 	err := json.Unmarshal(date, b)
// 	return err
// }

// func EncodeCmd(b interface{}) ([]byte, error) {
// 	return json.Marshal(b)
// }

// //根据user_data获取设备下面的信息,如果nodeAuto,nodeAuto为true则自动推断设备下面的node
// func GetPlatformByUser(user_data string, nodeAuto bool) (PlatformTable, error) {
// 	var platform PlatformTable
// 	var result *gorm.DB
// 	if !nodeAuto {
// 		result = DB.Where("node_userdata = ?", user_data).First(&platform)
// 	} else {
// 		result = DB.Where("node_userdata = ?", user_data).Preload("NodeTable").First(&platform)
// 	}
// 	return platform, result.Error
// }

// 获取所有信息,如果nodeAuto为true则自动推断设备下面的register
func GetAllPlatform(regAuto bool) ([]PlatformTable, error) {
	var platforms []PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = DB.Find(&platforms)
	} else {
		result = DB.Preload("RegisterTable").Find(&platforms)
	}
	return platforms, result.Error
}
