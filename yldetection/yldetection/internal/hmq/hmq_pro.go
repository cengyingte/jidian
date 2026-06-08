package hmq

import (
	"fmt"
	"yldetection/internal/noqM"
	"yldetection/user/globe"

	"gitee.com/wulalade/hwpack/loglog"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// 初始化一些变量
var readMsg ConfigRead

// 对接华为平台接口
var device1 DeviceMsg = new(DeviceMsgOptions)

// 读取INI配置文件
func InitConfigRead(o *ConfigRead) bool {

	// o.sslUrl = models.Read_table(models.MQTT_SETCTION, models.Ssl_Url_KEY)
	// o.clientId = models.Read_table(models.MQTT_SETCTION, models.CLIENT_ID_KEY)
	// o.userName = models.Read_table(models.MQTT_SETCTION, models.User_Name_KEY)
	// o.passWord = models.Read_table(models.MQTT_SETCTION, models.Pass_Word_KEY)
	// o.pemAdd = models.Read_table(models.MQTT_SETCTION, models.Pem_Address_KEY)

	// _, parkNo, _ := globe.GetDeviceParas()
	_, o.sslUrl, o.clientId, o.userName, o.passWord = globe.GetMqttParas()
	// /waterpump/cmd/{parkNo}/{imei}
	// /waterpump/data/{parkNo}/{imei}
	o.subAdd = fmt.Sprintf("/luxunxiaozhan/cmd/%s/%s", "00", o.clientId)
	o.pubAdd = fmt.Sprintf("/luxunxiaozhan/data/%s/%s", "00", o.clientId)
	loglog.Handler.Info("sub : %s", o.subAdd)
	loglog.Handler.Info("pub : %s", o.pubAdd)
	fmt.Println(*o)
	return true
}

// pub客户端与服务端断连后，触发重连机制
func onPubConnectionLost_1(client mqtt.Client, err error) {
	loglog.Handler.Info("mqtt1 on pub connect lost, try to reconnect")
	//fmt.Println("on pub connect lost, try to reconnect")
	LoopConnect(client)
	client.Subscribe(readMsg.subAdd, 0, onReceived)
}

// 初始化外部通信
func InitMQTTCommunication(config *ConfigRead) bool {
	var ret bool
	if config.pemAdd != "" {
		if ret = device1.GetPemTlsConfig(config.pemAdd); !ret {
			loglog.Handler.Error("GetPemTlsConfig is error")
			return false
		}
	}

	device1.SettingConnectMsg(config.sslUrl, config.clientId, config.userName, config.passWord)

	device1.SettingPubaddr(config.pubAdd)
	device1.SettingSubaddr(config.subAdd)

	device1.SettingLostCallback(onPubConnectionLost_1)
	device1.SettingRecCallback(onReceived)

	if ret = device1.StartConnect(); !ret {
		//fmt.Println("StartConnect is error")
		loglog.Handler.Error("on pub connect lost, try to reconnect")
		return false
	}

	return true
}

func Run() {

	onoff, _, _, _, _ := globe.GetMqttParas()
	if !onoff {
		return
	}

	//初始化配置项
	InitConfigRead(&readMsg)
	//外部通信
	InitMQTTCommunication(&readMsg)

	plat_chan := noqM.GetChan(noqM.PLATFORM_SEND)
	defer noqM.DelChan(noqM.PLATFORM_SEND, plat_chan)
	err_count := 0
	for {
		value, ok := <-plat_chan
		if ok {
			value.Result <- nil
			if s, ok := value.Obj.([]byte); ok {
				//loglog.Handler.Info("PublishMsg : %s", s)
				//fmt.Printf("mqtt1 PublishMsg : %s\n", s)
				ok = device1.PublishMsg(s)
				// fmt.Printf("mqtt1 PublishMsg %v : %s\n", ok, string(s))
				// loglog.Handler.Info("mqtt1 PublishMsg %v : %s", ok, string(s))
				// if len(s) > 256 {
				// 	//loglog.Handler.Info("mqtt1 PublishMsg %v ", ok)
				// } else {
				loglog.Handler.Info("mqtt1 PublishMsg %v : %s", ok, string(s))
				// }
				if !ok {
					err_count++
				} else {
					err_count = 0
				}
				if err_count > 10 {
					// go gps.RebootWire()
					err_count = 0
				}
			} else {
				loglog.Handler.Info("mqtt1 PublishMsg %v : %s", ok, string(s))
			}
			// device1.PublishMsg(value.Obj)
		}
	}

}
