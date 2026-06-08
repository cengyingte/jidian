package jd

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
