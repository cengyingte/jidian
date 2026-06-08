package mmmm

import "encoding/json"

type AiNodeType struct {
	NodeEnable bool `gorm:"column:ai_node_type_enable"  json:"ai_node_type_enable"` //是否启用

	NodeDescription string `gorm:"column:ai_node_type_description"  json:"ai_node_type_description"` // 节点描述
	NodeUserdata    string `gorm:"column:ai_node_type_userdata"  json:"ai_node_type_userdata"`       // 节点用户信息

	NodeModbusId string `gorm:"column:ai_node_type_modbus_id"  json:"ai_node_type_modbus_id"` // modbus的id序列号
	// NodeFormIndex string `gorm:"column:ai_node_type_form_index"  json:"ai_node_type_form_index"` // 设备类型所属 考虑去掉 和code冲突

	// NodeChannelNumber string `gorm:"column:ai_node_type_channel_number"  json:"ai_node_type_channel_number"` // 通道号
	// NodeCommId        int    `gorm:"column:ai_node_type_comm_id"  json:"ai_node_type_comm_id"`               // 通信id

	NodeMapOneToOne string `gorm:"column:ai_node_type_map_one_to_one;comment:node映射关系" json:"ai_node_type_map_one_to_one"` //映射关系 映射关系
}

type Register_Type string

const (
	RegisterType_None    Register_Type = ""        //未设置
	RegisterType_IODisc  Register_Type = "IODisc"  //按位
	RegisterType_IOByte  Register_Type = "IOByte"  //按byte 无符号
	RegisterType_IOChar  Register_Type = "IOChar"  //按byte 有符号
	RegisterType_IOWord  Register_Type = "IOWord"  //2个字节(1 BYTE) 无符号
	RegisterType_IOShort Register_Type = "IOShort" //2个字节(2 BYTE) 有符号
	RegisterType_IODWord Register_Type = "IODWord" //4个字节(4 BYTE)
	RegisterType_IOFloat Register_Type = "IOFloat" //4个字节(4 BYTE) 0x00
	RegisterType_IOLong  Register_Type = "IOLong"  //4个字节(4 BYTE) 0x00

	RegisterType_IOAnyByte Register_Type = "IOAnyByte" //按byte 无符号 任意的数量
)

type Reg_DataType string

const (
	RegDataType_None  Reg_DataType = ""      //
	RegDataType_BIT   Reg_DataType = "BIT"   //1bit
	RegDataType_BYTE  Reg_DataType = "BYTE"  //1个字节
	RegDataType_SHORT Reg_DataType = "SHORT" //2个字节
	RegDataType_FLOAT Reg_DataType = "FLOAT" //4个字节 浮点
	RegDataType_LONG  Reg_DataType = "LONG"  //4个字节

	RegDataType_AnyByte Reg_DataType = "AnyByte" //任意的数量
)

type Register_LIMIT int

const (
	Register_LIMIT_READ           Register_LIMIT = 1 //读
	Register_LIMIT_WRITE          Register_LIMIT = 2 //写
	Register_LIMIT_READ_AND_WRITE Register_LIMIT = 3 //读写
)

type AiNodeTypeMapOneToOne struct {
	Key     int    //key值
	Remarks string //说明 `json:"register_description"` 需要根据这个和node结合生成一个唯一的数据
	Value   string //名字  `json:"register_userdata"`   需要根据这个和node结合生成一个唯一的数据

	// MaxRawValue int `json:"max_rawValue"` //暂无
	// MinRawValue int `json:"min_rawValue"` //暂无
	// MaxValue    int `json:"max_value"`    //暂无
	// MinValue    int `json:"min_value"`    //暂无

	ModbusId string `json:"modbus_id"` // modbus的id序列号

	RegName string `json:"reg_name"` // 寄存器选择类型 c10f //HR 那些
	RegType string `json:"reg_type"` // 寄存器表格里的  大部分情况下无用

	RegisterType Register_Type `json:"register_type"` // 寄存器类型
	DataType     Reg_DataType  `json:"data_type"`     // 寄存器表格里的

	RegisterIndex  int `json:"register_index"`   // 寄存器起点
	RegisterNum    int `json:"register_num"`     // 寄存器个数
	RegisterBit    int `json:"register_bit"`     // 寄存器第几bit
	RegisterBitNum int `json:"register_bit_num"` // 寄存器bit拼包

	RegisterCycle int            `json:"register_cycle"` // 寄存器周期 ms为单位
	RegisterLimit Register_LIMIT `json:"register_limit"` // 寄存器权限

	// Deadband string `json:"deadband"` // 死区
	// DataId   int    `json:"data_id"`  // dataID

	Negation bool `json:"negation"` //是否取反

	//platform相关
	// PlatformDescription string  `json:"platform_description"` // 平台描述
	// PlatformUserdata    string  `json:"platform_userdata"`    // 平台用户信息
	MapOneToOne string `json:"map_one_to_one"`
	UpStatus    string `json:"up_status"` //上报的标识符
	Unit        string `json:"unit"`      // 单位
	// Factor      float32 `json:"factor"`    // 系数 不配置默认为1
	Factor float64 `json:"factor"` // 系数 不配置默认为1

	Disable bool //是否关闭,关闭后不处理该函数相关
}

func (o *AiNodeType) SetNode(aiNodeTypeMapOneToOne []AiNodeTypeMapOneToOne) {
	mbyte, err := json.Marshal(aiNodeTypeMapOneToOne)
	if err == nil {
		o.NodeMapOneToOne = string(mbyte)
	}
}

func (o *AiNodeType) GetNode() (aiNodeTypeMapOneToOne []AiNodeTypeMapOneToOne) {
	json.Unmarshal([]byte(o.NodeMapOneToOne), &aiNodeTypeMapOneToOne)
	return
}
