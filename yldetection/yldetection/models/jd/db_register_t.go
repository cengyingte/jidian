package jd

import (
	"time"

	"gorm.io/gorm"
)

// 寄存器表
type RegisterTable struct {

	// 表字段
	gorm.Model
	// UserModel

	Enable bool //是否启用

	// RegisterName        string `json:"register_name"`                         // 寄存器名
	RegisterDescription string `json:"register_description"`           // 寄存器描述
	RegisterUserdata    string `json:"register_userdata" gorm:"index"` // 寄存器用户信息(唯一)

	RegisterType Register_Type `json:"register_type"` // 寄存器类型

	MaxRawValue int `json:"max_rawValue"` //
	MinRawValue int `json:"min_rawValue"` //
	MaxValue    int `json:"max_value"`    //
	MinValue    int `json:"min_value"`    //

	// ModbusId uint8 `json:"modbus_id"` // modbus的id序列号
	ModbusId string `json:"modbus_id"` // modbus的id序列号

	// RegName Reg_Name `json:"reg_name"` // 寄存器选择类型
	RegName  string       `json:"reg_name"`  // 寄存器选择类型
	RegType  string       `json:"reg_type"`  // 寄存器表格里的
	DataType Reg_DataType `json:"data_type"` // 寄存器表格里的

	RegisterIndex int `json:"register_index"` // 寄存器起点
	// RegisterIndex uint `json:"register_index"` // 寄存器起点
	// RegisterIndex  uint64 `json:"register_index"`   // 寄存器起点
	RegisterNum    int `json:"register_num"`     // 寄存器个数
	RegisterBit    int `json:"register_bit"`     // 寄存器第几bit
	RegisterBitNum int `json:"register_bit_num"` // 寄存器bit拼包

	// RegisterUnit  string         `json:"register_unit"`  // 寄存器单位
	RegisterCycle int            `json:"register_cycle"` // 寄存器周期 ms为单位
	LastReadTime  time.Time      `gorm:"-"`              //上一次读取的时间
	RegisterLimit Register_LIMIT `json:"register_limit"` // 寄存器权限
	// RegisterLimit int `json:"register_limit"` // 寄存器权限

	// ScalingFactor string `json:"scaling_factor"` // 比例因子
	Deadband string `json:"deadband"` // 死区
	// DataId        string `json:"data_id"`        // dataID
	DataId int `json:"data_id"` // dataID

	// DataBool    bool    `json:"data_bool"`
	DataInt     int     `json:"data_int"`                               //保存值的地址
	Datafloat32 float32 `json:"datafloat32" gorm:"type:decimal(10,4);"` //保存值的地址

	Negation bool `json:"negation"` //是否取反
	//连接两个数据库的链接
	// DeviceTable uint `gorm:"index:device_table"` //对应device的id
	// NodeTable   uint `gorm:"index:node_table"`   //对应register的id
	DeviceUserdata   string `gorm:"index:device_userdata"`   //是在哪个设备下
	NodeUserdata     string `gorm:"index:node_userdata"`     //所属设备
	PlatformUserdata string `gorm:"index:platform_userdata"` //所属类型
	//设备类型
	//数据类型
	// DeviceTable string `gorm:"index:device_table"` //对应device的id
	// NodeTable   string `gorm:"index:node_table"`   //对应register的id
}

// 新建
func (register *RegisterTable) Create(db *gorm.DB) (uint, error) {
	if err := db.Create(register).Error; err != nil {
		return 0, err
	}
	return register.ID, nil
}

// 删除
func (register *RegisterTable) Delete(db *gorm.DB) (uint, error) {
	err := db.Where("id = ?", register.ID).Unscoped().Delete(&RegisterTable{}).Error
	return register.ID, err
}

// 更新UpRegisterPara的数据 (单个数据)
func (register *RegisterTable) UpRegisterPara(db *gorm.DB, para string, status interface{}) error {
	return db.Model(&register).Update(para, status).Error
}

// 更新UpRegisterParas的数据 (多个数据)
func (register *RegisterTable) UpRegisterParas(db *gorm.DB, paras map[string]interface{}) error {
	return db.Model(&register).Updates(paras).Error
}

// 根据id获取设备下面的信息
func GetRegisterById(db *gorm.DB, id uint) (RegisterTable, error) {
	var reg RegisterTable
	result := db.First(&reg, id)
	return reg, result.Error
}

// 根据user_data获取设备下面的信息
func GetRegisterByUser(db *gorm.DB, user_data string) (RegisterTable, error) {
	var reg RegisterTable
	result := db.Where("register_userdata = ?", user_data).First(&reg)
	return reg, result.Error
}

// 根据node_userdata获取个数
func GetRegisterCountByNodeUser(db *gorm.DB, node_userdata string) int64 {
	var total int64
	dbChain := db.Model(&RegisterTable{}).Select([]string{
		"id"})
	if node_userdata != "" {
		dbChain = dbChain.Where("node_userdata = ?", node_userdata)
	}
	dbChain.Count(&total)
	return total
}

func GetRegisterByDeviceUserAll(db *gorm.DB, device_userdata string) ([]RegisterTable, int64) {
	var (
		results []RegisterTable
		total   int64
	)
	dbChain := db

	dbChain = dbChain.Model(&RegisterTable{})
	if device_userdata != "" {
		dbChain = dbChain.Where("device_userdata = ?", device_userdata)
	}
	dbChain.Count(&total)
	// 查询记录
	dbChain.Find(&results)
	return results, total
}

func GetRegisterByNodeUserAll(db *gorm.DB, node_userdata string) ([]RegisterTable, int64) {
	var (
		results []RegisterTable
		total   int64
	)
	dbChain := db

	dbChain = dbChain.Model(&RegisterTable{})
	if node_userdata != "" {
		dbChain = dbChain.Where("node_userdata = ?", node_userdata)
	}
	dbChain.Count(&total)
	// 查询记录
	dbChain.Find(&results)
	return results, total
}

// 分页获取数据
func GetRegisterByNodeUser(db *gorm.DB, node_userdata string, page, pageSize int) ([]RegisterTable, int64) {
	var (
		results []RegisterTable
		total   int64
	)
	dbChain := db

	dbChain = dbChain.Model(&RegisterTable{})
	if node_userdata != "" {
		dbChain = dbChain.Where("node_userdata = ?", node_userdata)
	}
	dbChain.Count(&total)
	// 查询记录
	dbChain.Limit(pageSize).Offset((page - 1) * pageSize).Find(&results)
	return results, total
}

// GetRegisterByNodeUserAndPlatform 获取寄存器数据
func GetRegisterByNodeUserAndPlatform(db *gorm.DB, node_userdata string, platform_userdata string) (RegisterTable, error) {

	var reg RegisterTable

	result := db.Where("node_userdata = ? and platform_userdata = ?", node_userdata, platform_userdata).First(&reg)

	return reg, result.Error
}

func GetRegisterByPlatformUserdataAll(db *gorm.DB, platform_userdata string) ([]RegisterTable, int64) {
	var (
		results []RegisterTable
		total   int64
	)
	dbChain := db

	dbChain = dbChain.Model(&RegisterTable{})
	if platform_userdata != "" {
		dbChain = dbChain.Where("platform_userdata = ?", platform_userdata)
	}
	dbChain.Count(&total)
	// 查询记录
	dbChain.Find(&results)
	return results, total
}

func GetRegisterLastUpdatedByNodeUser(db *gorm.DB, node_userdata string) (*RegisterTable, error) {
	var result RegisterTable
	dbChain := db.Model(&RegisterTable{}).Select([]string{
		"id", "updated_at", "node_userdata"})
	if node_userdata != "" {
		dbChain = dbChain.Where("node_userdata = ?", node_userdata)
	}
	err := dbChain.Order("updated_at desc").First(&result).Error
	return &result, err
}
