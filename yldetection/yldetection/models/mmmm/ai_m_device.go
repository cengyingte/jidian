package mmmm

type Device_Type string

const (
	DeviceType_TONGXINGUANLIJI_PMC_1380 Device_Type = "PMC_1380"
	DeviceType_PLC_OMR_CJ2M             Device_Type = "PLC_OMR_CJ2M"

	PLC_XIMENZI_SNAP7     Device_Type = "PLC_XIMENZI_SNAP7"
	RS485_DEVICE          Device_Type = "RS485_DEVICE"
	RS485_OVER_TCP_DEVICE Device_Type = "RS485_OVER_TCP_DEVICE"
	RS485_OVER_UDP_DEVICE Device_Type = "RS485_OVER_UDP_DEVICE"
	RS485_DLT645_DEVICE   Device_Type = "RS485_DLT645_DEVICE"

	MODBUSTCP_TESHU Device_Type = "MODBUSTCP_TESHU"
)

type AiDeviceType struct {
	DeviceEnable bool `gorm:"column:ai_device_type_enable"  json:"ai_device_type_enable"` //是否启用

	DeviceDescription string      `gorm:"column:ai_device_type_description"  json:"ai_device_type_description"` // 设备描述
	DeviceUserdata    string      `gorm:"column:ai_device_type_userdata"  json:"ai_device_type_userdata"`       // 设备用户信息
	DeviceType        Device_Type `gorm:"column:ai_device_type_type"  json:"ai_device_type_type"`               // 设备用户类型

	DeviceOpcUrl string `gorm:"column:ai_device_type_opc_url"  json:"ai_device_type_opc_url"` // opc的url

	DeviceSitesIp   string `gorm:"column:ai_device_type_sites_ip"  json:"ai_device_type_sites_ip"`     // 配置的IP
	DeviceSitesPort uint16 `gorm:"column:ai_device_type_sites_port"  json:"ai_device_type_sites_port"` // 配置的端口
	DeviceUart      string `gorm:"column:ai_device_type_uart"  json:"ai_device_type_uart"`             // 串口号码
	DeviceBaud      int    `gorm:"column:ai_device_type_baud"  json:"ai_device_type_baud"`             // 串口波特率

	DeviceMaxCache int `gorm:"column:ai_device_type_max_cache"  json:"ai_device_type_max_cache"` // max_cache最大缓存数
	DeviceTimeout  int `gorm:"column:ai_device_type_timeout"  json:"ai_device_type_timeout"`     // 读取间隔

	DeviceRack string `gorm:"column:ai_device_type_rack"  json:"ai_device_type_rack"` // plc机架号
	DeviceSlot uint16 `gorm:"column:ai_device_type_slot"  json:"ai_device_type_slot"` // plc插槽号
}
