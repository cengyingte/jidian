package globe

import "sync"

type GlobleT struct {
	Group  string `json:"group"`
	ParkNo string `json:"parkNo"`
	Imei   string `json:"imei"`

	MqttUrl      string `json:"mqtt_url"`
	MqttClientId string `json:"mqtt_clientId"`
	MqttUser     string `json:"mqtt_user"`
	MqttPass     string `json:"mqtt_pass"`

	m sync.RWMutex
}

var Globle GlobleT

func GetGroup() (group string) {
	Globle.m.RLock()
	defer Globle.m.RUnlock()
	group = Globle.Group
	return
}

func GetParkNo() (parkNo string) {
	Globle.m.RLock()
	defer Globle.m.RUnlock()
	parkNo = Globle.ParkNo
	return
}

func GetImei() (imei string) {
	Globle.m.RLock()
	defer Globle.m.RUnlock()
	imei = Globle.Imei
	return
}

func GetDeviceParas() (group, parkNo, imei string) {
	Globle.m.RLock()
	defer Globle.m.RUnlock()
	group = Globle.Group
	parkNo = Globle.ParkNo
	imei = Globle.Imei
	return
}
func SetDeviceParas(group, parkNo, imei string) {
	Globle.m.Lock()
	defer Globle.m.Unlock()
	Globle.Group = group
	Globle.ParkNo = parkNo
	Globle.Imei = imei
}

func GetMqttParas() (mqtturl, mqttclient, mqttuser, mqttpass string) {
	Globle.m.RLock()
	defer Globle.m.RUnlock()
	mqtturl = Globle.MqttUrl
	mqttclient = Globle.MqttClientId
	mqttuser = Globle.MqttUser
	mqttpass = Globle.MqttPass
	return
}

func SetMqttParas(mqtturl, mqttclient, mqttuser, mqttpass string) {
	Globle.m.Lock()
	defer Globle.m.Unlock()
	Globle.MqttUrl = mqtturl
	Globle.MqttClientId = mqttclient
	Globle.MqttUser = mqttuser
	Globle.MqttPass = mqttpass
}
