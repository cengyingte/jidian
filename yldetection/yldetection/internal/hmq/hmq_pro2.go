package hmq

import (
	"fmt"
	"yldetection/internal/noqM"

	"gitee.com/wulalade/hwpack/loglog"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// 初始化一些变量
var readMsg2 ConfigRead

// 对接华为平台接口
var device2 DeviceMsg = new(DeviceMsgOptions)

// 读取INI配置文件
func InitConfigRead2(o *ConfigRead) bool {

	// o.sslUrl = models.Read_table(models.MQTT_SETCTION2, models.Ssl_Url_KEY)
	// o.clientId = models.Read_table(models.MQTT_SETCTION2, models.CLIENT_ID_KEY)
	// o.userName = models.Read_table(models.MQTT_SETCTION2, models.User_Name_KEY)
	// o.passWord = models.Read_table(models.MQTT_SETCTION2, models.Pass_Word_KEY)
	// o.pemAdd = models.Read_table(models.MQTT_SETCTION2, models.Pem_Address_KEY)

	o.subAdd = "topic_" + o.clientId + "_ctrl"
	o.pubAdd = "topic_" + o.clientId + "_status"

	return true
}

// pub客户端与服务端断连后，触发重连机制
func onPubConnectionLost_2(client mqtt.Client, err error) {
	loglog.Handler.Info("mqtt2 on pub connect lost, try to reconnect")
	//fmt.Println("on pub connect lost, try to reconnect")
	LoopConnect(client)
	client.Subscribe(readMsg2.subAdd, 0, onReceived)
}

// 初始化外部通信
func InitMQTTCommunication2(config *ConfigRead) bool {
	var ret bool
	if config.pemAdd != "" {
		if ret = device2.GetPemTlsConfig(config.pemAdd); !ret {
			loglog.Handler.Error("GetPemTlsConfig is error")
			return false
		}
	}

	device2.SettingConnectMsg(config.sslUrl, config.clientId, config.userName, config.passWord)

	device2.SettingPubaddr(config.pubAdd)
	device2.SettingSubaddr(config.subAdd)

	device2.SettingLostCallback(onPubConnectionLost_2)
	device2.SettingRecCallback(onReceived)

	if ret = device2.StartConnect(); !ret {
		//fmt.Println("StartConnect is error")
		loglog.Handler.Error("on pub connect lost, try to reconnect")
		return false
	}

	return true
}

func Run2() {

	//初始化配置项
	InitConfigRead2(&readMsg2)
	//外部通信
	InitMQTTCommunication2(&readMsg2)

	plat_chan := noqM.GetChan(noqM.PLATFORM_SEND)
	defer noqM.DelChan(noqM.PLATFORM_SEND, plat_chan)
	for {
		value, ok := <-plat_chan
		if ok {
			value.Result <- nil
			if s, ok := value.Obj.(string); ok {
				//loglog.Handler.Info("PublishMsg : %s", s)
				//fmt.Printf("mqtt2 PublishMsg : %s\n", s)
				ok = device2.PublishMsg(s)
				fmt.Printf("mqtt2 PublishMsg %v : %s\n", ok, s)
			}
		}
	}

}
