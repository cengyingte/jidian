package mmmm

type AiDataType struct {
	MqttSwitch bool `gorm:"column:ai_data_type_mqtt_switch;comment:mqtt推送开关" json:"ai_data_type_mqtt_switch"` // mqtt推送开关
}
