package jd

import (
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
	Factor  float64 `json:"factor"` // 系数 不配置默认为1
	Operate int     `json:"operate"`

	RegisterTable []RegisterTable `gorm:"FOREIGNKEY:PlatformUserdata;ASSOCIATION_FOREIGNKEY:PlatformUserdata;references:platform_userdata"` //寄存器表
	//NodeTable []NodeTable `gorm:"FOREIGNKEY:PlatformUserdata;ASSOCIATION_FOREIGNKEY:PlatformUserdata;references:platform_userdata"` //节点表

}

// 新建
// func (platform *PlatformTable) Create(db *gorm.DB) (uint, error) {
// 	if err := db.Create(platform).Error; err != nil {
// 		return 0, err
// 	}
// 	return platform.ID, nil
// }

func (platform *PlatformTable) Create(db *gorm.DB) (uint, error) {
	// 使用事务来确保操作的原子性
	tx := db.Begin()

	// 如果事务开始失败，直接返回错误
	if tx.Error != nil {
		return 0, tx.Error
	}

	// 执行插入操作
	if err := tx.Create(platform).Error; err != nil {
		// 如果插入失败，回滚事务
		tx.Rollback()
		return 0, err
	}

	// 提交事务，确保数据已经成功写入
	if err := tx.Commit().Error; err != nil {
		// 提交失败，回滚事务
		tx.Rollback()
		return 0, err
	}

	// 返回平台的ID，表示创建成功
	return platform.ID, nil
}

// 删除
func (platform *PlatformTable) Delete(db *gorm.DB) (uint, error) {
	err := db.Where("id = ?", platform.ID).Unscoped().Delete(&PlatformTable{}).Error
	return platform.ID, err
}

// 更新UpPlatformPara的数据 (单个数据)
func (platform *PlatformTable) UpPlatformPara(db *gorm.DB, para string, status interface{}) error {
	return db.Model(&platform).Update(para, status).Error
}

// 更新UpPlatformParas的数据 (多个数据)
func (platform *PlatformTable) UpPlatformParas(db *gorm.DB, paras map[string]interface{}) error {
	return db.Model(&platform).Updates(paras).Error
}

// 根据ID获取节点下面的信息,如果nodeAuto为true则自动推断设备下面的node
func GetPlatformByID(db *gorm.DB, id uint, regAuto bool) (PlatformTable, error) {
	var platform PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = db.First(&platform, id)
	} else {
		result = db.Preload("RegisterTable").First(&platform, id)
	}
	return platform, result.Error
}

func GetPlatformByUser(db *gorm.DB, user_data string, regAuto bool) (PlatformTable, error) {
	var platformTable PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = db.Where("platform_userdata = ?", user_data).First(&platformTable)
	} else {
		result = db.Preload("RegisterTable").Where("platform_userdata = ?", user_data).First(&platformTable)
	}
	// result = DB.Where("platform_userdata = ?", user_data).First(&platformTable)

	return platformTable, result.Error
}

func GetPlatformByDescription(db *gorm.DB, description string) (string, error) {
	var platformTable PlatformTable

	result := db.Where("platform_description = ?", description).First(&platformTable)

	// result = DB.Where("platform_userdata = ?", user_data).First(&platformTable)

	return platformTable.PlatformUserdata, result.Error
}

// func Create_Platform(db *gorm.DB, platform_description, platform_userdata, form_index string, up_status string, paras map[string]string) {
// 	var platform PlatformTable
// 	platform.PlatformDescription = platform_description
// 	// platform.PlatformUserdata = platform_userdata
// 	platform.PlatformUserdata = strings.ToUpper(platform_userdata)
// 	platform.FormIndex = form_index
// 	map_onetoone_str, _ := json.Marshal(paras)
// 	platform.MapOneToOne = string(map_onetoone_str)
// 	// platform.UpStatus = strings.ToUpper(up_status)
// 	platform.UpStatus = up_status
// 	platform.Create(db)
// }

// func Create_Platform_V2(
// 	db *gorm.DB,
// 	platform_description, platform_userdata, form_index string,
// 	up_status string, paras map[string]string,
// 	unit string, factor float32) {
// 	var platform PlatformTable
// 	platform.PlatformDescription = platform_description
// 	// platform.PlatformUserdata = platform_userdata
// 	platform.PlatformUserdata = strings.ToUpper(platform_userdata)
// 	platform.FormIndex = form_index
// 	map_onetoone_str, _ := json.Marshal(paras)
// 	platform.MapOneToOne = string(map_onetoone_str)
// 	// platform.UpStatus = strings.ToUpper(up_status)
// 	platform.UpStatus = up_status
// 	platform.Unit = unit
// 	platform.Factor = factor
// 	platform.Create(db)
// }

func Create_Platform_V3(
	db *gorm.DB,
	platform_description, platform_userdata, form_index string,
	up_status string, paras string,
	unit string, factor float64) error {
	var platform PlatformTable
	platform.PlatformDescription = platform_description
	// platform.PlatformUserdata = platform_userdata
	platform.PlatformUserdata = strings.ToUpper(platform_userdata)
	platform.FormIndex = form_index
	if !strings.HasPrefix(paras, "{") || !strings.HasSuffix(paras, "}") {
		paras = "{}"
	}
	platform.MapOneToOne = paras
	// platform.UpStatus = strings.ToUpper(up_status)
	platform.UpStatus = up_status
	platform.Unit = unit
	platform.Factor = factor
	_, err := platform.Create(db)
	return err
}

// 获取所有信息,如果nodeAuto为true则自动推断设备下面的register
func GetAllPlatform(db *gorm.DB, regAuto bool) ([]PlatformTable, error) {
	var platforms []PlatformTable
	var result *gorm.DB
	if !regAuto {
		result = db.Find(&platforms)
	} else {
		result = db.Preload("RegisterTable").Find(&platforms)
	}
	return platforms, result.Error
}
