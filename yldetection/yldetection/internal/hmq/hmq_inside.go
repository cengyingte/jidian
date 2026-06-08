package hmq

import (
	"yldetection/internal/noqM"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type ConfigRead struct {
	sslUrl   string //
	clientId string
	userName string
	passWord string
	pemAdd   string //证书地址

	pubAdd string
	subAdd string
}

// 接收回调事件
func onReceived(client mqtt.Client, message mqtt.Message) {
	//fmt.Println("message.Payload : ", string(message.Payload()))
	//fmt.Println("message.Payload : ", message.Payload())
	// data, err := hProtocol.ResolutionReceived(message.Payload())
	// if err == nil {
	// 	fmt.Printf("message.data : %v\n", data)
	// 	if noqM.GetNodeBool(data.NodeId) {
	// 		//转发到对应的chan
	// 		noqM.PubMsg(data.NodeId, data)
	// 	}
	// }
	go noqM.PubMsg(noqM.PLATFORM_RECEIVE, message.Payload())
}
