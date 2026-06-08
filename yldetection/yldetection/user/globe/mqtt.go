package globe

func GetMqttParas() (mqttswitch bool, mqtturl, mqttclient, mqttuser, mqttpass string) {
	Globe.m.RLock()
	defer Globe.m.RUnlock()
	mqttswitch = Globe.platInfo.Mqtt_Switch
	mqtturl = Globe.platInfo.Mqtt_sslUrl
	mqttclient = Globe.platInfo.Mqtt_clientId
	mqttuser = Globe.platInfo.Mqtt_userName
	mqttpass = Globe.platInfo.Mqtt_passWord
	return
}

func GetMqttSwitch() bool {
	Globe.m.RLock()
	defer Globe.m.RUnlock()

	return Globe.platInfo.Mqtt_Switch
}

func GeMqttSslUrl() string {
	Globe.m.RLock()
	defer Globe.m.RUnlock()

	return Globe.platInfo.Mqtt_sslUrl
}

func GetMqttClientId() string {
	Globe.m.RLock()
	defer Globe.m.RUnlock()

	return Globe.platInfo.Mqtt_clientId
}

func GetMqttUserName() string {
	Globe.m.RLock()
	defer Globe.m.RUnlock()

	return Globe.platInfo.Mqtt_userName
}

func GetMqttPassWord() string {
	Globe.m.RLock()
	defer Globe.m.RUnlock()

	return Globe.platInfo.Mqtt_passWord
}
